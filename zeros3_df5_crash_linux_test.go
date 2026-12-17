//go:build linux

package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"testing"
)

func TestDF5ScopedRepairProcessCuts(t *testing.T) {
	g1CDCSpecific(t, "cdcref") // DF39: the fixture builds records or representations whose components are named CDC chunk ids of another object
	if cut := os.Getenv("ZEROS3_DF5_REPAIR_CUT"); cut != "" {
		withTestHook(t, func(point string) {
			if point == cut {
				mustOK(t, syscall.Kill(os.Getpid(), syscall.SIGKILL))
			}
		})
		runRepair([]string{"-store", os.Getenv("ZEROS3_DF5_TEST_STORE"),
			"-from", os.Getenv("ZEROS3_DF5_TEST_PEER"),
			"-access-key", "df5-crash-user", "-secret-key", "df5-crash-local-fixture",
			"-authority-bucket", "b", "-workers", "1", "-json"})
		t.Fatal("scoped repair returned before the selected interruption cut")
	}
	basis := genRandomBytes(62, 480<<10)
	target := append([]byte(nil), basis...)
	target[11111] ^= 3
	peer := newAuthLab(t)
	peer.put("target", target)
	_, config := fb16TestServer(t, peer, "df5-crash", false, false)
	id := sha256.Sum256(target)
	for _, cut := range []string{hookAuthBeforeWrite, hookAuthPublished} {
		t.Run(cut, func(t *testing.T) {
			l, _, victims := gf8PrepareSnapshotRepair(t, basis, target, repKindBitPatch)
			before := mustLoad(t, l.s, id).Gen
			removeChunkAnyLayout(t, l.s, victims[1])
			l.close()
			run := func() (int, syscall.Signal, string) {
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestDF5ScopedRepairProcessCuts$")
				cmd.Env = append(os.Environ(), "ZEROS3_DF5_REPAIR_CUT="+cut,
					"ZEROS3_DF5_TEST_STORE="+l.dir, "ZEROS3_DF5_TEST_PEER="+config.Endpoint)
				out, err := cmd.CombinedOutput()
				var exit *exec.ExitError
				if !errors.As(err, &exit) {
					t.Fatalf("worker completed without a nonzero status: %v %s", err, out)
				}
				return exit.ExitCode(), exit.Sys().(syscall.WaitStatus).Signal(), string(out)
			}
			if cut == hookAuthBeforeWrite {
				other, err := acquireStoreLock(l.dir, false)
				mustOK(t, err)
				code, signal, output := run()
				other.release()
				if code != 1 || signal >= 0 {
					t.Fatalf("offline repair did not refuse the serving lock: exit=%d signal=%v %s", code, signal, output)
				}
			}
			_, signal, output := run()
			if signal != syscall.SIGKILL {
				t.Fatalf("repair did not hit its process cut: %v %s", signal, output)
			}
			l.open()
			afterCut := mustLoad(t, l.s, id)
			if cut == hookAuthBeforeWrite && (afterCut.Gen != before || afterCut.Form != authFormRep) {
				t.Fatalf("premature publication at %s: generation %d form %s", cut, afterCut.Gen, authFormName(afterCut.Form))
			}
			if cut == hookAuthPublished && (afterCut.Gen != before+1 || afterCut.Form != authFormPin) {
				t.Fatalf("published proof was lost at %s: generation %d form %s", cut, afterCut.Gen, authFormName(afterCut.Form))
			}
			for range 2 {
				stats, err := l.s.repairFromPeer(repairConfig{Peer: config, Out: io.Discard, Workers: 1, ExactAuthority: true})
				mustOK(t, err)
				if !stats.PostRepairOK {
					t.Fatalf("scoped retry failed after %s: %v", cut, stats.PostRepairResult.Issues)
				}
				l.offline(func() {})
				l.exact(fmt.Sprintf("DF5 retry after %s", cut))
				l.verifyOK("DF5 restarted exact proof")
				if gen := mustLoad(t, l.s, id).Gen; gen != before+1 {
					t.Fatalf("retry advanced the same repair to generation %d", gen)
				}
			}
			df0Log(t, "DF5PROCESSCUT", map[string]any{"cut": cut, "initial_generation": before, "restart_generation": afterCut.Gen, "final_generation": before + 1})
		})
	}
}

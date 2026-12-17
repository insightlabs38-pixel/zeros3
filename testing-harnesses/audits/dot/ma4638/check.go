package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMA4638SignedReleaseAtCap(t *testing.T) {
	r := newDF22Remote(t)
	patched := os.Getenv("MA4638_EXPECT_RETRY") == "1"
	for _, cut := range []bool{false, true} {
		t.Run(fmt.Sprint(cut), func(t *testing.T) {
			dir, bodies := df38Setup(t, r, fmt.Sprintf("ma4638/%t", cut), 6, 0)
			dropped := df38Backup(t, dir, filepath.Join(t.TempDir(), "drop"))
			keepPath := filepath.Join(t.TempDir(), "keep")
			keep := df38Backup(t, dir, keepPath)
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			m, e := remoteRoleCheck(dir, "audit fixture seed", false)
			must(e)
			rs := mustRS(t, dir)
			g, etag, e := ownerRegistry(t.Context(), dir, rs, m)
			must(e)
			next := g.next(g.Sum)
			next.Released = make([]remoteReleased, remoteReleasedKeep)
			for i := range next.Released {
				next.Released[i] = remoteReleased{ID: fmt.Sprintf("20990101-000000-%016x", i+1), Released: "2026-12-16T09:00:00Z"}
			}
			if dropped.Backup >= next.Released[0].ID || len(next.Roots) != 2 {
				t.Fatal("incorrect age or root control", dropped.Backup, len(next.Roots))
			}
			must(commitRegistry(t.Context(), dir, rs, m, next, etag))
			seen := next.Generation
			if cut {
				self, e := os.Executable()
				must(e)
				cmd := exec.CommandContext(t.Context(), self, "-test.run=^TestMA4638ReleaseChild$")
				cmd.Env = append(os.Environ(), "MA4638_CHILD=1", "MA4638_STORE="+dir, "MA4638_BACKUP="+dropped.Backup)
				out, e := cmd.CombinedOutput()
				cutExit, ok := e.(*exec.ExitError)
				if !ok || cutExit.ExitCode() != 89 {
					t.Fatalf("unexpected process-cut outcome: %v %s", e, out)
				}
			} else {
				rep, e := RemoteBackupRelease(dir, dropped.Backup, true)
				must(e)
				if rep.Generation != seen+1 || rep.AlreadyReleased {
					t.Fatal("first release", rep)
				}
			}
			a := df38GetMeta(t, dir, remoteRegistryKey)
			head, e := decodeRemoteRegistry(a)
			must(e)
			_, found := slices.BinarySearchFunc(head.Released, dropped.Backup, func(x remoteReleased, id string) int { return strings.Compare(x.ID, id) })
			if found != patched || head.Generation != seen+1 || len(head.Released) != remoteReleasedKeep || len(head.Roots) != 1 || head.Roots[0].ID != keep.Backup {
				t.Fatal("cap/postrelease", found, patched, head.Generation, seen, len(head.Released), len(head.Roots))
			}
			baseline := rs.snapshot()
			for range 2 {
				rep, e := RemoteBackupRelease(dir, dropped.Backup, true)
				if patched {
					must(e)
					if !rep.AlreadyReleased || rep.Generation != head.Generation {
						t.Fatal("corrected retry", rep)
					}
				} else if e == nil || !strings.Contains(e.Error(), "lists no backup") {
					t.Fatal("baseline retention control", rep, e)
				}
			}
			after := rs.snapshot()
			if after.Puts != baseline.Puts || !bytes.Equal(a, df38GetMeta(t, dir, remoteRegistryKey)) {
				t.Fatal("retry rewrote the sealed registry", baseline.Puts, after.Puts)
			}
			if _, e := RemoteBackupVerify(keepPath, true); e != nil {
				t.Fatal("remaining protected backup proof", e)
			}
			df38Read(t, dir, bodies)
			t.Logf("MA4638 cut=%t patched=%t released=%d generation=%d protected=%s", cut, patched, len(head.Released), head.Generation, keep.Backup)
		})
	}
}

// This runs as a child of the signed fixture, never in the main selector.
func TestMA4638ReleaseChild(t *testing.T) {
	if os.Getenv("MA4638_CHILD") != "1" {
		t.Skip("separate scratch release requester")
	}
	root, id := os.Getenv("MA4638_STORE"), os.Getenv("MA4638_BACKUP")
	if root == "" || id == "" {
		t.Fatal("missing signed fixture path")
	}
	testHook = func(p string) {
		if p == hookBackupReleased {
			os.Exit(89)
		}
	}
	if _, e := RemoteBackupRelease(root, id, true); e != nil {
		t.Fatal(e)
	}
	t.Fatal("expected the durable-release cut before deleting root metadata")
}

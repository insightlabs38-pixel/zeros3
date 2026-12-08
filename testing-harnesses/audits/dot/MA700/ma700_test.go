package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func ma700BallastBytes(t *testing.T, p string) int64 {
	t.Helper()
	st, e := os.Stat(p)
	if os.IsNotExist(e) {
		return 0
	}
	mustOK(t, e)
	x := st.Sys().(*syscall.Stat_t)
	return x.Blocks * 512
}

func TestMA700BallastProcessCuts(t *testing.T) {
	if dir := os.Getenv("MA700_CHILD_DIR"); dir != "" {
		s, e := OpenStore(dir)
		mustOK(t, e)
		defer s.Close()
		s.space.ballast = true
		s.space.statfs = func(string) (int64, int64, error) { return 1 << 30, 1 << 34, nil }
		testBallast699 = func(cut string) {
			if cut == os.Getenv("MA700_CUT") {
				fmt.Fprintln(os.Stdout, "MA700 barrier", cut)
				// The parent kills this blocked writer before allowing the next step.
				_, _ = io.ReadAll(os.Stdin)
			}
		}
		s.keepBallast()
		return
	}
	for _, cut := range []string{"partial", "written", "file-sync", "renamed", "directory-sync"} {
		t.Run(cut, func(t *testing.T) {
			l := newAuthLab(t)
			l.put("exact", []byte("keep this application object"))
			root := l.s.root
			mustOK(t, l.s.Close())
			l.s = nil
			cmd := exec.Command(os.Args[0], "-test.run=^TestMA700BallastProcessCuts$")
			cmd.Env = append(os.Environ(), "MA700_CHILD_DIR="+root, "MA700_CUT="+cut)
			w, e := cmd.StdinPipe()
			mustOK(t, e)
			defer w.Close()
			pipe, e := cmd.StdoutPipe()
			mustOK(t, e)
			cmd.Stderr = cmd.Stdout
			mustOK(t, cmd.Start())
			defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
			sc := bufio.NewScanner(pipe)
			reached := false
			for sc.Scan() {
				if strings.TrimSpace(sc.Text()) == "MA700 barrier "+cut {
					reached = true
					break
				}
			}
			if !reached {
				t.Fatalf("writer did not reach %s", cut)
			}
			mustOK(t, cmd.Process.Kill())
			err := cmd.Wait()
			if x, ok := err.(*exec.ExitError); !ok || x.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("writer not killed: %v", err)
			}
			p := filepath.Join(root, spaceBallastName)
			final, staging := ma700BallastBytes(t, p), ma700BallastBytes(t, p+".tmp")
			if final+staging == 0 {
				t.Skip("scratch filesystem did not expose allocated writer bytes")
			}
			s, e := OpenStore(root)
			mustOK(t, e)
			l.s = s
			s.space.ballast = true
			s.space.statfs = func(string) (int64, int64, error) { return 128 << 10, 16 << 20, nil }
			s.keepBallast()
			s.relieveSpace()
			afterFinal, afterStage := ma700BallastBytes(t, p), ma700BallastBytes(t, p+".tmp")
			_, got, e := s.GetObject("b", "exact")
			mustOK(t, e)
			if string(got) != "keep this application object" {
				t.Fatal("object changed")
			}
			t.Logf("MA700 cut=%s final_before=%d staging_before=%d final_after=%d staging_after=%d exact=true", cut, final, staging, afterFinal, afterStage)
			if afterFinal != 0 || afterStage != 0 {
				t.Fatalf("reclaim left %d bytes in interrupted ballast", afterFinal+afterStage)
			}
		})
	}
}

func TestMA700LiveStagingLease(t *testing.T) {
	l := newAuthLab(t)
	root := l.s.root
	cmd := exec.Command(os.Args[0], "-test.run=^TestMA700BallastProcessCuts$")
	cmd.Env = append(os.Environ(), "MA700_CHILD_DIR="+root, "MA700_CUT=file-sync")
	w, e := cmd.StdinPipe()
	mustOK(t, e)
	defer w.Close()
	pipe, e := cmd.StdoutPipe()
	mustOK(t, e)
	cmd.Stderr = cmd.Stdout
	mustOK(t, cmd.Start())
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	sc := bufio.NewScanner(pipe)
	seen := false
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "MA700 barrier file-sync" {
			seen = true
			break
		}
	}
	if !seen {
		t.Fatal("writer did not establish staging")
	}
	tmp := filepath.Join(root, spaceBallastName+".tmp")
	before, e := os.Stat(tmp)
	mustOK(t, e)
	if l.s.releaseBallast("live lock control") {
		t.Fatal("claimed to release a live staging writer")
	}
	after, e := os.Stat(tmp)
	mustOK(t, e)
	if !os.SameFile(before, after) {
		t.Fatal("staging inode replaced")
	}
	mustOK(t, cmd.Process.Kill())
	er := cmd.Wait()
	if x, ok := er.(*exec.ExitError); !ok || x.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("writer not killed: %v", er)
	}
	if !l.s.releaseBallast("abandoned after writer exited") {
		t.Fatal("did not release now-orphan reserve")
	}
	if _, e := os.Stat(tmp); !os.IsNotExist(e) {
		t.Fatalf("staging still visible: %v", e)
	}
}
func TestMA700SpecialFileIsNotOrphan(t *testing.T) {
	l := newAuthLab(t)
	p := filepath.Join(l.s.root, "owned-decoy")
	tmp := filepath.Join(l.s.root, spaceBallastName+".tmp")
	mustOK(t, os.WriteFile(p, []byte("keep this"), 0600))
	mustOK(t, os.Symlink(p, tmp))
	if l.s.releaseBallast("irrelevant staging type") {
		t.Fatal("nonregular staging claimed")
	}
	raw, e := os.ReadFile(p)
	mustOK(t, e)
	if string(raw) != "keep this" {
		t.Fatal("unrelated backing content changed")
	}
	if q, e := os.Lstat(tmp); e != nil || q.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("special staging entry changed: %v", e)
	}
}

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

func ma699BallastBytes(t *testing.T, p string) int64 {
	t.Helper()
	st, e := os.Stat(p)
	if os.IsNotExist(e) {
		return 0
	}
	mustOK(t, e)
	x := st.Sys().(*syscall.Stat_t)
	return x.Blocks * 512
}

func TestMA699BallastProcessCuts(t *testing.T) {
	if dir := os.Getenv("MA699_CHILD_DIR"); dir != "" {
		s, e := OpenStore(dir)
		mustOK(t, e)
		defer s.Close()
		s.space.ballast = true
		s.space.statfs = func(string) (int64, int64, error) { return 1 << 30, 1 << 34, nil }
		testBallast699 = func(cut string) {
			if cut == os.Getenv("MA699_CUT") {
				fmt.Fprintln(os.Stdout, "MA699 barrier", cut)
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
			cmd := exec.Command(os.Args[0], "-test.run=^TestMA699BallastProcessCuts$")
			cmd.Env = append(os.Environ(), "MA699_CHILD_DIR="+root, "MA699_CUT="+cut)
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
				if strings.TrimSpace(sc.Text()) == "MA699 barrier "+cut {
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
			final, staging := ma699BallastBytes(t, p), ma699BallastBytes(t, p+".tmp")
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
			afterFinal, afterStage := ma699BallastBytes(t, p), ma699BallastBytes(t, p+".tmp")
			_, got, e := s.GetObject("b", "exact")
			mustOK(t, e)
			if string(got) != "keep this application object" {
				t.Fatal("object changed")
			}
			t.Logf("MA699 cut=%s final_before=%d staging_before=%d final_after=%d staging_after=%d exact=true", cut, final, staging, afterFinal, afterStage)
			if afterFinal != 0 || afterStage != 0 {
				t.Fatalf("reclaim left %d bytes in interrupted ballast", afterFinal+afterStage)
			}
		})
	}
}

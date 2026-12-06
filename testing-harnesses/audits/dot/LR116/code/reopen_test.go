package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

const lr116OriginalID = "06600000-0000-7000-8000-000000000045"
const lr116NextID = "06600000-0000-7000-8000-000000000046"

func lr116CrashData(next bool) snapshotDescriptorV1 {
	d := lr115ColdDesc(2048)
	d.SnapshotID = lr116OriginalID
	if next {
		d = lr116MutateRows(d, "cold")
		d.SnapshotID = lr116NextID
	}
	return d
}
func TestLR116ChildPublish(t *testing.T) {
	root := os.Getenv("LR116_TEST_ROOT")
	if root == "" {
		t.Skip("helper only")
	}
	phase := os.Getenv("LR116_TEST_PHASE")
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	signal := func() {
		if e := os.WriteFile(filepath.Join(root, "fixture-held"), []byte(phase), 0600); e != nil {
			panic(e)
		}
		for {
			time.Sleep(time.Hour)
		}
	}
	d := lr116CrashData(true)
	legacy, e := encodeSnapshotDescriptor(d)
	if e != nil {
		t.Fatal(e)
	}
	l := &lr115WriteLanes{dir: filepath.Join(s.root, snapshotPagesDir), tmp: filepath.Join(s.root, "tmp"), width: 4}
	if phase == "file-synced" {
		var once sync.Once
		l.write = func(tmp, dest string, b []byte) error {
			if e := writeFileDurable(tmp, dest, b); e != nil {
				return e
			}
			once.Do(signal)
			return nil
		}
	}
	var c lr115PageCounts
	got, e := s.lr115BuildPages(d, nil, legacy, sha256.Sum256(legacy), &bytes.Buffer{}, &c, l)
	if e != nil {
		t.Fatal(e)
	}
	if phase == "directory-synced" {
		signal()
	}
	s.snapshotMu.Lock()
	e = s.publishSnapshotFrame(d.SnapshotID, got)
	s.snapshotMu.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	if phase == "index-synced" {
		signal()
	}
	t.Fatal("unrecognized or unreached test phase")
}
func TestLR116ProcessDeathPublicationFence(t *testing.T) {
	for _, phase := range []string{"file-synced", "directory-synced", "index-synced"} {
		t.Run(phase, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.enableSnapshotPages(); e != nil {
				t.Fatal(e)
			}
			if e = s.publishSnapshot(lr116CrashData(false)); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			cmd := exec.Command(os.Args[0], "-test.run", "^TestLR116ChildPublish$", "-test.v")
			cmd.Env = append(os.Environ(), "LR116_TEST_ROOT="+root, "LR116_TEST_PHASE="+phase)
			var report bytes.Buffer
			cmd.Stdout = &report
			cmd.Stderr = &report
			if e = cmd.Start(); e != nil {
				t.Fatal(e)
			}
			ended := make(chan error, 1)
			go func() { ended <- cmd.Wait() }()
			deadline := time.Now().Add(18 * time.Second)
			for {
				if b, err := os.ReadFile(filepath.Join(root, "fixture-held")); err == nil && string(b) == phase {
					break
				}
				select {
				case err := <-ended:
					t.Fatalf("child exited before target: %v\n%s", err, report.String())
				default:
				}
				if time.Now().After(deadline) {
					_ = cmd.Process.Kill()
					<-ended
					t.Fatalf("child did not reach target:\n%s", report.String())
				}
				time.Sleep(5 * time.Millisecond)
			}
			if e = cmd.Process.Kill(); e != nil {
				t.Fatal(e)
			}
			if e = <-ended; e == nil {
				t.Fatal("child was not interrupted")
			}
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			have, e := s.listSnapshots()
			if e != nil {
				t.Fatal(e)
			}
			want := 1
			if phase == "index-synced" {
				want = 2
			}
			if len(have) != want || have[0].SnapshotID != lr116OriginalID || (want == 2 && have[1].SnapshotID != lr116NextID) {
				t.Fatal("visibility boundary changed", len(have), want)
			}
			fmt.Printf("LR116KILL %s %d\n", phase, want)
		})
	}
}

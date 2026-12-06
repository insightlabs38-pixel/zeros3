package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const ma179NextID = "06600000-0000-7000-8000-000000000003"

func TestMA179Child(t *testing.T) {
	root := os.Getenv("MA179_CHILD_ROOT")
	if root == "" {
		t.Skip("child helper")
	}
	phase := os.Getenv("MA179_CHILD_PHASE")
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	d := ma178Descriptor(4096)
	d.SnapshotID = ma179NextID
	for i := range d.Entries {
		d.Entries[i].ETag += "abc"
	}
	if phase == "pages-joined" {
		p, e := snapshotPayload178(d)
		if e != nil {
			t.Fatal(e)
		}
		idx, e := s.buildSnapshotPages178(d, snapshotPortable178{payload: p})
		if e != nil || len(idx) == 0 {
			t.Fatal(e)
		}
	} else if phase == "index-visible" {
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
	} else {
		t.Fatal("invalid helper phase")
	}
	if e = os.WriteFile(filepath.Join(root, "ma179-test-stage"), []byte(phase), 0600); e != nil {
		t.Fatal(e)
	}
	for {
		time.Sleep(time.Hour)
	}
}
func TestMA179ActualWriterProcessDeath(t *testing.T) {
	for _, phase := range []string{"pages-joined", "index-visible"} {
		t.Run(phase, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.enableSnapshotPages(); e != nil {
				t.Fatal(e)
			}
			if e = s.publishSnapshot(ma178Descriptor(4096)); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			cmd := exec.Command(os.Args[0], "-test.run", "^TestMA179Child$", "-test.v")
			cmd.Env = append(os.Environ(), "MA179_CHILD_ROOT="+root, "MA179_CHILD_PHASE="+phase)
			var output bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &output
			if e = cmd.Start(); e != nil {
				t.Fatal(e)
			}
			finished := make(chan error, 1)
			go func() { finished <- cmd.Wait() }()
			stop := time.Now().Add(15 * time.Second)
			for {
				p, e := os.ReadFile(filepath.Join(root, "ma179-test-stage"))
				if e == nil && string(p) == phase {
					break
				}
				select {
				case e = <-finished:
					t.Fatalf("child stopped early: %v\n%s", e, output.String())
				default:
				}
				if time.Now().After(stop) {
					_ = cmd.Process.Kill()
					<-finished
					t.Fatalf("child timed out: %s", output.String())
				}
				time.Sleep(5 * time.Millisecond)
			}
			if e = cmd.Process.Kill(); e != nil {
				t.Fatal(e)
			}
			if e = <-finished; e == nil {
				t.Fatal("expected child interruption")
			}
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			d, e := s.listSnapshots()
			if e != nil {
				t.Fatal(e)
			}
			want := 1
			if phase == "index-visible" {
				want = 2
			}
			if len(d) != want || d[0].SnapshotID != ma178Descriptor(0).SnapshotID || (want == 2 && d[1].SnapshotID != ma179NextID) {
				t.Fatal("unexpected visible snapshots", len(d), want)
			}
		})
	}
}

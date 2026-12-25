package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

type groupMember1076 struct {
	ID, Bucket, Prefix string
	SHA                [32]byte
}
type groupRecord1076 struct {
	Version int
	Members []groupMember1076
}

func groupVerify1076(s *Store, raw []byte, expected [32]byte) (groupRecord1076, error) {
	var g groupRecord1076
	if sha256.Sum256(raw) != expected {
		return g, fmt.Errorf("record identity")
	}
	if e := json.Unmarshal(raw, &g); e != nil || g.Version != 1 || len(g.Members) != 2 {
		return g, fmt.Errorf("record shape")
	}
	seen := map[string]bool{}
	for _, m := range g.Members {
		d, frame, e := s.readSnapshotFrame(m.ID)
		if e != nil || seen[m.ID] || d.SourceBucket != m.Bucket || d.SourcePrefix != m.Prefix || sha256.Sum256(frame) != m.SHA {
			return g, fmt.Errorf("member identity: %v", e)
		}
		seen[m.ID] = true
	}
	return g, nil
}
func TestBacklogGroupRecord1076Child(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1076_CHILD")
	if root == "" {
		return
	}
	cut, e := strconv.Atoi(os.Getenv("ZEROS3_BACKLOG_1076_CUT"))
	if e != nil {
		t.Fatal(e)
	}
	w := os.Getenv("ZEROS3_BACKLOG_1076_ROOT")
	src, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(filepath.Join(root, "store"))
	if e != nil {
		t.Fatal(e)
	}
	for i, b := range []string{"a", "b"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject(b, "p/file", src[i*4096:(i+1)*4096], "", nil); e != nil {
			t.Fatal(e)
		}
	}
	// This fixture has no concurrent writer; 1073 tests shared immutable capture separately.
	if cut == 0 {
		os.Exit(0)
	}
	g := groupRecord1076{Version: 1}
	for i, b := range []string{"a", "b"} {
		rows, e := s.captureSnapshotEntries(b, "p")
		if e != nil || len(rows) != 1 {
			t.Fatal(e, len(rows))
		}
		id := newUUIDv7()
		if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: b, SourcePrefix: "p", Entries: rows}); e != nil {
			t.Fatal(e)
		}
		_, frame, e := s.readSnapshotFrame(id)
		if e != nil {
			t.Fatal(e)
		}
		g.Members = append(g.Members, groupMember1076{id, b, "p", sha256.Sum256(frame)})
		if cut == 1 && i == 0 {
			os.Exit(0)
		}
	}
	if cut == 2 {
		os.Exit(0)
	}
	raw, e := json.Marshal(g)
	if e != nil {
		t.Fatal(e)
	}
	expected := sha256.Sum256(raw)
	if _, e = groupVerify1076(s, raw, expected); e != nil {
		t.Fatal(e)
	}
	// Immutable file name is the actual group record digest, not mutable namespace authority.
	path := filepath.Join(root, "receipts", fmt.Sprintf("%x.group", expected))
	if e = writeFileDurable(filepath.Join(root, "tmp"), path, raw); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(filepath.Dir(path)); e != nil {
		t.Fatal(e)
	}
	os.Exit(0)
}
func TestBacklogGroupRecord1076(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1076_ROOT")
	src, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for cut := 0; cut <= 3; cut++ {
		t.Run(strconv.Itoa(cut), func(t *testing.T) {
			root := t.TempDir()
			for _, d := range []string{"store", "tmp", "receipts"} {
				if e = os.Mkdir(filepath.Join(root, d), 0700); e != nil {
					t.Fatal(e)
				}
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogGroupRecord1076Child$")
			cmd.Env = append(os.Environ(), "ZEROS3_BACKLOG_1076_CHILD="+root, fmt.Sprintf("ZEROS3_BACKLOG_1076_CUT=%d", cut))
			if b, e := cmd.CombinedOutput(); e != nil {
				t.Fatalf("child: %s %v", b, e)
			}
			s, e := OpenStore(filepath.Join(root, "store"))
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			files, e := os.ReadDir(filepath.Join(root, "receipts"))
			if e != nil {
				t.Fatal(e)
			}
			snaps, e := os.ReadDir(filepath.Join(root, "store", "snapshots"))
			if e != nil {
				t.Fatal(e)
			}
			expectedSnaps := min(cut, 2)
			if len(snaps) != expectedSnaps {
				t.Fatal("member visibility", len(snaps), expectedSnaps)
			}
			if cut < 3 {
				if len(files) != 0 {
					t.Fatal("premature group receipt")
				}
			} else {
				if len(files) != 1 {
					t.Fatal("complete group missing")
				}
				raw, e := os.ReadFile(filepath.Join(root, "receipts", files[0].Name()))
				if e != nil {
					t.Fatal(e)
				}
				sum := sha256.Sum256(raw)
				if files[0].Name() != fmt.Sprintf("%x.group", sum) {
					t.Fatal("record filename")
				}
				g, e := groupVerify1076(s, raw, sum)
				if e != nil {
					t.Fatal(e)
				}
				for i, m := range g.Members {
					r, e := s.SnapshotOpenFile(m.ID, "p/file")
					if e != nil {
						t.Fatal(e)
					}
					b := make([]byte, 4096)
					n, e := r.ReadAt(b, 0)
					if e != nil || n != len(b) || !bytes.Equal(b, src[i*4096:(i+1)*4096]) {
						t.Fatal("member body", n, e)
					}
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", v, e)
			}
			t.Logf("grouprecord1076 cut=%d independent_visible_members=%d complete_group_receipts=%d native_deep=true", cut, len(snaps), len(files))
		})
	}
}

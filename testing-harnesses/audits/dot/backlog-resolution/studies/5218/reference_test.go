package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type file5204 struct {
	Path    string `json:"path"`
	OldSize int    `json:"old_size"`
	NewSize int    `json:"new_size"`
	OldSHA  string `json:"old_sha"`
	NewSHA  string `json:"new_sha"`
}
type row5204 struct {
	Key  string `json:"key"`
	SHA  string `json:"sha"`
	Size int64  `json:"size"`
}
type snap5204 struct {
	Store      string    `json:"store"`
	Phase      string    `json:"phase"`
	Contents   string    `json:"contents"`
	Commitment string    `json:"commitment"`
	Rows       []row5204 `json:"rows"`
}

func TestNativeContentsRange5218(t *testing.T) {
	root := os.Getenv("ZS_ROOT5204")
	b, e := os.ReadFile(filepath.Join(root, "studies/5204/out/source.json"))
	if e != nil {
		t.Fatal(e)
	}
	var src struct {
		Files   []file5204 `json:"files"`
		Changed int        `json:"changed"`
	}
	if e = json.Unmarshal(b, &src); e != nil || len(src.Files) != 1024 || src.Changed != 185 {
		t.Fatal(e, len(src.Files), src.Changed)
	}
	oldRoot, newRoot := os.Getenv("ZS_OLD_GO5204"), os.Getenv("ZS_NEW_GO5204")
	old, newer := map[string][]byte{}, map[string][]byte{}
	changed := []string{}
	keys := []string{}
	for _, x := range src.Files {
		if filepath.IsAbs(x.Path) || stringsBad5204(x.Path) {
			t.Fatal("fixture path")
		}
		o, e := os.ReadFile(filepath.Join(oldRoot, filepath.FromSlash(x.Path)))
		if e != nil {
			t.Fatal(e)
		}
		n, e := os.ReadFile(filepath.Join(newRoot, filepath.FromSlash(x.Path)))
		if e != nil {
			t.Fatal(e)
		}
		if len(o) != x.OldSize || len(n) != x.NewSize || fmt.Sprintf("%x", sha256.Sum256(o)) != x.OldSHA || fmt.Sprintf("%x", sha256.Sum256(n)) != x.NewSHA {
			t.Fatal("frozen actual source")
		}
		old[x.Path], newer[x.Path] = o, n
		keys = append(keys, x.Path)
		if !bytes.Equal(o, n) {
			changed = append(changed, x.Path)
		}
	}
	if len(changed) != 185 {
		t.Fatal("changed count")
	}
	stores := []*Store{}
	roots := []*RecordsRoot{}
	for i := 0; i < 2; i++ {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		r, e := s.RecordsCreate("native content commitment actual Go source")
		if e != nil {
			t.Fatal(e)
		}
		stores = append(stores, s)
		roots = append(roots, r)
	}
	p := filepath.Join(root, "studies/5218/out/native-receipts.jsonl")
	out, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	type phase struct {
		label  string
		keys   []string
		body   map[string][]byte
		remove bool
	}
	removed := []string{}
	for i := 0; i < 64; i++ {
		removed = append(removed, keys[i*(len(keys)-1)/63])
	}
	phases := []phase{{"base", keys, old, false}, {"changed", changed, newer, false}, {"revert", changed, old, false}, {"remove", removed, nil, true}, {"reinsert", removed, old, false}}
	want := map[string][]byte{}
	var baseContents [2]string
	for pi, ph := range phases {
		for _, k := range ph.keys {
			if ph.remove {
				delete(want, k)
			} else {
				want[k] = ph.body[k]
			}
		}
		var gotContents [2]string
		for i, s := range stores {
			order := slices.Clone(ph.keys)
			if i == 1 {
				r := rand.New(rand.NewPCG(5204, uint64(pi)+1))
				r.Shuffle(len(order), func(a, b int) { order[a], order[b] = order[b], order[a] })
			}
			batch := len(order)
			if i == 1 {
				batch = 37
			}
			for at := 0; at < len(order); at += batch {
				ops := []RecordOp{}
				for _, k := range order[at:min(len(order), at+batch)] {
					if ph.remove {
						ops = append(ops, RecordOp{Op: "delete", Key: k})
					} else {
						ops = append(ops, RecordOp{Op: "put", Key: k, Value: ph.body[k]})
					}
				}
				v, e := s.RecordsCommit(roots[i].ID, &RecordBatch{Expect: roots[i].Gen, Ops: ops})
				if e != nil {
					t.Fatal(ph.label, i, e)
				}
				roots[i] = v.Root
			}
			rd, e := s.RecordsOpen(roots[i].ID, roots[i].Gen)
			if e != nil {
				t.Fatal(e)
			}
			rows := []row5204{}
			last := ""
			next, e := rd.Scan(RecordsScan{Values: true, Limit: 2048}, func(r Record) error {
				v, ok := want[r.Key]
				if !ok || last >= r.Key || r.Size != int64(len(v)) || !bytes.Equal(r.Value, v) || r.SHA256 != sha256.Sum256(v) {
					return fmt.Errorf("source mismatch %s", r.Key)
				}
				last = r.Key
				rows = append(rows, row5204{r.Key, hex.EncodeToString(r.SHA256[:]), r.Size})
				return nil
			})
			if e != nil || next != "" || len(rows) != len(want) {
				t.Fatal("complete native scan", e, next, len(rows))
			}
			checkActualRange5218(t, rd, ph.label, fmt.Sprint(i), rows)
			if e = rd.Close(); e != nil {
				t.Fatal(e)
			}
			cc := roots[i].Contents()
			commit := roots[i].Commitment()
			gotContents[i] = hex.EncodeToString(cc[:])
			if e := enc.Encode(snap5204{fmt.Sprint(i), ph.label, gotContents[i], hex.EncodeToString(commit[:]), rows}); e != nil {
				t.Fatal(e)
			}
		}
		if pi == 0 {
			baseContents = gotContents
		}
		t.Logf("actual phase=%s rows=%d native_contents_same=%t restored_original_a=%t restored_original_b=%t contents_a=%s contents_b=%s", ph.label, len(want), gotContents[0] == gotContents[1], gotContents[0] == baseContents[0], gotContents[1] == baseContents[1], gotContents[0], gotContents[1])
	}
	if e = out.Sync(); e != nil {
		t.Fatal(e)
	}
}
func stringsBad5204(s string) bool {
	for _, p := range bytes.Split([]byte(s), []byte{'/'}) {
		if len(p) == 0 || bytes.Equal(p, []byte(".")) || bytes.Equal(p, []byte("..")) {
			return true
		}
	}
	return false
}

package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func sqliteRecordsDigest5004(t *testing.T, s *Store, id string, gen uint64) (string, int) {
	t.Helper()
	rd, e := s.RecordsOpen(id, gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	h := sha256.New()
	h.Write([]byte("ZeroS3 sqlite logical rows reference v1\x00"))
	var n int
	after := ""
	for {
		next, e := rd.Scan(RecordsScan{After: after, Limit: 1024, Values: true}, func(r Record) error {
			key, e := hex.DecodeString(r.Key)
			if e != nil || len(key) != 32 {
				return fmt.Errorf("key: %v", e)
			}
			h.Write(key)
			h.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(r.Value))))
			h.Write(r.Value)
			if sha256.Sum256(r.Value) != r.SHA256 {
				return fmt.Errorf("value digest")
			}
			n++
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		if next == "" {
			break
		}
		if next <= after {
			t.Fatal("scan cursor progress")
		}
		after = next
	}
	return hex.EncodeToString(h.Sum(nil)), n
}
func TestSQLiteRecordsAdapter5004(t *testing.T) {
	root := os.Getenv("ZS_SQLITE5003")
	f, e := os.Open(os.Getenv("ZS_SQLITE5003_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type oracle struct {
		Label, RowSHA                      string
		Page, Epoch, Rows, Changed_records int
		Pinned                             bool
	}
	refs := map[string]oracle{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var x oracle
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		if x.Page == 4096 && x.Pinned {
			refs[x.Label] = x
		}
	}
	if e = sc.Err(); e != nil || len(refs) != 6 {
		t.Fatal(e, refs)
	}
	dir, copyDir := t.TempDir(), t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	copyStore, e := OpenStore(copyDir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { copyStore.Close() }()
	head, e := s.RecordsCreate("sqlite online backup logical view")
	if e != nil {
		t.Fatal(e)
	}
	id := head.ID
	for _, label := range []string{"base", "interleaved", "settled", "epoch9", "epoch10", "epoch11"} {
		x := refs[label]
		f, e := os.Open(filepath.Join(root, label+".jsonl.gz"))
		if e != nil {
			t.Fatal(e)
		}
		gz, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		sc := bufio.NewScanner(gz)
		batch := RecordBatch{Expect: head.Gen, Note: fmt.Sprintf("SQLite snapshot epoch %d", x.Epoch)}
		want := map[string]*string{}
		for sc.Scan() {
			var row struct {
				Key   string
				Value *string
			}
			if e = json.Unmarshal(sc.Bytes(), &row); e != nil {
				t.Fatal(e)
			}
			if _, ok := want[row.Key]; ok {
				t.Fatal("duplicate record")
			}
			want[row.Key] = row.Value
			o := RecordOp{Key: row.Key, Op: "delete"}
			if row.Value != nil {
				o.Op = "put"
				o.Value = []byte(*row.Value)
			}
			batch.Ops = append(batch.Ops, o)
		}
		if e = sc.Err(); e != nil {
			t.Fatal(e)
		}
		if e = gz.Close(); e != nil {
			t.Fatal(e)
		}
		f.Close()
		old := head.Gen
		var nodeBytes, chunkBytes int64
		if len(batch.Ops) > 0 {
			r, e := s.RecordsCommit(id, &batch)
			if e != nil {
				t.Fatal(e)
			}
			if !r.Committed {
				t.Fatal("nonempty snapshot changes not committed")
			}
			head = r.Root
			nodeBytes, chunkBytes = r.NodeBytes, r.ChunkBytes
			if label != "base" {
				d, e := s.RecordsDiff(id, old, id, head.Gen, true)
				if e != nil || len(d.Changes) != len(want) {
					t.Fatal("diff", e, len(want))
				}
				for _, v := range d.Changes {
					w, ok := want[v.Key]
					if !ok || w == nil && v.To != nil || w != nil && (v.To == nil || !bytes.Equal(v.To.Value, []byte(*w))) {
						t.Fatal("native diff", v.Key)
					}
				}
			}
		} else if label != "interleaved" || x.Epoch != 0 {
			t.Fatal("unexpected empty batch")
		}
		digest, n := sqliteRecordsDigest5004(t, s, id, head.Gen)
		if digest != x.RowSHA || n != x.Rows {
			t.Fatal(label, digest, n, x)
		}
		var wire bytes.Buffer
		var exported int64
		if label == "base" || head.Gen != old {
			base := old
			if label == "base" {
				base = 0
			}
			st, e := s.RecordsExport(&wire, id, base, head.Gen)
			if e != nil {
				t.Fatal(e)
			}
			exported = st.Bytes
			if _, e = copyStore.RecordsImport(bytes.NewReader(wire.Bytes()), false); e != nil {
				t.Fatal("independent import", label, e)
			}
		}
		dc, nc := sqliteRecordsDigest5004(t, copyStore, id, head.Gen)
		if dc != digest || nc != n {
			t.Fatal("independent restored snapshot")
		}
		t.Logf("label=%s epoch=%d native_gen=%d rows=%d changes=%d new_node_bytes=%d new_chunk_bytes=%d export_bytes=%d exact_source=%s", label, x.Epoch, head.Gen, n, len(batch.Ops), nodeBytes, chunkBytes, exported, digest)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = copyStore.Close(); e != nil {
		t.Fatal(e)
	}
	copyStore, e = OpenStore(copyDir)
	if e != nil {
		t.Fatal(e)
	}
	for _, st := range []*Store{s, copyStore} {
		d, n := sqliteRecordsDigest5004(t, st, id, head.Gen)
		if d != refs["epoch11"].RowSHA || n != refs["epoch11"].Rows {
			t.Fatal("reopen")
		}
	}
}

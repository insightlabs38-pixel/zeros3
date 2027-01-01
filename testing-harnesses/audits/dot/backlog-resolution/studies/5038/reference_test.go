package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type catalogRow5038 struct {
	T     string    `json:"t"`
	Key   string    `json:"k"`
	Key64 []byte    `json:"k64"`
	Size  int64     `json:"size"`
	SHA   string    `json:"sha256"`
	Text  string    `json:"v"`
	Data  []byte    `json:"data"`
	Map   [][]int64 `json:"x"`
}

func catalogRows5038(t *testing.T, a *archiveFile, root archiveRoot, k *volSink) ([]ftRow, int64, int64) {
	t.Helper()
	var rows []ftRow
	var keyBytes, valueBytes int64
	for n := root.Line + 1; n < root.Line+root.Lines; n++ {
		b, e := a.line(n)
		if e != nil {
			t.Fatal(e)
		}
		var l catalogRow5038
		if e = json.Unmarshal(b, &l); e != nil || l.T != "rec" {
			t.Fatal(e, l.T)
		}
		key := l.Key
		if l.Key64 != nil {
			if key != "" {
				t.Fatal("two keys")
			}
			key = string(l.Key64)
		}
		if e = recKeyOK(key); e != nil {
			t.Fatal(e)
		}
		if len(rows) > 0 && key <= rows[len(rows)-1].key {
			t.Fatal("key order")
		}
		want, e := decodeHexSHA256(l.SHA)
		if e != nil {
			t.Fatal(e)
		}
		var v recVal
		if l.Map == nil {
			v.inline = l.Data
			if l.Data == nil {
				v.inline = []byte(l.Text)
			} else if l.Text != "" {
				t.Fatal("two values")
			}
		} else {
			v = recVal{sha: want, size: l.Size, chunks: []chunkSum{}}
			h := sha256.New()
			var off int64
			for _, x := range l.Map {
				if len(x) != 4 || x[0] != off || x[1] <= 0 || x[2] < 0 || x[3] != 0 {
					t.Fatal("catalog chunk geometry", x)
				}
				for rec, left := x[2], x[1]; left > 0; rec++ {
					if rec >= int64(a.content) || a.rec(int(rec))[36] != archChunk {
						t.Fatal("catalog record kind", rec)
					}
					n := int64(a.recLen(int(rec)))
					if n <= 0 || n > left {
						t.Fatal("partial chunk", n, left)
					}
					data, e := a.record(int(rec))
					if e != nil {
						t.Fatal(e)
					}
					sum := [32]byte(a.rec(int(rec)))
					if int64(len(data)) != n || sha256.Sum256(data) != sum {
						t.Fatal("chunk identity")
					}
					if e = k.put(sum, data, false); e != nil {
						t.Fatal(e)
					}
					h.Write(data)
					v.chunks = append(v.chunks, chunkSum{sum, n})
					left -= n
					off += n
				}
			}
			if off != l.Size || hex.EncodeToString(h.Sum(nil)) != l.SHA {
				t.Fatal("chunked value identity")
			}
		}
		if v.length() != l.Size || v.sum() != want {
			t.Fatal("catalog value identity", key)
		}
		raw := v.encode()
		if _, e = recDecode(raw); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, ftRow{key: key, val: raw})
		keyBytes += int64(len(key))
		valueBytes += l.Size
	}
	return rows, keyBytes, valueBytes
}
func TestRecordCatalogRebuild5038(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.RecordsCreate("native catalog reconstruction")
	must(e)
	root := os.Getenv("ZS_SQLITE5003")
	type item struct {
		Key   string
		Value *string
	}
	for round, label := range []string{"base", "settled", "source-holdout"} {
		batch := RecordBatch{Expect: head.Gen, Note: label}
		if label != "source-holdout" {
			f, e := os.Open(filepath.Join(root, label+".jsonl.gz"))
			must(e)
			gz, e := gzip.NewReader(f)
			must(e)
			sc := bufio.NewScanner(gz)
			for sc.Scan() {
				var row item
				must(json.Unmarshal(sc.Bytes(), &row))
				op := RecordOp{Key: row.Key, Op: "delete"}
				if row.Value != nil {
					op.Op = "put"
					op.Value = []byte(*row.Value)
				}
				batch.Ops = append(batch.Ops, op)
			}
			must(sc.Err())
			must(gz.Close())
			must(f.Close())
		} else {
			base := filepath.Join(os.Getenv("ZS_GO_ROOT"), "src")
			n := 0
			must(filepath.WalkDir(base, func(p string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if n >= 256 {
					return fs.SkipAll
				}
				if d.IsDir() || filepath.Ext(p) != ".go" {
					return nil
				}
				b, e := os.ReadFile(p)
				if e != nil {
					return e
				}
				if len(b) > recMaxValue {
					return nil
				}
				k, e := filepath.Rel(base, p)
				if e != nil {
					return e
				}
				batch.Ops = append(batch.Ops, RecordOp{Key: "source/" + k, Op: "put", Value: b})
				n++
				return nil
			}))
			if n != 256 {
				t.Fatal(n)
			}
			batch.Ops = append(batch.Ops, RecordOp{Key: string([]byte{0xfe, 0x01}), Op: "put", Value: []byte{0xff, 0x00, 0xfe}}, RecordOp{Key: "source/empty", Op: "put", Value: []byte{}})
		}
		r, e := s.RecordsCommit(head.ID, &batch)
		must(e)
		head = r.Root
		file := filepath.Join(t.TempDir(), fmt.Sprintf("full-%d.archive", round))
		w, e := os.Create(file)
		must(e)
		st, e := writeArchive(s, nil, []archiveRoot{{Kind: "records", ID: head.ID, Generation: head.Gen}}, w, archiveOptions{codec: archLZMA, workers: 2})
		must(e)
		must(w.Close())
		verified, e := verifyArchives([]string{file})
		must(e)
		if len(verified) != 1 || verified[0].Status != "verified" {
			t.Fatal(verified)
		}
		f, e := os.Open(file)
		must(e)
		info, e := f.Stat()
		must(e)
		a, e := openArchive(f, info.Size(), file)
		must(e)
		if len(a.hdr.Roots) != 1 || a.hdr.External != 0 {
			t.Fatal("standalone archive only")
		}
		ar := a.hdr.Roots[0]
		if ar.Record == nil {
			t.Fatal("missing native root receipt")
		}
		raw, e := a.record(int(*ar.Record))
		must(e)
		recorded, e := parseRecordsRoot(raw)
		must(e)
		if recorded.commit != head.commit || !bytes.Equal(raw, head.raw) {
			t.Fatal("root receipt")
		}
		dest, e := OpenStore(t.TempDir())
		must(e)
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		stats := VolumeCommitStats{}
		sink := dest.newVolSink(head.ValueBytes, &stats)
		rows, kb, vb := catalogRows5038(t, a, ar, sink)
		if int64(len(rows)) != head.Records || kb != head.KeyBytes || vb != head.ValueBytes {
			t.Fatal("catalog counts")
		}
		tree, e := recMap.edit(dest, sink, volRef{}, rows)
		must(e)
		must(sink.flush())
		sink.abort()
		if tree != head.tree {
			t.Fatal("canonical tree differs", tree, head.tree)
		}
		clone := *recorded
		clone.tree = tree
		clone.seal()
		if clone.commit != head.commit || !bytes.Equal(clone.raw, head.raw) {
			t.Fatal("exact root bytes not reconstructed")
		}
		// Independent native iteration from the reconstructed map; no original node bytes copied.
		v := ftView{s: dest, kind: recMap, tree: tree}
		it := v.iter("")
		i := 0
		for it.next() {
			if i >= len(rows) || it.key != rows[i].key || !bytes.Equal(it.val, rows[i].val) {
				t.Fatal("native replay rows", i)
			}
			i++
		}
		must(it.err())
		if i != len(rows) {
			t.Fatal(i, len(rows))
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		var nodeRaw, metaStored, catStored, catRaw int64
		var nodeCount int
		for i := 0; i < int(a.hdr.Records); i++ {
			if a.rec(i)[36] == archNode {
				nodeRaw += int64(a.recLen(i))
				nodeCount++
			}
		}
		for _, x := range a.rows {
			switch x.typ {
			case archMemberCatalog:
				catStored += x.stored
				catRaw += x.raw
			case archMemberBlock:
				if x.first >= uint64(a.content) {
					metaStored += x.stored
				}
			}
		}
		if nodeRaw != stats.NodeBytes || int64(nodeCount) != stats.NodesNew {
			t.Fatal("node inventory not exact", nodeRaw, stats.NodeBytes, nodeCount, stats.NodesNew)
		}
		t.Logf("label=%s generation=%d records=%d key_bytes=%d value_bytes=%d root=%x tree=%x node_raw=%d nodes=%d metadata_block_wire=%d catalog_raw=%d catalog_wire=%d archive_bytes=%d total_alloc=%d reconstruct_ms=%d exact=true", label, head.Gen, head.Records, kb, vb, head.commit, tree.sum, nodeRaw, nodeCount, metaStored, catRaw, catStored, st.ArchiveBytes, after.TotalAlloc-before.TotalAlloc, elapsed.Milliseconds())
		must(dest.Close())
		must(f.Close())
	}
}

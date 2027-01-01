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
	"io"
	"os"
	"path/filepath"
	"testing"
)

type shardProof5151 struct {
	File       string `json:"file"`
	Phase      int    `json:"phase"`
	Width      int    `json:"width"`
	Start      int    `json:"start"`
	Count      int    `json:"count"`
	Gen        uint64 `json:"generation"`
	Commitment string `json:"commitment"`
	Schema     string `json:"schema"`
	SHA        string `json:"sha"`
	PrefixSHA  string `json:"prefix_sha"`
	Prefix     int    `json:"prefix"`
}

func parquetPrefix5151(b []byte) (int, error) {
	if len(b) < 12 || string(b[:4]) != "PAR1" || string(b[len(b)-4:]) != "PAR1" {
		return 0, fmt.Errorf("Parquet envelope")
	}
	n := uint64(binary.LittleEndian.Uint32(b[len(b)-8:]))
	if n > uint64(len(b)-12) {
		return 0, fmt.Errorf("footer bounds")
	}
	return len(b) - 8 - int(n), nil
}
func TestTypedDerivedParquetFooter5151(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS_ROOT5151")
	out := os.Getenv("ZS_OUT5151")
	must(os.MkdirAll(out, 0700))
	f, e := os.Open(filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var sizes []uint64
	var names []string
	for sc.Scan() {
		var r struct {
			V        uint64
			Filename string
		}
		must(json.Unmarshal(sc.Bytes(), &r))
		sizes = append(sizes, r.V)
		names = append(names, r.Filename)
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(sizes) != 21559 {
		t.Fatal(len(sizes))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 3, Name: "filename", Type: TypedType{Kind: TypedText}, Since: 1}}}
	head, e := s.TypedCreate(schema, "real typed Parquet derivation")
	must(e)
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	b := TypedBatch{Expect: head.Gen}
	for i, v := range sizes {
		b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(v)}, {ID: 3, TypedValue: TypedBytes(names[i])}}})
	}
	q, e := s.TypedCommit(head.ID, &b)
	must(e)
	head = q.Root
	widths := []int{512, 2048}
	type arms struct {
		stock, alt *FileTreeRoot
		last       map[string][]byte
		old        [2]map[[32]byte]int64
	}
	aa := make([]arms, len(widths))
	for i := range aa {
		a := &aa[i]
		a.stock, e = s.FileTreeCreate()
		must(e)
		a.alt, e = s.FileTreeCreate()
		must(e)
		a.last = map[string][]byte{}
		a.old = [2]map[[32]byte]int64{{}, {}}
	}
	var receipts []shardProof5151
	series := newUUIDv7()
	var caps []*CaptureResult
	readFile := func(r *FileTreeReader, name string) []byte {
		f, e := r.Open(name)
		must(e)
		b := make([]byte, f.Info.Size)
		n, e := f.ReadAt(b, 0)
		if e != nil && e != io.EOF {
			must(e)
		}
		if n != len(b) {
			t.Fatal("short output", name)
		}
		return b
	}
	sum := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	for phase := 0; phase < 3; phase++ {
		if phase > 0 {
			batch := TypedBatch{Expect: head.Gen}
			for j := 0; j < 20; j++ {
				i := 17 + j
				if phase == 1 {
					names[i] += ".changed"
					batch.Ops = append(batch.Ops, TypedOp{Op: "update", Key: key(i), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(names[i])}}})
				} else {
					sizes[i] += uint64(1000 + j)
					batch.Ops = append(batch.Ops, TypedOp{Op: "update", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(sizes[i])}}})
				}
			}
			r, e := s.TypedCommit(head.ID, &batch)
			must(e)
			head = r.Root
		}
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		members := []CaptureMember{{Name: "source", Kind: "records", ID: head.ID}}
		for wi, width := range widths {
			a := &aa[wi]
			sw, e := s.FileTreeOpen(a.stock.Tree, a.stock.Gen)
			must(e)
			aw, e := s.FileTreeOpen(a.alt.Tree, a.alt.Gen)
			must(e)
			var full, literal, previousPrefix, decoded int64
			unchanged, changed := 0, 0
			now := map[string][]byte{}
			for lo := 0; lo < len(sizes); lo += width {
				hi := min(lo+width, len(sizes))
				name := fmt.Sprintf("part-%05d.parquet", lo/width)
				var buf bytes.Buffer
				scan, e := rd.WriteParquet(&buf, TypedScan{Fields: []string{"id", "size"}, From: key(lo), To: key(hi), Limit: recScanMax, MaxBytes: 1 << 30}, 512, 16<<20, "zstd")
				must(e)
				if scan.Rows != hi-lo || scan.Next != "" {
					t.Fatal("incomplete shard", lo, scan)
				}
				p := buf.Bytes()
				fo, e := parquetPrefix5151(p)
				must(e)
				full += int64(len(p))
				decoded += scan.RowBytes + scan.LargeBytes
				now[name] = p
				must(sw.Apply(&FileTreeOp{Op: "put", Path: name, Data: p}))
				prior := a.last[name]
				reuse := false
				if len(prior) > 0 {
					oldfo, e := parquetPrefix5151(prior)
					must(e)
					reuse = fo == oldfo && bytes.Equal(prior[:oldfo], p[:fo])
					// Native file-level source receipt MUST change with every source generation,
					// even if selected values and all data pages are byte-identical.
					if bytes.Equal(prior, p) {
						t.Fatal("generation metadata stale", phase, name)
					}
				}
				if reuse {
					unchanged++
					n := int64(fo)
					src := ComposeSource{Tree: a.alt.Tree, Generation: a.alt.Gen, Commitment: hex.EncodeToString(a.alt.commit[:]), Path: name}
					must(aw.Apply(&FileTreeOp{Op: "compose", Path: name, All: true, SHA256: sum(p), Ranges: []RootRange{{From: &src, Length: &n}, {Data: p[fo:]}}}))
					previousPrefix += n
					literal += int64(len(p) - fo)
				} else {
					changed++
					must(aw.Apply(&FileTreeOp{Op: "put", Path: name, Data: p}))
					literal += int64(len(p))
				}
				fn := fmt.Sprintf("w%d-p%d-%s", width, phase, name)
				must(os.WriteFile(filepath.Join(out, fn), p, 0600))
				receipts = append(receipts, shardProof5151{fn, phase, width, lo, hi - lo, head.Gen, hex.EncodeToString(head.commit[:]), hex.EncodeToString(rd.Schema().hash[:]), sum(p), sum(p[:fo]), fo})
			}
			if phase == 1 && (unchanged != len(now) || changed != 0) {
				t.Fatal("unselected edit data pages", width, unchanged, changed)
			}
			if phase == 2 && (changed != 1 || unchanged != len(now)-1) {
				t.Fatal("selected edit data pages", width, unchanged, changed)
			}
			var named, copied int64
			if aw.from != nil {
				named, copied = aw.from.named, aw.from.copied
			}
			a.stock, e = sw.Commit()
			must(e)
			a.alt, e = aw.Commit()
			must(e)
			must(sw.Close())
			must(aw.Close())
			t.Logf("phase=%d width=%d files=%d data_prefix_same=%d data_changed=%d all_file_bytes=%d compose_new_literal=%d requested_old_prefix=%d native_named=%d native_copy=%d source_scan_bytes=%d", phase, width, len(now), unchanged, changed, full, literal, previousPrefix, named, copied, decoded)
			for arm, r := range []*FileTreeRoot{a.stock, a.alt} {
				reader, e := s.FileTreeOpenReader(r.Tree, r.Gen)
				must(e)
				seen := map[[32]byte]int64{}
				for name, p := range now {
					if !bytes.Equal(readFile(reader, name), p) {
						t.Fatal("reassembled file mismatch", phase, width, arm, name)
					}
					ff, e := reader.Open(name)
					must(e)
					ex, e := reader.st.view.extents(ff.Info.Ino, 0, ff.Info.Size)
					must(e)
					for _, x := range ex {
						x.chunks(func(d [32]byte, n int64) {
							if old, ok := seen[d]; ok && old != n {
								t.Fatal("digest length")
							}
							seen[d] = n
						})
					}
				}
				var total, added int64
				for d, n := range seen {
					total += n
					if _, ok := a.old[arm][d]; !ok {
						added += n
					}
				}
				t.Logf("phase=%d width=%d arm=%d exact_reassembled=%d unique_extent_raw_bytes=%d new_vs_prior_referenced_raw_bytes=%d unique_extents=%d", phase, width, arm, len(now), total, added, len(seen))
				a.old[arm] = seen
				must(reader.Close())
			}
			a.last = now
			members = append(members, CaptureMember{Name: fmt.Sprintf("whole%d", width), Kind: "tree", ID: a.stock.Tree}, CaptureMember{Name: fmt.Sprintf("compose%d", width), Kind: "tree", ID: a.alt.Tree})
		}
		cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: phase == 0, Name: "typed-parquet-derivation-test", Operation: newUUIDv7(), Members: members}, nil)
		must(e)
		if len(cap.Missing) != 0 || len(cap.Members) != 5 {
			t.Fatal(cap)
		}
		found := false
		for _, m := range cap.Members {
			if m.Name == "source" {
				found = m.Generation == head.Gen && m.Commitment == hex.EncodeToString(head.commit[:])
			}
		}
		if !found {
			t.Fatal("wrong source capture")
		}
		caps = append(caps, cap)
		must(rd.Close())
	}
	for _, c := range caps {
		r, e := s.CaptureAt(series, c.Generation, true)
		must(e)
		if r.Commitment != c.Commitment || len(r.Missing) != 0 {
			t.Fatal("historical capture", r)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	proof, e := json.Marshal(receipts)
	must(e)
	must(os.WriteFile(filepath.Join(out, "receipt.json"), proof, 0600))
	t.Logf("actual native source rows=%d files_verified=%d historical_capture_generations=%d", len(sizes), len(receipts), len(caps))
}

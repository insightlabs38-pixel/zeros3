package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeFAI4122(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type item struct {
		path string
		sha  [32]byte
		raw  []byte
	}
	type pathRecord struct{ Path, SHA string }
	type producerMap struct {
		Header, Record, Core, Case string
		Layout                     [][]json.RawMessage
	}
	var inputs []item
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	w, e := s.fileTreeNew()
	must(e)
	seen := map[string]bool{}
	put := func(p string, b []byte) {
		t.Helper()
		if seen[p] {
			return
		}
		seen[p] = true
		op := FileTreeOp{Op: "put", Path: p, Data: b}
		must(w.Apply(&op))
	}
	add := func(raw []byte, layout FASTAFileLayout) {
		b, e := json.Marshal(layout)
		must(e)
		p := fmt.Sprintf("/layout-%d", len(inputs))
		put(p, b)
		inputs = append(inputs, item{p, sha256.Sum256(b), raw})
	}
	wireRecord := func(header, core, side []byte, canonical, original [32]byte, runs []FASTAFileLineRun) FASTAFileRecordLayout {
		r := FASTAFileRecordLayout{Header: header, CorePath: fmt.Sprintf("/core-%x", sha256.Sum256(core)), CoreWireSHA: sha256.Sum256(core), CanonicalSHA: canonical, OriginalSHA: original, Runs: runs}
		put(r.CorePath, core)
		if len(side) > 0 {
			r.CaseWireSHA = sha256.Sum256(side)
			r.CasePath = fmt.Sprintf("/case-%x", r.CaseWireSHA)
			put(r.CasePath, side)
		}
		return r
	}
	hashText := func(v string) [32]byte {
		b, e := hex.DecodeString(v)
		must(e)
		if len(b) != 32 {
			t.Fatal("digest")
		}
		var h [32]byte
		copy(h[:], b)
		return h
	}
	for _, kind := range []string{"unmasked", "masked"} {
		root := os.Getenv("ZS4122_" + map[string]string{"unmasked": "UNMASKED", "masked": "MASKED"}[kind])
		manifest := "/tmp/zs-resume/studies/4088/out/result.json"
		if kind == "masked" {
			manifest = "/tmp/zs-resume/studies/4094/out/result.json"
		}
		var m struct {
			Sources []struct{ Raw, Map pathRecord }
		}
		b, e := os.ReadFile(manifest)
		must(e)
		must(json.Unmarshal(b, &m))
		load := func(p string) []byte { t.Helper(); v, e := os.ReadFile(filepath.Join(root, p)); must(e); return v }
		for _, q := range m.Sources {
			raw := load(q.Raw.Path)
			if sha256.Sum256(raw) != hashText(q.Raw.SHA) {
				t.Fatal("actual file identity")
			}
			mapBytes := load(q.Map.Path)
			if sha256.Sum256(mapBytes) != hashText(q.Map.SHA) {
				t.Fatal("actual independent layout")
			}
			var records []producerMap
			if kind == "unmasked" {
				must(json.Unmarshal(mapBytes, &records))
			} else {
				var r producerMap
				must(json.Unmarshal(mapBytes, &r))
				records = []producerMap{r}
			}
			if len(records) == 0 {
				t.Fatal("producer records")
			}
			layout := FASTAFileLayout{Version: 1}
			off := 0
			for _, r := range records {
				header, e := hex.DecodeString(r.Header)
				must(e)
				if len(header) > len(raw)-off || !bytes.Equal(header, raw[off:off+len(header)]) {
					t.Fatal("header identity")
				}
				off += len(header)
				h := sha256.New()
				var runs []FASTAFileLineRun
				for _, z := range r.Layout {
					if len(z) != 3 {
						t.Fatal("layout schema")
					}
					var width, count int
					var endHex string
					must(json.Unmarshal(z[0], &width))
					must(json.Unmarshal(z[1], &endHex))
					must(json.Unmarshal(z[2], &count))
					end, e := hex.DecodeString(endHex)
					must(e)
					if width < 0 || count <= 0 {
						t.Fatal("geometry")
					}
					for j := 0; j < count; j++ {
						if width+len(end) > len(raw)-off {
							t.Fatal("source extent")
						}
						h.Write(raw[off : off+width])
						off += width
						if !bytes.Equal(raw[off:off+len(end)], end) {
							t.Fatal("ending")
						}
						off += len(end)
					}
					runs = append(runs, FASTAFileLineRun{int64(width), int64(count), string(end)})
				}
				var original [32]byte
				copy(original[:], h.Sum(nil))
				var core, side []byte
				var canonical [32]byte
				if kind == "unmasked" {
					core = load("records/" + r.Record + ".fas")
					canonical = hashText(r.Record)
					if canonical != original {
						t.Fatal("source record")
					}
				} else {
					core = load("core/" + r.Core + ".fas")
					canonical = hashText(r.Core)
					if r.Case != "" {
						side = load("side/" + r.Case + ".case")
						if sha256.Sum256(side) != hashText(r.Case) {
							t.Fatal("case identity")
						}
					}
				}
				layout.Records = append(layout.Records, wireRecord(header, core, side, canonical, original, runs))
			}
			if off != len(raw) {
				t.Fatal("source coverage")
			}
			add(raw, layout)
		}
	}
	// Explicit controlled mixed line geometry, empty record, final unterminated body.
	layout := FASTAFileLayout{Version: 1}
	enc, e := EncodeExactFASTARecord(nil, 1)
	must(e)
	layout.Records = append(layout.Records, wireRecord([]byte(">empty\r\n"), enc.Core, enc.Case, enc.CoreSHA, enc.OriginalSHA, []FASTAFileLineRun{{0, 1, "\r\n"}}))
	body := []byte("aCGtNNNN")
	enc, e = EncodeExactFASTARecord(body, 64)
	must(e)
	layout.Records = append(layout.Records, wireRecord([]byte(">mixed\n"), enc.Core, enc.Case, enc.CoreSHA, enc.OriginalSHA, []FASTAFileLineRun{{2, 1, "\r\n"}, {1, 1, "\r"}, {1, 1, "\n"}, {0, 1, "\n"}, {4, 1, ""}}))
	add([]byte(">empty\r\n\r\n>mixed\naC\r\nG\rt\n\nNNNN"), layout)
	if len(inputs) != 26 {
		t.Fatal("source inventory", len(inputs))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	lim := FASTAFileViewLimits{FileBytes: 64 << 20, LayoutBytes: 2 << 20, TotalEncodedBytes: 64 << 20, Records: 64, Runs: 100000, TotalExceptions: 1 << 20, Record: FASTARecordViewLimits{32 << 20, 32 << 20, 1 << 20}}
	ctx := context.Background()
	var fai struct {
		Results []struct {
			SHA, FaiSHA string
			FaiBytes    int64
		}
	}
	fb, e := os.ReadFile("/tmp/zs-resume/studies/4121/out/result.json")
	must(e)
	must(json.Unmarshal(fb, &fai))
	if len(fai.Results) != 25 {
		t.Fatal("external FAI inventory")
	}
	queries := 0
	var openNS, readNS time.Duration
	for i, q := range inputs {
		h := sha256.Sum256(q.raw)
		now := time.Now()
		v, e := s.FileTreeOpenFASTAFile(ctx, root.Tree, root.Gen, q.path, root.Commitment(), q.sha, h, int64(len(q.raw)), lim)
		must(e)
		openNS += time.Since(now)
		if v.Size() != int64(len(q.raw)) {
			t.Fatal("source size")
		}
		if i < 25 {
			expected := fai.Results[i]
			if fmt.Sprintf("%x", h) != expected.SHA {
				t.Fatal("independent FAI source")
			}
			wire, e := v.FAI(ctx, 1<<20)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(wire)) != expected.FaiSHA || int64(len(wire)) != expected.FaiBytes {
				t.Fatal("standard index identity", i)
			}
			if wire, e = v.FAI(ctx, expected.FaiBytes-1); e == nil || wire != nil {
				t.Fatal("index output bound")
			}
		} else {
			if wire, e := v.FAI(ctx, 1<<20); e == nil || wire != nil {
				t.Fatal("irregular layout accepted as conventional index")
			}
		}

		rng := rand.New(rand.NewSource(int64(4119 + i)))
		for _, sz := range []int{1, 7, 4096, 65536, 1048576} {
			sz = min(sz, len(q.raw))
			for j := 0; j < 32; j++ {
				off := rng.Intn(len(q.raw) - sz + 1)
				if j == 0 {
					off = 0
				}
				if j == 1 {
					off = len(q.raw) - sz
				}
				b := make([]byte, sz)
				now = time.Now()
				n, e := v.ReadAt(b, int64(off))
				readNS += time.Since(now)
				if n != sz || e != nil || !bytes.Equal(b, q.raw[off:off+sz]) {
					t.Fatal(i, off, sz, n, e)
				}
				queries++
			}
		}
		b := make([]byte, 7)
		n, e := v.ReadAt(b, int64(len(q.raw)-3))
		if n != 3 || e != io.EOF || !bytes.Equal(b[:n], q.raw[len(q.raw)-3:]) {
			t.Fatal("partial EOF")
		}
		if n, e = v.ReadAt(b, -1); n != 0 || e == nil {
			t.Fatal("negative")
		}
		if i == 0 {
			var wg sync.WaitGroup
			for j := 0; j < 4; j++ {
				wg.Add(1)
				go func(j int) {
					defer wg.Done()
					off := len(q.raw) * j / 4
					sz := min(65536, len(q.raw)-off)
					p := make([]byte, sz)
					n, e := v.ReadAt(p, int64(off))
					if n != sz || e != nil || !bytes.Equal(p, q.raw[off:off+sz]) {
						t.Error("concurrent pinned range", n, e)
					}
				}(j)
			}
			wg.Wait()
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			op := FileTreeOp{Op: "put", Path: q.path, Data: []byte("replacement")}
			must(w.Apply(&op))
			next, e := w.Commit()
			must(e)
			must(w.Close())
			b = make([]byte, min(4096, len(q.raw)))
			if n, e := v.ReadAt(b, 0); n != len(b) || e != nil || !bytes.Equal(b, q.raw[:len(b)]) {
				t.Fatal("old generation")
			}
			if bad, e := s.FileTreeOpenFASTAFile(ctx, root.Tree, next.Gen, q.path, next.Commitment(), q.sha, h, int64(len(q.raw)), lim); e == nil {
				bad.Close()
				t.Fatal("new generation accepted old layout")
			}
		}
		must(v.Close())
		must(v.Close())
		if n, e = v.ReadAt(b, 0); n != 0 || e == nil {
			t.Fatal("closed")
		}
	}
	q := inputs[len(inputs)-1]
	h := sha256.Sum256(q.raw)
	r := root.Commitment()
	bad := [32]byte{1}
	reject := func(label string, c context.Context, r, w, h [32]byte, size int64, l FASTAFileViewLimits) {
		t.Helper()
		v, e := s.FileTreeOpenFASTAFile(c, root.Tree, root.Gen, q.path, r, w, h, size, l)
		if e == nil {
			v.Close()
			t.Fatal(label)
		}
	}
	reject("root", ctx, bad, q.sha, h, int64(len(q.raw)), lim)
	reject("wire", ctx, r, bad, h, int64(len(q.raw)), lim)
	reject("source", ctx, r, q.sha, bad, int64(len(q.raw)), lim)
	reject("size", ctx, r, q.sha, h, int64(len(q.raw))-1, lim)
	short := lim
	short.LayoutBytes = 1
	reject("layout cap", ctx, r, q.sha, h, int64(len(q.raw)), short)
	short = lim
	short.TotalEncodedBytes = 1
	reject("encoded cap", ctx, r, q.sha, h, int64(len(q.raw)), short)
	short = lim
	short.Runs = 1
	reject("run cap", ctx, r, q.sha, h, int64(len(q.raw)), short)
	c, cancel := context.WithCancel(ctx)
	cancel()
	reject("cancel", c, r, q.sha, h, int64(len(q.raw)), lim)
	t.Logf("26 actual/control source layouts, %d exact selected queries plus complete source proof, reopen, generation, cap and identity controls; openNS=%d queryNS=%d", queries, openNS.Nanoseconds(), readNS.Nanoseconds())
}

func TestBacklogNativeFAIControls4122(t *testing.T) {
	type record struct {
		h, b []byte
		r    []FASTAFileLineRun
	}
	type control struct {
		name     string
		rs       []record
		expected string
	}
	cases := []control{
		{"single LF", []record{{[]byte(">one\n"), []byte("ACGT"), []FASTAFileLineRun{{4, 1, ""}}}}, "one\t4\t5\t4\t5\n"},
		{"single CRLF", []record{{[]byte(">one\r\n"), []byte("ACGT"), []FASTAFileLineRun{{4, 1, ""}}}}, "one\t4\t6\t4\t5\n"},
		{"embedded space", []record{{[]byte(">one\n"), []byte("AC GT"), []FASTAFileLineRun{{5, 1, "\n"}}}}, ""},
		{"embedded tab", []record{{[]byte(">one\n"), []byte("AC\tGT"), []FASTAFileLineRun{{5, 1, "\n"}}}}, ""},
		{"ambiguous header within body", []record{{[]byte(">one\n"), []byte(">two"), []FASTAFileLineRun{{4, 1, "\n"}}}}, ""},
		{"duplicate", []record{{[]byte(">one\n"), []byte("ACGT"), []FASTAFileLineRun{{4, 1, "\n"}}}, {[]byte(">one other\n"), []byte("AC"), []FASTAFileLineRun{{2, 1, "\n"}}}}, ""},
		{"empty", []record{{[]byte(">empty\n"), nil, nil}, {[]byte(">one\n"), []byte("AC"), []FASTAFileLineRun{{2, 1, "\n"}}}}, ""},
		{"CR only", []record{{[]byte(">one\r"), []byte("ACGTAC"), []FASTAFileLineRun{{4, 1, "\r"}, {2, 1, "\r"}}}}, ""},
	}
	for _, q := range cases {
		t.Run(q.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.fileTreeNew()
			must(e)
			put := func(p string, b []byte) { op := FileTreeOp{Op: "put", Path: p, Data: b}; must(w.Apply(&op)) }
			var raw []byte
			layout := FASTAFileLayout{Version: 1}
			for i, r := range q.rs {
				enc, e := EncodeExactFASTARecord(r.b, int64(len(r.b))+1)
				must(e)
				cp := fmt.Sprintf("/core-%d", i)
				put(cp, enc.Core)
				x := FASTAFileRecordLayout{Header: r.h, CorePath: cp, CoreWireSHA: sha256.Sum256(enc.Core), CanonicalSHA: enc.CoreSHA, OriginalSHA: enc.OriginalSHA, Runs: r.r}
				if len(enc.Case) > 0 {
					p := fmt.Sprintf("/case-%d", i)
					put(p, enc.Case)
					x.CasePath = p
					x.CaseWireSHA = sha256.Sum256(enc.Case)
				}
				layout.Records = append(layout.Records, x)
				raw = append(raw, r.h...)
				off := 0
				for _, run := range r.r {
					for j := int64(0); j < run.Count; j++ {
						raw = append(raw, r.b[off:off+int(run.LineBytes)]...)
						off += int(run.LineBytes)
						raw = append(raw, run.Ending...)
					}
				}
				if off != len(r.b) {
					t.Fatal("body control")
				}
			}
			b, e := json.Marshal(layout)
			must(e)
			put("/layout", b)
			root, e := w.Commit()
			must(e)
			must(w.Close())
			lim := FASTAFileViewLimits{FileBytes: 1 << 20, LayoutBytes: 1 << 20, TotalEncodedBytes: 1 << 20, Records: 8, Runs: 32, TotalExceptions: 1024, Record: FASTARecordViewLimits{1 << 20, 1 << 20, 1024}}
			v, e := s.FileTreeOpenFASTAFile(context.Background(), root.Tree, root.Gen, "/layout", root.Commitment(), sha256.Sum256(b), sha256.Sum256(raw), int64(len(raw)), lim)
			must(e)
			defer v.Close()
			got, e := v.FAI(context.Background(), 1024)
			if q.expected == "" {
				if e == nil || got != nil {
					t.Fatal("ambiguous index accepted")
				}
			} else {
				if e != nil || string(got) != q.expected {
					t.Fatal("standard index", string(got), e)
				}
			}
			// Unsupported standard FAI geometry never invalidates byte-exact file restore.
			p := make([]byte, len(raw))
			if n, e := v.ReadAt(p, 0); n != len(p) || e != nil || !bytes.Equal(p, raw) {
				t.Fatal("source recovery", n, e)
			}
		})
	}
}

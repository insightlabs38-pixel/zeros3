package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func stockZipReadRange809(c *repCall, off, n int64, w io.Writer) error {
	var rejected int
	segs, err := zipParseRejectedBacking(c, &rejected)
	if err != nil {
		return err
	}
	nt := len(c.Rep.Members) - 1
	body, err := c.bodyAt(&c.Rep.Members[nt])
	if err != nil {
		return err
	}
	end := off + n
	i, _ := slices.BinarySearchFunc(segs, off, func(s zipSeg, x int64) int { return cmp.Compare(s.out+s.outLen, x+1) })
	j, _ := slices.BinarySearchFunc(segs, end, func(s zipSeg, x int64) int { return cmp.Compare(s.out, x) })
	if err := c.decodeWork().step(int64(j - i)); err != nil {
		return err
	}
	// entries read their small slices in stream order: one read-ahead window instead of a body read each
	var plain io.ReaderAt = body
	if j > i {
		last := &segs[j-1]
		plainEnd := last.plain + last.plainLen
		if last.kind == zipSegStored && end < last.out+last.outLen {
			// STORED is one-to-one, unlike decoded DEFLATE plaintext.
			plainEnd = last.plain + end - last.out
		}
		plain = &zipAhead{ra: body, size: plainEnd}
	}
	clip := func(c *repCall, k int, w io.Writer) error {
		s := &segs[k]
		return zipWriteWithRejectedBacking(c, k, s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w, rejected)
	}
	workers := min(runtime.GOMAXPROCS(0), 4)
	if j-i < 8 || workers < 2 {
		for k := i; k < j; k++ {
			if err := clip(c, k, w); err != nil {
				return err
			}
		}
		return nil
	}
	// several entries: replayed concurrently in bounded batches, written in order
	for lo := i; lo < j; {
		hi, batch := lo, int64(0)
		pa, pb := int64(-1), int64(0) // the batch's plaintext span
		for hi < j && (hi == lo || batch+segs[hi].plainLen < zipAheadBytes && hi-lo < 256) {
			if sg := &segs[hi]; sg.kind != zipSegRaw && sg.plainLen > 0 {
				if pa < 0 || sg.plain < pa {
					pa = sg.plain
				}
				pb = max(pb, sg.plain+sg.plainLen)
			}
			batch += segs[hi].plainLen
			hi++
		}
		if za, ok := plain.(*zipAhead); ok && pa >= 0 && pa < za.size {
			if err := za.cover(pa, pb); err != nil { // load the batch's span before its workers start
				return err
			}
		}
		// each entry leaves as soon as those before it have
		type entry struct {
			buf  bytes.Buffer
			err  error
			tr   repCodecTrace
			done chan struct{}
		}
		outs := make([]entry, hi-lo)
		for i := range outs {
			outs[i].done = make(chan struct{})
		}
		var next atomic.Int32
		var stop atomic.Bool
		var wg sync.WaitGroup
		for range min(workers, len(outs)) {
			wg.Go(func() {
				for i := int(next.Add(1)) - 1; i < len(outs); i = int(next.Add(1)) - 1 {
					e := &outs[i]
					if !stop.Load() {
						cc := *c // a trace per worker (the shared seeker records into it)
						cc.work, cc.declared, cc.scratch, cc.trace = nil, nil, nil, &e.tr
						e.err = clip(&cc, lo+i, &e.buf)
					}
					close(e.done)
				}
			})
		}
		var err error
		for i := range outs {
			e := &outs[i]
			<-e.done
			c.codecTrace().add(e.tr)
			if err = e.err; err == nil {
				_, err = w.Write(e.buf.Bytes())
			}
			if err != nil {
				stop.Store(true)
				break
			}
			e.buf = bytes.Buffer{}
		}
		wg.Wait()
		if err != nil {
			return err
		}
		lo = hi
	}
	return nil
}

type countAt809 struct {
	ra           io.ReaderAt
	mu           sync.Mutex
	reads, bytes int64
}

func (c *countAt809) ReadAt(b []byte, off int64) (int, error) {
	n, e := c.ra.ReadAt(b, off)
	c.mu.Lock()
	c.reads++
	c.bytes += int64(n)
	c.mu.Unlock()
	return n, e
}
func zipFixture809(t *testing.T, root string, mixed bool) []byte {
	t.Helper()
	goSrc, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	elf, e := os.ReadFile(filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for i := 0; i < 96; i++ {
		method := uint16(zip.Store)
		if mixed && i >= 48 && i%5 == 0 {
			method = zip.Deflate
		}
		h := &zip.FileHeader{Name: fmt.Sprintf("member/%03d.bin", i), Method: method}
		x, e := w.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		src := goSrc
		if i%2 == 1 {
			src = elf
		}
		n := []int{8192, 32768, 65536}[i%3]
		at := i * 19433 % (len(src) - n)
		if _, e = x.Write(src[at : at+n]); e != nil {
			t.Fatal(e)
		}
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return out.Bytes()
}

type zipWriter809 struct {
	bytes.Buffer
	calls int
}

func (w *zipWriter809) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == 3 {
		return 0, fmt.Errorf("controlled local ZIP writer stop")
	}
	return w.Buffer.Write(p)
}
func TestBacklogZipCopy809(t *testing.T) {
	rootDir := os.Getenv("ZEROS3_BACKLOG_809_ROOT")
	type fixture struct {
		name string
		raw  []byte
	}
	var fs []fixture
	fs = append(fs, fixture{"stored", zipFixture809(t, rootDir, false)}, fixture{"mixed", zipFixture809(t, rootDir, true)})
	raw, e := os.ReadFile(filepath.Join(rootDir, "dex111-corpus/kiss-228.apk"))
	if e != nil {
		t.Fatal(e)
	}
	fs = append(fs, fixture{"actual-apk", raw})
	successful := 0
	for _, f := range fs {
		t.Run(f.name, func(t *testing.T) {
			d := t.TempDir()
			s, e := OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			put := func(k string, r io.Reader, n int64) {
				done := s.beginOp()
				ing, e := s.ingestStream(r, true, ingestOptions{size: n, overlapFlush: true})
				if e == nil {
					ct := "application/octet-stream"
					if k == "archive.zip" {
						ct = "application/zip"
					}
					_, e = s.commitIngested("b", k, ing, ct, nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			put("archive.zip", bytes.NewReader(f.raw), int64(len(f.raw)))
			ent, e := s.lookupObject("b", "archive.zip")
			if e != nil {
				t.Fatal(e)
			}
			man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			canon := &repCanon{}
			rr, _, e := s.repConstructOpt(man, nil, nil, 0, false, nil, canon, false)
			if e != nil {
				t.Logf("native representation declined %v", e)
				if f.name != "actual-apk" {
					t.Fatal(e)
				}
				return
			}
			if canon.File == nil {
				t.Fatal("missing canonical native body")
			}
			defer canon.close()
			put("canonical", io.NewSectionReader(canon.File, 0, canon.Size), canon.Size)
			ce, e := s.lookupObject("b", "canonical")
			if e != nil {
				t.Fatal(e)
			}
			cm, e := s.readVerifiedManifest(ce.manifestUUID, ce.manifestSHA256)
			if e != nil || cm.ObjectSHA256 != fmt.Sprintf("%x", canon.SHA) {
				t.Fatal("canonical identity", e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			open := func() (*storeRepSource, *authObjAt, *countAt809, *repCall, error) {
				src := s.newRepSource(rr.Descs, nil)
				body := s.newAuthObjAt(cm)
				ctr := &countAt809{ra: body}
				env := &repEnv{Src: src, Limits: repProdLimits, Cache: s.repCache(), Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
					if id != canon.SHA || size != canon.Size {
						return nil, fmt.Errorf("wrong canonical body")
					}
					return ctr, nil
				}}
				c, e := env.open(rr.Rep)
				return src, body, ctr, c, e
			}
			src, body, _, c, e := open()
			if e != nil {
				t.Fatal(e)
			}
			if c.Rep.Kind != repKindZip {
				src.close()
				body.close()
				if f.name != "actual-apk" {
					t.Fatal("expected native ZIP", c.Rep.Kind)
				}
				t.Log("actual archive not native ZIP")
				return
			}
			segs, e := zipParse(c)
			if e != nil {
				t.Fatal(e)
			}
			var out bytes.Buffer
			n, sum, e := c.env.reconstruct(rr.Rep, &out)
			src.close()
			body.close()
			if e != nil || n != int64(len(f.raw)) || sum != sha256.Sum256(f.raw) || !bytes.Equal(out.Bytes(), f.raw) {
				t.Fatal("native original archive proof", e)
			}
			successful++
			first, last := 0, 0
			bestLo, bestHi := 0, 0
			heavy := 0
			for i, z := range segs {
				if z.kind == zipSegRaw || z.kind == zipSegStored {
					if i == 0 || last != i {
						first = i
					}
					last = i + 1
					if last-first > bestHi-bestLo {
						bestLo, bestHi = first, last
					}
				} else {
					heavy++
					last = -1
				}
			}
			t.Logf("zipcopy809 fixture=%s segs=%d heavy=%d pure_span=%d archive_bytes=%d canonical=%d", f.name, len(segs), heavy, bestHi-bestLo, len(f.raw), canon.Size)
			if bestHi-bestLo < 8 && f.name != "actual-apk" {
				t.Fatal("no eligible pure-copy batch")
			}
			spans := [][2]int64{{0, int64(len(f.raw))}, {0, 32}, {int64(len(f.raw)) - 128, 128}}
			if bestHi-bestLo >= 8 {
				off := segs[bestLo].out
				end := segs[bestHi-1].out + segs[bestHi-1].outLen
				spans = append(spans, [2]int64{off, end - off})
				if end-off > 4096 {
					spans = append(spans, [2]int64{off + 3, end - off - 17})
				}
			}
			for _, span := range spans {
				off, n := span[0], span[1]
				pure := true
				for _, z := range segs {
					if z.out < off+n && z.out+z.outLen > off && z.kind != zipSegRaw && z.kind != zipSegStored {
						pure = false
					}
				}
				var read0, bytes0 int64
				for mode := 0; mode < 2; mode++ {
					src, body, ctr, c, e := open()
					if e != nil {
						t.Fatal(e)
					}
					var got bytes.Buffer
					if mode == 0 {
						e = stockZipReadRange809(c, off, n, &got)
					} else {
						e = zipReadRange(c, off, n, &got)
					}
					src.close()
					body.close()
					if e != nil || !bytes.Equal(got.Bytes(), f.raw[off:off+n]) {
						t.Fatal("exact ZIP range", mode, off, n, e)
					}
					if mode == 0 {
						read0, bytes0 = ctr.reads, ctr.bytes
					} else if pure && (ctr.reads != read0 || ctr.bytes != bytes0) {
						t.Fatal("pure-copy canonical body read geometry differs", read0, bytes0, ctr.reads, ctr.bytes)
					}
				}
			}
			// Preserve the accepted output prefix and writer error under pure and mixed paths.
			var stopped [2]zipWriter809
			var errs [2]error
			for mode := 0; mode < 2; mode++ {
				src, body, _, c, e := open()
				if e != nil {
					t.Fatal(e)
				}
				if mode == 0 {
					errs[mode] = stockZipReadRange809(c, 0, int64(len(f.raw)), &stopped[mode])
				} else {
					errs[mode] = zipReadRange(c, 0, int64(len(f.raw)), &stopped[mode])
				}
				src.close()
				body.close()
			}
			if errs[0] == nil || errs[1] == nil || errs[0].Error() != errs[1].Error() || stopped[0].calls != stopped[1].calls || !bytes.Equal(stopped[0].Bytes(), stopped[1].Bytes()) {
				t.Fatal("writer error unchanged", errs)
			}
			if os.Getenv("ZEROS3_809_RACE_SMALL") == "" {
				for _, span := range spans {
					if span[1] < 4096 {
						continue
					}
					for rep := 0; rep < 4; rep++ {
						for j := 0; j < 2; j++ {
							mode := (rep + j) % 2
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							var rc, rb int64
							for k := 0; k < 4; k++ {
								src, body, ctr, c, e := open()
								if e != nil {
									t.Fatal(e)
								}
								if mode == 0 {
									e = stockZipReadRange809(c, span[0], span[1], io.Discard)
								} else {
									e = zipReadRange(c, span[0], span[1], io.Discard)
								}
								src.close()
								body.close()
								if e != nil {
									t.Fatal(e)
								}
								rc += ctr.reads
								rb += ctr.bytes
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							t.Logf("zipcopy809 fixture=%s off=%d n=%d rep=%d mode=%d calls=%d body_bytes=%d alloc=%d allocs=%d wall=%s", f.name, span[0], span[1], rep, mode, rc, rb, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed)
						}
					}
				}
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("native store deep", e, q.Issues)
			}
		})
	}
	if successful < 2 {
		t.Fatal("native ZIP fixture coverage", successful)
	}
}

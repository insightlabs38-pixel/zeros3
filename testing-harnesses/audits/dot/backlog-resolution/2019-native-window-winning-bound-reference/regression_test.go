package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogNativeWindowBound2019(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	read := func(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
	a := read("/tmp/zs-base211/zeros3.go")
	b := read("/tmp/zs-base215/zeros3.go")
	v := read("/tmp/zs-resume/studies/1682/fixtures/multiframe.plain")
	rep := bytes.Repeat(v, 8)
	changed := bytes.Clone(rep)
	copy(changed[7<<20:7<<20+65536], a[:65536])
	copy(changed[20<<20:24<<20], v)
	p := "/tmp/zs-resume/studies/1989/data/"
	fx := []struct {
		name         string
		base, target []byte
	}{{"actual-owner-source", a, b}, {"actual-lance-model", read(p + "t5-zstd-base-2.2-65536-rev0.lance"), read(p + "t5-zstd-edit-2.2-65536-rev0.lance")}, {"controlled-repeated-real", rep, changed}}
	for _, f := range fx {
		t.Run(f.name, func(t *testing.T) {
			for _, loc := range []int{0, 64} {
				for _, mem := range []bool{false, true} {
					var src io.ReaderAt = bytes.NewReader(f.base)
					if mem {
						src = dwDcore_mem(f.base)
					}
					wp := authWParams(1, int64(len(f.base)))
					wp.Locality = loc
					wp.Aligned = loc > 0
					wp.Coded = true
					wp.Resid = true
					wp.Demote = true
					idx, e := dwDcoreBuildWIndex(src, int64(len(f.base)), wp.Anchor, 1, nil)
					must(e)
					if idx.SHA != sha256.Sum256(f.base) {
						t.Fatal("base index proof")
					}
					var outputs [2][]byte
					for arm := 0; arm < 2; arm++ {
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						begin := time.Now()
						boundSkip2019.Store(0)
						var out bytes.Buffer
						var st dwDcoreWStats
						if arm == 0 {
							st, e = dwDcoreWEncode(&out, bytes.NewReader(f.target), int64(len(f.target)), src, int64(len(f.base)), idx, wp)
						} else {
							st, e = dwDcoreWEncodeBound2019(&out, bytes.NewReader(f.target), int64(len(f.target)), src, int64(len(f.base)), idx, wp)
						}
						must(e)
						elapsed := time.Since(begin)
						runtime.ReadMemStats(&z)
						outputs[arm] = bytes.Clone(out.Bytes())
						r, e := dwDcoreOpenWRecord(bytes.NewReader(out.Bytes()), int64(out.Len()))
						must(e)
						var decoded bytes.Buffer
						_, e = r.Decode(&decoded, src, wp)
						must(e)
						if !bytes.Equal(decoded.Bytes(), f.target) {
							t.Fatal("full target proof")
						}
						t.Logf("actual %s loc=%d memory=%t arm=%d record=%d read-beyond-index=%d skips=%d elapsed=%v alloc=%d sha=%x", f.name, loc, mem, arm, out.Len(), st.BaseReadBytes-idx.BuildReads, boundSkip2019.Load(), elapsed, z.TotalAlloc-a.TotalAlloc, sha256.Sum256(out.Bytes()))
					}
					if !bytes.Equal(outputs[0], outputs[1]) {
						t.Fatal("winning-score ordering changed original ZW3 bytes")
					}
				}
			}
		})
	}
}

var boundSkip2019 atomic.Int64

func (x *dwDcoreWIndex) matchWindowBound2019(v *dwDcore_pageView, t []byte, loc int, from int64) ([]dwDcoreOp, error) {
	if x.stepped != nil {
		if int64(len(v.mem)) != x.size {
			return nil, dwDcoreErrParams
		}
		y := *x.stepped
		y.bases = [][]byte{v.mem}
		return y.matchStep(t, loc), nil
	}
	w := x.p.Window
	var ops []dwDcoreOp
	start := 0
	emitLit := func(end int) {
		if end > start {
			ops = append(ops, dwDcoreOp{TPos: int64(start), N: int64(end - start), Base: -1, Lit: t[start:end]})
		}
	}
	have, hoff, hend := from >= 0, max(from, 0), 0 // previous COPY: base end, target end (locality, B6)
	stride := dwDcoreLocStride(loc)                // DF94, as MatchLocal
	var dc dwDcore_diags
	if len(t) >= w {
		h := dwDcore_rollInit(t[:w])
		for i := 0; i+w <= len(t); {
			n, back, off := 0, 0, int64(0)
			if loc > 0 && have {
				n, back, off = x.nearBound2019(v, t, i, start, hoff+int64(i-hend), hoff)
			}
			if x.sampled(h) && (stride == 1 || (i-start)%stride == 0) && n+loc < len(t)-start {
				hint := int64(-1)
				if have {
					hint = hoff + int64(i-hend)
				}
				if fn, fback, foff := x.bestNearBound2019(v, t, i, start, h, hint, loc, &dc); fn > n+loc && (loc == 0 || fn >= loc) {
					n, back, off = fn, fback, foff
				}
			}
			if v.err != nil {
				return nil, v.err
			}
			if n >= x.p.MinCopy && (n >= w || loc > 0) {
				s := i - back
				emitLit(s)
				if k := len(ops); k > 0 && ops[k-1].Base == 0 && ops[k-1].Off+ops[k-1].N == off && start == s {
					ops[k-1].N += int64(n)
				} else {
					ops = append(ops, dwDcoreOp{TPos: int64(s), N: int64(n), Base: 0, Off: off})
				}
				i = s + n
				start = i
				dc = dwDcore_diags{}
				have, hoff, hend = true, off+int64(n), i
				if i+w <= len(t) {
					h = dwDcore_rollInit(t[i : i+w])
				}
				continue
			}
			if i+w >= len(t) {
				break
			}
			h = dwDcore_rollNext(h, t[i], t[i+w], w)
			i++
		}
	}
	emitLit(len(t))
	return ops, nil
}

func (x *dwDcoreWIndex) nearBound2019(v *dwDcore_pageView, t []byte, i, lo int, a, r int64) (n, back int, off int64) {
	for _, o := range [2]int64{a, r} {
		if o < 0 || o >= x.size || o == off && n > 0 {
			continue
		}
		if n >= len(t)-lo {
			boundSkip2019.Add(1)
			break
		}
		f := v.forward(o, t[i:])
		if f < x.p.MinCopy {
			continue
		}
		bk := min(int64(i-lo), o)
		if int64(f)+bk <= int64(n) {
			boundSkip2019.Add(1)
			continue
		}
		b := v.backward(o, t[i-int(bk):i])
		if f+b > n {
			n, back, off = f+b, b, o-int64(b)
		}
	}
	return
}

func (x *dwDcoreWIndex) bestNearBound2019(v *dwDcore_pageView, t []byte, i, lo int, h uint64, hint int64, loc int, dc *dwDcore_diags) (n, back int, off int64) {
	m := dwDcore_mix64(h)
	slot := m >> x.tshift
	tag := (m >> 8) & 0xffffff
	score := 0
	for probe := 0; probe < x.p.MaxProbe; probe++ {
		if score >= len(t)-lo {
			boundSkip2019.Add(1)
			break
		}
		e := x.table[slot]
		if e == 0 {
			break
		}
		if e>>dwDcore_posBits == tag {
			o := int64(e&dwDcore_posMask) - 1
			penalty := 0
			if loc > 0 && (hint < 0 || o-hint > dwDcoreNearRadius || hint-o > dwDcoreNearRadius) {
				penalty = loc
			}
			if min(int64(len(t)-i), x.size-o)+min(int64(i-lo), o)-int64(penalty) <= int64(score) {
				boundSkip2019.Add(1)
				slot = (slot + 1) & x.tmask
				continue
			}
			f, b, ok := dc.get(o-int64(i), i)
			if !ok {
				f = v.forward(o, t[i:])
				if f >= x.p.Window {
					bk := min(int64(i-lo), o)
					b = v.backward(o, t[i-int(bk):i])
					dc.put(o-int64(i), i-b, i+f)
				}
			}
			if f >= x.p.Window {
				sc := f + b
				if loc > 0 && (hint < 0 || o-hint > dwDcoreNearRadius || hint-o > dwDcoreNearRadius) {
					sc -= loc
				}
				if sc > score {
					score, n, back, off = sc, f+b, b, o-int64(b)
				}
			}
		}
		slot = (slot + 1) & x.tmask
	}
	return
}

func dwDcoreWEncodeBound2019(dst io.Writer, target io.ReaderAt, tsize int64, base io.ReaderAt, bsize int64, idx *dwDcoreWIndex, wp dwDcoreWParams) (dwDcoreWStats, error) {
	var st dwDcoreWStats
	if !wp.valid() || idx == nil || idx.size != bsize || tsize < 0 {
		return st, dwDcoreErrParams
	}
	segmented := wp.Segment > 0 && wp.Segment < wp.Window
	coded := segmented && wp.Coded
	magic, trailer := dwDcore_wMagic, dwDcore_wTrailerMagic
	switch {
	case coded:
		magic, trailer = dwDcore_w3Magic, dwDcore_w3TrailerMagic
	case segmented:
		magic, trailer = dwDcore_w2Magic, dwDcore_w2TrailerMagic
	}
	if _, err := dst.Write([]byte(magic)); err != nil {
		return st, err
	}
	al, _ := dst.(dwDcore_aligner)
	if al != nil {
		al.align(-1)
	}
	offset := int64(len(dwDcore_wMagic))
	type job struct {
		n    int
		at   int64 // target offset of the frame
		buf  []byte
		ops  []dwDcoreOp // for wp.Ops
		done chan struct{}
		rec  dwDcore_frameRec
		out  []byte
		unit []int64 // sizes of the parts of out a reader fetches alone
		lit  int64
		cp   int64
		rd   int64
		err  error
	}
	nwin := (tsize + wp.Window - 1) / wp.Window
	if nwin > dwDcoreWMaxFrames {
		return st, dwDcoreErrTooLarge
	}
	// DF84: a target's frame digests are the same for every base and locality it is encoded against.
	ts := wp.Sums
	known := ts != nil && ts.done && ts.window == wp.Window && ts.tsize == tsize && int64(len(ts.frame)) == nwin
	var fsums [][32]byte
	if ts != nil && !known {
		fsums = make([][32]byte, nwin)
	}
	tmem, _ := target.(dwDcore_mem)
	if int64(len(tmem)) < tsize {
		tmem = nil
	}
	inflight := wp.Workers * 2
	jobs := make(chan *job, inflight)
	order := make(chan *job, inflight)
	pool := sync.Pool{New: func() any { return make([]byte, wp.Window) }}
	var wg sync.WaitGroup
	for w := 0; w < wp.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v := dwDcore_newPageView(base, bsize, wp.PageSize, wp.CachePages)
			for j := range jobs {
				before := v.Reads
				from := int64(-1)
				if wp.Aligned {
					from = j.at
				}
				ops, err := idx.matchWindowBound2019(v, j.buf[:j.n], wp.Locality, from)
				if err != nil {
					j.err = err
					close(j.done)
					continue
				}
				if wp.Ops != nil {
					j.ops = slices.Clone(ops)
				}
				for _, o := range ops {
					if o.Base < 0 {
						j.lit += o.N
					} else {
						j.cp += o.N
					}
				}
				j.rec = dwDcore_frameRec{tlen: int64(j.n)}
				if fi := j.at / wp.Window; known {
					j.rec.sum = ts.frame[fi]
				} else {
					j.rec.sum = sha256.Sum256(j.buf[:j.n])
					if fsums != nil {
						fsums[fi] = j.rec.sum
					}
				}
				switch {
				case coded:
					j.rec.mode = 2
					j.out, j.unit = dwDcore_segmentFrame(ops, int64(j.n), wp.Segment, func(seg []dwDcoreOp, start, end int64) (byte, []byte) {
						return dwDcore_codedSegment(seg, j.buf[:j.n], j.at+start, end-start, v, bsize, wp.Resid, wp.Demote)
					})
					if v.err != nil {
						j.err = v.err
						close(j.done)
						continue
					}
				case segmented:
					j.rec.mode = 2
					j.out, j.unit = dwDcore_segmentFrame(ops, int64(j.n), wp.Segment, dwDcore_zw2Pack)
				default:
					j.rec.mode, j.out = dwDcore_packProgram(dwDcore_buildFrameProgram(ops))
					j.unit = []int64{int64(len(j.out))}
				}
				j.rec.plen = int64(len(j.out))
				j.rd = v.Reads - before
				close(j.done)
			}
		}()
	}
	var wrErr error
	var recs []dwDcore_frameRec
	whole := sha256.New()
	var wwg sync.WaitGroup
	wwg.Add(1)
	go func() { // ordered writer
		defer wwg.Done()
		for j := range order {
			<-j.done
			if wrErr == nil && j.err != nil {
				wrErr = j.err
			}
			if wrErr == nil {
				out := j.out
				for _, u := range j.unit {
					if al != nil {
						al.align(u)
					}
					if _, err := dst.Write(out[:u]); err != nil {
						wrErr = err
						break
					}
					out = out[u:]
				}
				if wrErr == nil {
					offset += int64(len(j.out))
					recs = append(recs, j.rec)
					st.LiteralBytes += j.lit
					st.CopyBytes += j.cp
					st.BaseReadBytes += j.rd
					for _, o := range j.ops {
						wp.Ops(o, j.buf[o.TPos:o.TPos+o.N])
					}
				}
			}
			if tmem == nil {
				pool.Put(j.buf)
			}
		}
	}()
	var readErr error
	for w := int64(0); w < nwin && readErr == nil; w++ {
		j := &job{done: make(chan struct{})}
		j.n, j.at = int(min(wp.Window, tsize-w*wp.Window)), w*wp.Window
		if tmem != nil {
			j.buf = tmem[j.at : j.at+int64(j.n) : j.at+int64(j.n)]
		} else {
			j.buf = pool.Get().([]byte)
			if _, err := dwDcore_readFull(target, j.buf[:j.n], w*wp.Window); err != nil {
				readErr = err
				pool.Put(j.buf)
				break
			}
		}
		if !known {
			whole.Write(j.buf[:j.n])
		}
		order <- j
		jobs <- j
	}
	close(jobs)
	close(order)
	wg.Wait()
	wwg.Wait()
	if readErr != nil {
		return st, readErr
	}
	if wrErr != nil {
		return st, wrErr
	}
	var sum [32]byte
	if known {
		sum = ts.whole
	} else {
		copy(sum[:], whole.Sum(nil))
	}
	tail, err := dwDcore_writeTable(dst, al, trailer, idx.SHA, bsize, tsize, sum, recs, offset)
	if err != nil {
		return st, err
	}
	if fsums != nil && int64(len(recs)) == nwin {
		*ts = dwDcoreWSums{done: true, window: wp.Window, tsize: tsize, frame: fsums, whole: sum}
	}
	st.Frames = len(recs)
	st.TargetBytes = tsize
	st.RecordBytes = offset + tail
	st.IndexAnchors = idx.Anchors
	st.BaseReadBytes += idx.BuildReads
	return st, nil
}

// writeTable writes a windowed record's frame table (base identity, target identity, frames) and trailer;
// the frame payloads end at offset. It returns the bytes written.

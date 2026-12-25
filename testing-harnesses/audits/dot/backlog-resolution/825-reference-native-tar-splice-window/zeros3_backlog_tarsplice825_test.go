package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type window825 struct {
	r        io.ReaderAt
	size, lo int64
	window   int
	buf      []byte
}

func (c *window825) ReadAt(p []byte, off int64) (int, error) {
	if len(p) == 0 {
		return c.r.ReadAt(p, off)
	}
	if off < 0 || off >= c.size || len(p) > 512 || int64(len(p)) > c.size-off {
		return c.r.ReadAt(p, off)
	}
	if off >= c.lo && off+int64(len(p)) <= c.lo+int64(len(c.buf)) {
		return copy(p, c.buf[off-c.lo:]), nil
	}
	lo := off / int64(c.window) * int64(c.window)
	n := int(min(int64(c.window), c.size-lo))
	if off+int64(len(p)) > lo+int64(n) {
		return c.r.ReadAt(p, off)
	}
	if cap(c.buf) < n {
		c.buf = make([]byte, n)
	} else {
		c.buf = c.buf[:n]
	}
	if got, e := c.r.ReadAt(c.buf, lo); got != n || e != nil {
		c.buf = c.buf[:0]
		return c.r.ReadAt(p, off)
	}
	c.lo = lo
	return copy(p, c.buf[off-lo:]), nil
}
func cpu825() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func (s *Store) spliceConstructWindow825(man manifestV1, src io.ReaderAt, reserve uint64, mem map[[32]byte][]byte, opt splOpts, st *SpliceStats) (*repRoot, *repCanon, error) {
	size := man.TotalLength
	objSHA, err := decodeHexSHA256(man.ObjectSHA256)
	if err != nil {
		return nil, nil, err
	}
	if size < splMinUnit || size > repMaxInspect {
		return nil, nil, errRepUnsupported
	}
	if st == nil {
		st = &SpliceStats{}
	}
	ra := src
	if ra == nil {
		mra := s.newManifestReaderAt(man)
		defer mra.close()
		ra = mra
	}
	kind := spliceKind(ra, size)
	if kind == 0 {
		return nil, nil, errRepUnsupported
	}
	s.repEnsure()
	b := s.newRepBuilder(size, s.repDescLookup, nil)
	b.sink.Abort()
	b.src.mem = mem
	b.sink = b.newSink()
	b.reserve = reserve
	defer b.close()
	sb := &splBuilder{s: s, b: b, mem: mem, hard: opt.hard, opt: opt, st: st}
	defer sb.close()
	st.Objects++
	switch kind {
	case 't':
		err = sb.tarUnits(&window825{r: ra, size: size, lo: -1, window: 64 << 10}, size)
	case 'p':
		err = sb.parquetUnits(ra, size)
	case 's':
		err = sb.sstUnits(ra, size)
	}
	if err != nil {
		return nil, nil, err
	}
	if len(sb.units) == 0 {
		return nil, nil, fmt.Errorf("%w: no decodable unit", errRepUnsupported)
	}
	slices.SortFunc(sb.units, func(a, b splUnit) int { return cmp.Compare(a.off, b.off) })
	f, err := b.codecTemp()
	if err != nil {
		return nil, nil, err
	}
	keep := false
	defer func() {
		if !keep {
			repRemoveTemp(f)
		}
	}()
	h := sha256.New()
	dw := io.MultiWriter(repCodecTempWriter{s, f, reserve}, h)
	var dn int64
	table := append([]byte(nil), splMagic...)
	var segs []splSeg
	var members []repMember
	copyRaw := func(a, n int64) error {
		if n == 0 {
			return nil
		}
		if _, err := io.Copy(dw, io.NewSectionReader(ra, a, n)); err != nil {
			return err
		}
		dn += n
		segs = append(segs, splSeg{kind: splCopy, outLen: n})
		return nil
	}
	pos := int64(0)
	for _, u := range sb.units {
		if u.off < pos || u.off+u.n > size {
			return nil, nil, fmt.Errorf("%w: overlapping units", errSplice)
		}
		if err := copyRaw(pos, u.off-pos); err != nil {
			return nil, nil, err
		}
		switch u.kind {
		case splRep:
			if _, err := io.Copy(dw, io.NewSectionReader(u.plainF, 0, u.plainLen)); err != nil {
				return nil, nil, err
			}
			segs = append(segs, splSeg{kind: splRep, plainLen: u.plainLen})
			members = append(members, repMember{Role: repDerived, SHA: u.csha, Size: u.n, Child: u.child})
		case splPage:
			if _, err := dw.Write(u.plain); err != nil {
				return nil, nil, err
			}
			segs = append(segs, splSeg{kind: splPage, outLen: u.n, plainLen: u.plainLen, rec: u.rec})
		}
		dn += u.plainLen
		pos = u.off + u.n
		if dn > size*splMaxExpand+1<<20 || dn > repMaxInspect {
			return nil, nil, fmt.Errorf("%w: deep stream expands beyond %d times the object", errRepLimit, splMaxExpand)
		}
	}
	if err := copyRaw(pos, size-pos); err != nil {
		return nil, nil, err
	}
	table = binary.AppendUvarint(table, uint64(len(segs)))
	for _, sg := range segs {
		table = splAppendSeg(table, sg)
	}
	if len(table) > splMaxTable {
		return nil, nil, fmt.Errorf("%w: splice table of %d bytes", errRepLimit, len(table))
	}
	tm, err := b.codecTable(table)
	if err != nil {
		return nil, nil, err
	}
	var dsha [32]byte
	h.Sum(dsha[:0])
	rep := &repObject{Kind: repKindSplice, Size: size, Recipe: binary.AppendUvarint(binary.AppendUvarint(nil, uint64(len(members))), uint64(len(tm)))}
	rep.Members = append(append(members, tm...), repMember{Role: repBody, SHA: dsha, Size: dn})
	id, err := b.finishRep(rep)
	if err != nil {
		return nil, nil, err
	}
	b.env.Body = func(sha [32]byte, n int64) (io.ReaderAt, error) {
		if sha != dsha || n != dn {
			return nil, fmt.Errorf("%w: body %x is not this build's deep stream", errRepMissing, sha[:6])
		}
		return f, nil
	}
	if err := b.proof(id, size, objSHA); err != nil {
		return nil, nil, fmt.Errorf("splice proof: %w", err)
	}
	reach, err := b.env.reachable(id)
	if err != nil {
		return nil, nil, err
	}
	if len(reach.Bodies) != 1 || reach.Bodies[dsha] != dn {
		return nil, nil, fmt.Errorf("%w: splice body references", errSplice)
	}
	root := &repRoot{ManifestUUID: man.ManifestUUID, ObjSHA: objSHA, ObjSize: size, Rep: id, Descs: map[[32]byte]*repDesc{}}
	for _, oid := range reach.Order {
		if d := b.src.desc(oid); d != nil {
			root.Descs[oid] = d
		}
	}
	st.Built++
	st.PlainBytes += dn
	st.TableBytes += int64(len(table))
	keep = true
	return root, &repCanon{SHA: dsha, Size: dn, File: f}, nil
}

func Tar825(t *testing.T, data []byte, entries int) []byte {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for i := 0; i < entries; i++ {
		n := 128
		off := (i * 19391) % (len(data) - n)
		body := data[off : off+n]
		if i%256 == 0 || i == entries-1 {
			var compressed bytes.Buffer
			z := gzip.NewWriter(&compressed)
			at := (i * 2017) % (len(data) - (128 << 10))
			if _, e := z.Write(data[at : at+(128<<10)]); e != nil {
				t.Fatal(e)
			}
			if e := z.Close(); e != nil {
				t.Fatal(e)
			}
			body = compressed.Bytes()
			if len(body) < splMinUnit {
				t.Fatal("nested fixture below threshold")
			}
		}
		if e := tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("source/%06d", i), Mode: 0600, Size: int64(len(body)), Typeflag: tar.TypeReg}); e != nil {
			t.Fatal(e)
		}
		if _, e := tw.Write(body); e != nil {
			t.Fatal(e)
		}
	}
	if e := tw.Close(); e != nil {
		t.Fatal(e)
	}
	return buf.Bytes()
}
func TestBacklogTarSplice825(t *testing.T) {
	data, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_825_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(data) < 1<<20 {
		t.Fatal(e)
	}
	for _, n := range []int{128, 512, 2048} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			raw := Tar825(t, data, n)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.setRepMode(repModeOff)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", "series.tar", ing, "application/x-tar", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			s.sealSegments()
			_, man, e := s.HeadObject("b", "series.tar")
			if e != nil {
				t.Fatal(e)
			}
			for rep := 0; rep < 3; rep++ {
				var roots [2][32]byte
				var cans [2][32]byte
				var mems [2]map[[32]byte][]byte
				var counts [2]SpliceStats
				var sizes [2]int64
				for j := 0; j < 2; j++ {
					m := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					tr := &packTrace{}
					s.packTrace = tr
					ra := s.newManifestReaderAt(man)
					mem := map[[32]byte][]byte{}
					var root *repRoot
					var canon *repCanon
					st := &counts[m]
					at := time.Now()
					cpu := cpu825()
					if m == 0 {
						root, canon, e = s.spliceConstruct(man, ra, 0, mem, splOpts{}, st)
					} else {
						root, canon, e = s.spliceConstructWindow825(man, ra, 0, mem, splOpts{}, st)
					}
					used, elapsed := cpu825()-cpu, time.Since(at)
					ra.close()
					s.packTrace = nil
					runtime.ReadMemStats(&b)
					if e != nil || root == nil || canon == nil || st.Built != 1 || st.Children < 1 {
						t.Fatal("native splice construction", m, e, st)
					}
					roots[m] = root.Rep
					cans[m] = canon.SHA
					sizes[m] = canon.Size
					mems[m] = mem
					src := s.newRepSource(root.Descs, nil)
					src.mem = mem
					env := &repEnv{Src: src, Limits: repProdLimits, Body: func(sha [32]byte, n int64) (io.ReaderAt, error) {
						if sha != canon.SHA || n != canon.Size {
							return nil, errRepMissing
						}
						return canon.File, nil
					}}
					var out bytes.Buffer
					lenOut, sum, e := env.reconstruct(root.Rep, &out)
					src.close()
					canon.close()
					if e != nil || lenOut != int64(len(raw)) || sum != sha256.Sum256(raw) || !bytes.Equal(out.Bytes(), raw) {
						t.Fatal("exact native complete splice replay", m, e)
					}
					t.Logf("splice825 entries=%d rep=%d mode=%d archive=%d children=%d plain=%d table=%d pack_calls=%d pack_chunks=%d pack_stored=%d alloc=%d cpu=%s wall=%s", n, rep, m, len(raw), st.Children, st.PlainBytes, st.TableBytes, tr.ReadAts.Load(), tr.Chunks.Load(), tr.StoredBytes.Load(), b.TotalAlloc-a.TotalAlloc, used, elapsed)
				}
				if roots[0] != roots[1] || cans[0] != cans[1] || sizes[0] != sizes[1] || !reflect.DeepEqual(mems[0], mems[1]) || !reflect.DeepEqual(counts[0], counts[1]) {
					t.Fatal("exact native root/canonical/table/stats across window", n, rep, counts)
				}
			}
			if q, e := s.Verify(true); e != nil || !q.OK() {
				t.Fatal(e, q.Issues)
			}
		})
	}
}

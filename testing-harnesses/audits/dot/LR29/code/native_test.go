package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type lr29CAS map[[32]byte][]byte

func (m lr29CAS) Size(id [32]byte) (int64, error) {
	b, ok := m[id]
	if !ok {
		return 0, fmt.Errorf("missing %x", id[:6])
	}
	return int64(len(b)), nil
}
func (m lr29CAS) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	return bytes.NewReader(m[id]).ReadAt(p, off)
}
func (m lr29CAS) put(b []byte) [32]byte { sum := sha256.Sum256(b); m[sum] = bytes.Clone(b); return sum }

type lr29Fixture struct {
	raw, plain                         []byte
	sk                                 *zsSeek
	call                               *repCall
	indexBytes, unitBytes, storedBytes int
}

func lr29Load(t testing.TB, name string) []byte {
	t.Helper()
	path := os.Getenv("LR29_FIXTURES")
	if path == "" {
		t.Fatal("set LR29_FIXTURES")
	}
	b, e := os.ReadFile(filepath.Join(path, name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func lr29Prepare(t testing.TB, name, mode string) lr29Fixture {
	t.Helper()
	f := lr29Fixture{raw: lr29Load(t, name+".tar.zst"), plain: lr29Load(t, name+".tar")}
	var plain, units, ex bytes.Buffer
	r, e := repZSParse(bytes.NewReader(f.raw), &plain, &units, repZSOptions{NoSeqModel: mode == "explicit"})
	if e != nil || !bytes.Equal(plain.Bytes(), f.plain) {
		t.Fatalf("source parse: %v", e)
	}
	if mode == "mixed" {
		x, e := repZSParse(bytes.NewReader(f.raw), io.Discard, &ex, repZSOptions{NoSeqModel: true})
		if e != nil || len(x.UnitSizes) != len(r.UnitSizes) {
			t.Fatalf("dual parse: %v", e)
		}
		a, b, i := 0, 0, 0
		var mix bytes.Buffer
		for fi := range r.Skeleton.Frames {
			blocks := r.Skeleton.Frames[fi].Blocks
			for bi := range blocks {
				k := &blocks[bi]
				if !k.HasUnit() {
					continue
				}
				na, nb := int(r.UnitSizes[i]), int(x.UnitSizes[i])
				if bi < len(blocks)/2 && k.Model {
					k.Model = false
					mix.Write(ex.Bytes()[b : b+nb])
					r.UnitSizes[i] = uint32(nb)
				} else {
					mix.Write(units.Bytes()[a : a+na])
				}
				a, b, i = a+na, b+nb, i+1
			}
		}
		units = mix
		r.Raw = r.Skeleton.Marshal()
	}
	var check bytes.Buffer
	_, e = repZSReplay(&check, r.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(f.plain), repZSDefaultLimits())
	if e != nil || !bytes.Equal(check.Bytes(), f.raw) {
		t.Fatalf("whole receipt: %v", e)
	}
	sizes, e := zsBlockSizes(bytes.NewReader(f.raw), int64(len(f.raw)), r.Skeleton)
	if e != nil {
		t.Fatal(e)
	}
	reach, e := zsBlockReach(r.Skeleton, bytes.NewReader(units.Bytes()), bytes.NewReader(f.plain))
	if e != nil {
		t.Fatal(e)
	}
	cas := lr29CAS{}
	tbl := binary.AppendUvarint(nil, uint64(len(r.Raw)))
	tbl = append(tbl, r.Raw...)
	tbl = binary.AppendUvarint(tbl, uint64(len(r.UnitSizes)))
	for _, n := range r.UnitSizes {
		u := units.Next(int(n))
		tbl = binary.AppendUvarint(tbl, uint64(n))
		if int(n) < zsUnitInline {
			tbl = append(tbl, u...)
		} else {
			h := cas.put(u)
			tbl = append(tbl, h[:]...)
		}
		f.unitBytes += int(n)
	}
	tID, pID := cas.put(tbl), sha256.Sum256(f.plain)
	rep := &repObject{Kind: repKindZstd, Size: int64(len(f.raw)), Members: []repMember{{Role: repStored, SHA: tID, Size: int64(len(tbl))}, {Role: repBody, SHA: pID, Size: int64(len(f.plain))}}}
	rep.Recipe = repReachAppend(repSeekAppend([]byte{1}, sizes), reach)
	rawRep, e := rep.marshal()
	if e != nil {
		t.Fatal(e)
	}
	id := cas.put(rawRep)
	f.indexBytes = len(tbl) + len(rawRep)
	for _, v := range cas {
		f.storedBytes += len(v)
	}
	env := &repEnv{Src: cas, Limits: repProdLimits, Body: func(q [32]byte, n int64) (io.ReaderAt, error) {
		if q != pID || n != int64(len(f.plain)) {
			return nil, fmt.Errorf("body identity")
		}
		return bytes.NewReader(f.plain), nil
	}}
	f.call, e = env.open(id)
	if e != nil {
		t.Fatal(e)
	}
	sk, e := repSeekerOf(f.call)
	if e != nil || sk == nil {
		t.Fatalf("native seek: %v", e)
	}
	f.sk = sk.(*zsSeek)
	return f
}

func (f lr29Fixture) run(w io.Writer, off, n int64) (repCodecTrace, error) {
	c := *f.call
	c.trace = &repCodecTrace{}
	e := f.sk.readRange(&c, off, n, w)
	return *c.trace, e
}

func TestLR29Native(t *testing.T) {
	families := []string{"lua", "nginx", "zstd-src-fragment"}
	if h := os.Getenv("LR29_HOLDOUT"); h != "" {
		families = []string{h}
	}
	for _, family := range families {
		for _, mode := range []string{"model", "explicit", "mixed"} {
			f := lr29Prepare(t, family, mode)
			for i := 1; i < len(f.sk.segs)-1; i += max(1, len(f.sk.segs)/16) {
				sg := f.sk.segs[i]
				for _, width := range []int64{1, 4096, 65536} {
					n := min(width, int64(len(f.raw))-sg.off)
					var out bytes.Buffer
					tr, e := f.run(&out, sg.off, n)
					if e != nil || !bytes.Equal(out.Bytes(), f.raw[sg.off:sg.off+n]) {
						t.Fatalf("%s %s off=%d len=%d: %v", family, mode, sg.off, n, e)
					}
					t.Logf("LR29SEEK %s %s off=%d n=%d trace=%+v", family, mode, sg.off, n, tr)
				}
			}
			t.Logf("LR29PRICE %s %s wire=%d plaintext=%d units=%d index=%d stored=%d segments=%d", family, mode, len(f.raw), len(f.plain), f.unitBytes, f.indexBytes, f.storedBytes, len(f.sk.segs))
		}
	}
}

func BenchmarkLR29Native(b *testing.B) {
	for _, name := range []string{"lua", "nginx", "zstd-src-fragment"} {
		if want := os.Getenv("LR29_FAMILY"); want != "" && name != want {
			continue
		}
		for _, mode := range []string{"model", "explicit", "mixed"} {
			f := lr29Prepare(b, name, mode)
			for _, p := range []int{25, 75} {
				sg := f.sk.segs[len(f.sk.segs)*p/100]
				for _, n := range []int64{4096, 65536} {
					n = min(n, int64(len(f.raw))-sg.off)
					b.Run(fmt.Sprintf("%s/%s/%d/%d", name, mode, p, n), func(b *testing.B) {
						var tr repCodecTrace
						b.ReportAllocs()
						for b.Loop() {
							var e error
							tr, e = f.run(io.Discard, sg.off, n)
							if e != nil {
								b.Fatal(e)
							}
						}
						b.ReportMetric(float64(tr.PlainBytes), "plain-B/op")
						b.ReportMetric(float64(tr.UnitBytes), "unit-B/op")
						b.ReportMetric(float64(tr.OutBytes), "rebuilt-B/op")
					})
				}
			}
		}
	}
}

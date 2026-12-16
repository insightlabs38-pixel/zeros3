package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"reflect"
	"sort"
	"testing"
	"time"
)

func ma4290Seek(d *repDesc, off int64) int {
	o := d.offsets()
	return sort.Search(len(d.Refs), func(i int) bool { return o.at(i+1) > off })
}
func TestMA4290OffsetViews(t *testing.T) {
	cases := 0
	for _, c := range []struct {
		n     int
		large bool
	}{{8, false}, {31, false}, {32, false}, {768, false}, {8192, false}, {8192, true}, {16384, true}, {65536, true}} {
		d := &repDesc{Refs: make([]repChunkRef, c.n)}
		for i := range d.Refs {
			n := uint32(16384 + (i*104729)%65536)
			if c.large {
				n = 256 << 10
			}
			d.Refs[i].Len = n
			d.Size += int64(n)
		}
		mustOK(t, d.validate())
		want := d.computeOffsets()
		packed := c.n >= 32 && d.Size <= int64(^uint32(0))
		if d.offsets().packed != packed {
			t.Fatal("packing boundary", c, d.Size)
		}
		if packed && len(d.offs) != (len(want)+1)/2 {
			t.Fatal("does not use half-width sparse array")
		}
		for i, v := range want {
			if d.offsets().at(i) != v {
				t.Fatal("index altered", c, i)
			}
			for _, o := range []int64{v - 1, v, min(v+1, d.Size)} {
				if o < 0 {
					continue
				}
				if got, stock := ma4290Seek(d, o), sort.Search(len(d.Refs), func(k int) bool { return want[k+1] > o }); got != stock {
					t.Fatal("exact seek changed", c, o, got, stock)
				}
				cases++
			}
		}
		old := *d
		old.offs = want
		wire := d.appendTo(nil)
		q, n, e := parseRepDesc(wire)
		mustOK(t, e)
		if n != len(wire) || !bytes.Equal(wire, old.appendTo(nil)) || !reflect.DeepEqual(q.Refs, d.Refs) || q.offsets().packed != packed {
			t.Fatal("wire or authenticated lengths changed", c)
		}
		if c.n != 8192 || c.large {
			continue
		}
		prng := rand.New(rand.NewPCG(198, 941))
		offsets := make([]int64, 65536)
		for i := range offsets {
			offsets[i] = prng.Int64N(d.Size)
		}
		rounds := 8
		if testRace {
			rounds = 1
		}
		for i := range rounds {
			for a := range 2 {
				v := (i + a) & 1
				views := []*repDesc{&old, d}
				now := time.Now()
				total := 0
				for _, q := range offsets {
					total += ma4290Seek(views[v], q)
				}
				ns := time.Since(now).Nanoseconds()
				t.Logf("MA4290 lookup arm=%d round=%d bytes=%d queries=%d itersum=%d ns=%d", v, i, len(views[v].offs)*8, len(offsets), total, ns)
			}
		}
	}
	t.Logf("MA4290 offset exact checks=%d", cases)
}

func TestMA4290PhysicalCAS(t *testing.T) {
	s := repOpenStore(t, repModeOff)
	var digests [4][32]byte
	var chunks [4][]byte
	for i := range chunks {
		b := make([]byte, (i+1)*(16<<10))
		for j := 0; j < len(b); j += 32 {
			p := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64((i<<16)+j)))
			copy(b[j:], p[:])
		}
		chunks[i] = b
		id, e := s.casWrite(b)
		mustOK(t, e)
		digests[i] = id
	}
	d := &repDesc{Refs: make([]repChunkRef, 8192)}
	hash := sha256.New()
	for i := range d.Refs {
		k := (i*7 + i/17) & 3
		b := chunks[k]
		d.Refs[i] = repChunkRef{SHA: digests[k], Len: uint32(len(b))}
		d.Size += int64(len(b))
		hash.Write(b)
	}
	mustOK(t, d.validate())
	id := ([32]byte)(hash.Sum(nil))
	dense := *d
	dense.offs = d.computeOffsets()
	if !d.offsets().packed || dense.offsets().packed {
		t.Fatal("same object lacks opposite index layouts")
	}
	byID := map[[32]byte][]byte{}
	for i, sha := range digests {
		byID[sha] = chunks[i]
	}
	for _, loc := range []string{"loose", "sealed"} {
		if loc == "sealed" {
			b, e := s.newPackBuilder(tierHot, nil, 4)
			mustOK(t, e)
			defer b.Abort()
			for i, sha := range digests {
				b.Add(sha, chunks[i])
			}
			staged, entries, e := b.Finish()
			mustOK(t, e)
			_, e = s.publishPack(tierHot, staged, entries)
			mustOK(t, e)
		}
		src0 := s.newRepSource(map[[32]byte]*repDesc{id: &dense}, nil)
		src1 := s.newRepSource(map[[32]byte]*repDesc{id: d}, nil)
		for i := range 256 {
			k := (i*463 + 11) % len(d.Refs)
			at := max(0, dense.offs[k]+int64(i%3-1))
			want := make([]byte, 4096)
			progress := 0
			for refIndex := ma4290Seek(&dense, at); progress < len(want); refIndex++ {
				b := byID[d.Refs[refIndex].SHA]
				lo := max(0, at+int64(progress)-dense.offs[refIndex])
				progress += copy(want[progress:], b[lo:])
			}
			for _, src := range []*storeRepSource{src0, src1} {
				got := make([]byte, len(want))
				n, e := src.ReadAt(id, got, at)
				mustOK(t, e)
				if n != len(want) || !bytes.Equal(got, want) {
					t.Fatal("authenticated CAS seek changed", loc, i, n)
				}
			}
		}
		if !reflect.DeepEqual(src0.stats, src1.stats) {
			t.Fatal("verified source calls changed", loc, src0.stats, src1.stats)
		}
		t.Logf("MA4290 physical placement=%s checks=%d descriptor_bytes=%d refs=%d source=%+v", loc, 256, d.Size, len(d.Refs), src0.stats)
		src0.close()
		src1.close()
	}
}

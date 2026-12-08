package main

import (
	"slices"
	"testing"
)

type ma625Fixture struct{ a, b, budget, seed int }

func ma625Corpus(f ma625Fixture) ([][]byte, []byte) {
	a, b := b4Body(f.seed, f.a), b4Body(f.seed+1, f.b)
	for i := range a {
		a[i] &= 63
	}
	for i := range b {
		b[i] = (b[i] & 63) + 128
	}
	var rows [][]byte
	for i := range 32 {
		x := b
		if i%4 == 0 {
			x = a
		}
		// Keep the native selector's probe ordering, but distinguish each CAS row.
		r := append(slices.Clone(x), byte(i), byte(f.seed))
		rows = append(rows, r)
	}
	return rows, b
}

type ma625Scores struct {
	top, kept, margin, maxCredit int64
	probes                       int
}

func ma625StageZero(batch []compactCandidate, read func([32]byte) ([]byte, error), f ma625Fixture, keep *packDict) (ma625Scores, bool) {
	bs := 1 << nativeBlockLog
	var total, blocks int64
	for _, x := range batch {
		total += x.size
		blocks += max(1, (x.size+int64(bs)-1)/int64(bs))
	}
	bound := min(nativeDictProbeMax, max(nativeDictProbeMin, int(total/8)))
	var pro [][]byte
	seen := 0
	k := min(len(batch), nativeDictProbeRecords)
	for j := range k {
		p, e := read(batch[(2*j+1)*len(batch)/(2*k)].sum)
		if e != nil || len(p) == 0 {
			continue
		}
		p = p[:min(len(p), bs, bound-seen)]
		if len(p) == 0 {
			break
		}
		if lzrcWorthTrying(p) {
			pro = append(pro, p)
		}
		seen += len(p)
	}
	if len(pro) < nativeDictStageMin {
		return ma625Scores{}, false
	}
	trial := func(d *packDict) int64 {
		e := newLZRCEncoder()
		if d != nil {
			e.setDict(d.data, d.model)
		}
		var cost int64
		for i := 0; i < len(pro); i += 4 {
			p := pro[i]
			b, ok := e.encodeBlock(nil, p, len(p)-1)
			if ok {
				cost += int64(len(b))
			} else {
				cost += int64(len(p))
			}
		}
		return cost
	}
	m0 := int64((len(pro) + 3) / 4)
	b := trial(nil)
	net := func(d *packDict) int64 { return (b-trial(d))*blocks/m0 - 2*int64(len(d.stream)) }
	// Candidates here are an independently evaluated subset of the native
	// list: any known rival can establish a conservative lower bound on top.
	var fresh []*packDict
	if d := newNativeDict(legacyNativeDict(batch, read), batch); d != nil {
		fresh = append(fresh, d)
	}
	size := min(f.budget, int(max(packDictMaxBytes, total/16)))
	sample := 4 << 20
	if size > packDictMaxBytes {
		sample = min(32<<20, max(4<<20, 64*size))
	}
	cover := coverPackDict(nativeDictSample(batch, read, sample), size)
	if d := newNativeDict(cover, batch); d != nil {
		fresh = append(fresh, d)
	}
	if len(fresh) == 0 {
		return ma625Scores{}, false
	}
	var top int64
	for _, d := range fresh {
		top = max(top, net(d))
	}
	return ma625Scores{top, net(keep), b * blocks / m0 / nativeDictStageSlack, total / 200, len(pro)}, true
}

func TestMA625KeptDictionaryStageWitness(t *testing.T) {
	defer func(v bool) { nativeDictStaged = v }(nativeDictStaged)
	for _, f := range []ma625Fixture{{24576, 6144, 8192, 62300}, {20480, 8192, 12288, 62301}, {18432, 10240, 8192, 62302}, {28672, 6144, 16384, 62303}, {16384, 11264, 8192, 62304}, {12288, 11264, 6144, 62305}, {18000, 8192, 16384, 62550}, {16000, 16000, 8192, 62551}} {
		rows, data := ma625Corpus(f)
		batch, read := df33Batch(rows)
		keep := newNativeDict(append(slices.Clone(data), data...), batch)
		if keep == nil {
			t.Logf("MA625 fixture=%d stopped before scoring: native kept dictionary failed encoding", f.seed)
			continue
		}
		v, ok := ma625StageZero(batch, read, f, keep)
		if !ok {
			t.Logf("MA625 fixture=%d stopped before scoring: no eligible rival or stage-0 set", f.seed)
			continue
		}
		bonus := min(v.maxCredit, v.top-v.kept-v.margin-1)
		if bonus < 0 {
			t.Logf("MA625 fixture=%d cannot put keep below stage margin", f.seed)
			continue
		}
		// This exact solver credit is below the logical /200 bound, and stage
		// arithmetic from real codes guarantees a non-keep winner beats it early.
		if v.kept+bonus >= v.top-v.margin {
			t.Fatal("wrong stage witness")
		}
		nativeDictStaged = false
		full := selectNativeDictKeep(batch, read, f.budget, keep, bonus)
		t.Logf("MA625 fixture=%d probes=%d stage-rival=%d stage-keep=%d margin=%d credit=%d full-keep=%t", f.seed, v.probes, v.top, v.kept, v.margin, bonus, full == keep)
		if full != keep {
			continue
		}
		nativeDictStaged = true
		staged := selectNativeDictKeep(batch, read, f.budget, keep, bonus)
		if staged != keep || keep.trial != nil {
			t.Fatal("staging lost the existing native winner or attached retained trial bytes")
		}
		return
	}
	t.Fatal("bounded native shape search did not produce a discriminating kept-dictionary witness")
}

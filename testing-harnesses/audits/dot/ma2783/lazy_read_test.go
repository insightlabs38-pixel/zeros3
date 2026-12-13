package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io/fs"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestMA2783TierOrder(t *testing.T) {
	if !ma2783Lazy {
		t.Skip("lazy ordering diagnostic only")
	}
	const keys, levels = 32, 7
	st := &packState{packs: make([]packInfo, levels*3)}
	key := func(i int) [32]byte { return sha256.Sum256(df63Body(i, 64)) }
	for q := 0; q < levels; q++ {
		var records []locRec
		for i := 0; i < keys; i++ {
			for j := 0; j < 3; j++ {
				if (i*q+j+q)%5 == 2 {
					continue
				}
				tier := tier(j)
				e := packEntry{sha: key(i), off: uint64(packHeaderSize + packRecordHeaderSizeV2 + i*512), logical: 64, stored: 64, codec: packCodecRaw, v2: true}
				records = append(records, mkLocRec(&e, uint32(3*q+j), tier))
			}
		}
		ix := buildLocIndexF(records, func(_, _ *locRec) {}, true)
		st.levels = append(st.levels, ix)
	}
	for i := 0; i < keys+2; i++ {
		k := key(i)
		for _, cur := range []*packState{st, st.withoutPacks([]int32{0, 2, 3, 6, 10, 17})} {
			want := cur.appendLocs(nil, k)
			var got []packLoc
			var tmp [4]packLoc
			for x := range cur.ma2783ReadLocs(tmp[:0], k) {
				got = append(got, x)
			}
			if !slices.Equal(want, got) {
				t.Fatal("exact tier order differs", i, want, got)
			}
		}
	}
	t.Log("MA2783 exact native tier/retirement rosters, including absent keys")
}

func TestMA2783ReadPackBytes(t *testing.T) {
	src := os.Getenv("MA2783_FIXTURE")
	if src == "" {
		t.Skip("paired immutable native study only")
	}
	n, e := strconv.Atoi(os.Getenv("MA2783_RECORDS"))
	mustOK(t, e)
	w, e := OpenStoreShared(src)
	mustOK(t, e)
	defer w.Close()
	m := w.LocatorStats()
	if m.Runs < 3 {
		t.Fatal("not a multi-run fixture", m.Runs)
	}
	var genuine []byte
	if d := os.Getenv("MA2777_SAMPLE_ARCHIVES"); d != "" {
		genuine = ma2777SourceCorpus(t, d)
		if len(genuine) != n*64 {
			t.Fatal("wrong real holdout count", n)
		}
	}
	rounds := 24576
	if ma2783Count {
		rounds = 2048
	}
	for _, hit := range []int{0, 30, 100} {
		rng := rand.New(rand.NewSource(int64(823900 + hit)))
		type req struct {
			sum  [32]byte
			want []byte
		}
		probes := make([]req, rounds)
		for i := range probes {
			if rng.Intn(100) < hit {
				at := rng.Intn(n)
				if genuine != nil {
					probes[i].want = genuine[at*64 : at*64+64]
				} else {
					probes[i].want = df63Body(at, 64)
				}
				probes[i].sum = sha256.Sum256(probes[i].want)
			} else {
				rng.Read(probes[i].sum[:])
			}
		}
		p := &packHandles{scratch: true}
		defer p.close()
		runtime.GC()
		l0 := ma2783Levels.Load()
		rr0 := w.LocatorStats().RowsRead
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		ct, wt := df61CPU(), time.Now()
		var digest uint64
		for i, x := range probes {
			got, e := w.casReadH(x.sum, nil, p)
			if x.want == nil {
				if !errors.Is(e, fs.ErrNotExist) {
					t.Fatal("absent digest returned unexpectedly", i, e)
				}
			} else {
				if e != nil || !bytes.Equal(got, x.want) {
					t.Fatal("physical payload differs", i, e)
				}
				digest += uint64(got[0]) + uint64(got[len(got)-1])<<8
			}
		}
		elapsed, cpu := time.Since(wt), df61CPU()-ct
		runtime.ReadMemStats(&b)
		levels := ma2783Levels.Load() - l0
		reads := w.LocatorStats().RowsRead - rr0
		p.close()
		t.Logf("MA2783 shape=%s arm=%s pair=%s count=%t hit=%d requests=%d checksum=%d levels=%d rows=%d ns=%d cpu=%d alloc=%d",
			os.Getenv("MA2783_SHAPE"), os.Getenv("MA2783_MODE"), os.Getenv("MA2783_PAIR"), ma2783Count, hit, len(probes), digest, levels, reads, elapsed.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
	}
}

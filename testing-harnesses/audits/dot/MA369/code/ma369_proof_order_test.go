package main

import (
	"bytes"
	"cmp"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ma369Record struct {
	sum [32]byte
	loc packLoc
}

func ma369CPU(t *testing.T) int64 {
	var u syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &u); err != nil {
		t.Fatal(err)
	}
	return (u.Utime.Nano() + u.Stime.Nano()) / 1000
}
func TestMA369NativeRawProofOrder(t *testing.T) {
	files := strings.Split(os.Getenv("MA369_PACKS"), "|")
	if len(files) < 3 {
		t.Skip("set a list of distinct native fixture packs")
	}
	st := &packState{}
	allCodecs := os.Getenv("MA369_ALL_CODECS") == "1"
	var archive []ma369Record
	unique := map[[32]byte]bool{}
	for _, path := range files {
		info, rows, err := loadPackFile(path)
		if err != nil {
			t.Fatal(err)
		}
		p := int32(len(st.packs))
		info.path = path
		st.packs = append(st.packs, info)
		used := 0
		for _, r := range rows {
			if (!allCodecs && r.codec != packCodecRaw) || unique[r.sha] {
				continue
			}
			unique[r.sha] = true
			used++
			archive = append(archive, ma369Record{r.sha, packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec, pack: p}})
		}
		t.Logf("fixture %d unique %d", p, used)
	}
	if len(archive) < 8192 {
		t.Fatal("not enough raw fixture records", len(archive))
	}
	slices.SortFunc(archive, func(a, b ma369Record) int { return bytes.Compare(a.sum[:], b.sum[:]) })
	run := func(q []ma369Record, capSlots int) (int, error) {
		handles := make([]packHandles, capSlots)
		defer func() {
			for i := range handles {
				handles[i].close()
			}
		}()
		ids := make([]int32, capSlots)
		for i := range ids {
			ids[i] = -1
		}
		next := 0
		var proof packProofScratch
		missed := 0
		for _, x := range q {
			i := slices.Index(ids, x.loc.pack)
			if i < 0 {
				i = next
				ids[i] = x.loc.pack
				next = (next + 1) % len(ids)
				missed++
			}
			if _, err := st.readPackedRecord(x.sum, x.loc, &handles[i], nil, false, &proof); err != nil {
				return 0, err
			}
		}
		return missed, nil
	}
	for _, c := range []int{1, 8} {
		for ri, span := range []int{1, 4096, 128, len(archive), 128, 1, len(archive), 4096} {
			runtime.GC()
			planAt := time.Now()
			planCPU := ma369CPU(t)
			q := archive
			if span > 1 {
				q = slices.Clone(archive)
			}
			for i := 0; span > 1 && i < len(q); i += span {
				slices.SortFunc(q[i:min(i+span, len(q))], func(a, b ma369Record) int {
					if k := cmp.Compare(a.loc.pack, b.loc.pack); k != 0 {
						return k
					}
					return cmp.Compare(a.loc.off, b.loc.off)
				})
			}
			planU := ma369CPU(t) - planCPU
			planW := time.Since(planAt).Microseconds()
			at := time.Now()
			cpu := ma369CPU(t)
			n, err := run(q, c)
			if err != nil {
				t.Fatal(c, span, err)
			}
			fmt.Printf("MA369 %d %d %d %d %d %d %d %d %d\n", c, span, ri, len(q), n, ma369CPU(t)-cpu, time.Since(at).Microseconds(), planU, planW)
		}
	}
}

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type ma397Entry struct {
	name          string
	kind          byte
	key, frameSHA [32]byte
	wire          []byte
}

func TestMA397NativeCachePacking(t *testing.T) {
	for _, expanded := range []bool{false, true} {
		t.Run(fmt.Sprint(expanded), func(t *testing.T) {
			lab := df24Lab(t)
			if expanded {
				for family := range 12 {
					x := b5Text(uint64(397+family), 128<<10)
					for rev := range 3 {
						lab.put(fmt.Sprintf("case-%03d", family), x)
						x = b5Mutate(x, uint64(3970+family*3+rev), 12)
					}
				}
				lab.reclaim()
			}
			g := df24Graph(t, lab.s, OptimizePolicy{})
			files, e := os.ReadDir(g.pc.dir)
			if e != nil {
				t.Fatal(e)
			}
			var all []ma397Entry
			var looseDisk, wireBytes int64
			for _, name := range files {
				if len(name.Name()) != 65 {
					continue
				}
				p := filepath.Join(g.pc.dir, name.Name())
				wire, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				k, e := decodeHexSHA256(name.Name()[1:])
				if e != nil {
					t.Fatal(e)
				}
				kind := name.Name()[0]
				if _, ok := rgPlanCacheOpen(wire, kind, k); !ok {
					t.Fatal(name.Name(), "not a complete native frame")
				}
				info, e := os.Stat(p)
				if e != nil {
					t.Fatal(e)
				}
				looseDisk += info.Sys().(*syscall.Stat_t).Blocks * 512
				wireBytes += int64(len(wire))
				all = append(all, ma397Entry{name.Name(), kind, k, sha256.Sum256(wire), wire})
			}
			if len(all) == 0 {
				t.Fatal("native planner made no plan-cache records")
			}
			sorts := slices.Clone(all)
			slices.SortStableFunc(sorts, func(a, b ma397Entry) int { return int(a.kind) - int(b.kind) })
			dst := t.TempDir()
			ps := &packState{}
			loc := map[string]packLoc{}
			var packedDisk int64
			for i := 0; i < len(sorts); {
				j := i + 1
				for j < len(sorts) && sorts[j].kind == sorts[i].kind {
					j++
				}
				pb, e := lab.s.newPackBuilder(tierHot, nil, j-i)
				if e != nil {
					t.Fatal(e)
				}
				nameByHash := map[[32]byte]string{}
				for _, r := range sorts[i:j] {
					pb.addEncoded(r.frameSHA, len(r.wire), r.wire, packCodecRaw)
					nameByHash[r.frameSHA] = r.name
				}
				tmp, _, e := pb.Finish()
				if e != nil {
					t.Fatal(e)
				}
				name := filepath.Join(dst, hex.EncodeToString(pb.sum[:])+".pack")
				if e = os.Rename(tmp, name); e != nil {
					t.Fatal(e)
				}
				inf, rr, e := loadPackFile(name)
				if e != nil {
					t.Fatal(e)
				}
				inf.path = name
				id := int32(len(ps.packs))
				ps.packs = append(ps.packs, inf)
				for _, r := range rr {
					loc[nameByHash[r.sha]] = packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec, pack: id}
				}
				st, e := os.Stat(name)
				if e != nil {
					t.Fatal(e)
				}
				packedDisk += st.Sys().(*syscall.Stat_t).Blocks * 512
				t.Logf("MA397 shape %t kind %c entries %d pack_B %d disk_B %d", expanded, sorts[i].kind, j-i, st.Size(), st.Sys().(*syscall.Stat_t).Blocks*512)
				i = j
			}
			for round, packed := range []bool{false, true, true, false, false, true} {
				hs := make([]packHandles, len(ps.packs))
				start := time.Now()
				for _, r := range all {
					var got []byte
					var e error
					if packed {
						q := loc[r.name]
						got, e = ps.readPackedH(r.frameSHA, q, &hs[q.pack])
					} else {
						got, e = os.ReadFile(filepath.Join(g.pc.dir, r.name))
					}
					if e != nil || !bytes.Equal(got, r.wire) {
						t.Fatal(r.name, e)
					}
					payload, ok := rgPlanCacheOpen(got, r.kind, r.key)
					if !ok {
						t.Fatal("bad frame", r.name)
					}
					if _, e = rgPlanCacheInflateBytes(payload); e != nil {
						t.Fatal(e)
					}
				}
				for i := range hs {
					hs[i].close()
				}
				t.Logf("MA397 shape %t packed %t round %d frames %d packs %d logical_B %d loose_B %d packed_B %d elapsed_us %d",
					expanded, packed, round, len(all), len(ps.packs), wireBytes, looseDisk, packedDisk, time.Since(start).Microseconds())
			}
		})
	}
}

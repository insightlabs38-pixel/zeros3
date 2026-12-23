package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ext98Price struct {
	baseline, chosen int64
	blocked          int
}

func ext98Pack(t *testing.T, records, known map[[32]byte][]byte, pct int64) (*Store, int64, ext98Price, map[byte]int) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	var ids [][32]byte
	for id := range records {
		if _, ok := known[id]; !ok {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	plain := newBlockCompressor(true, 0)
	plain.static = true
	blocked := newBlockCompressor(true, 14)
	var stored int64
	var price ext98Price
	codecs := map[byte]int{}
	for i := 0; i < len(ids); {
		j := i
		var size int
		for j < len(ids) && (j == i || size+len(records[ids[j]]) <= 8<<20) {
			size += len(records[ids[j]])
			j++
		}
		b, e := s.newPackBuilder(tierWarm, nil, j-i)
		if e != nil {
			t.Fatal(e)
		}
		for _, id := range ids[i:j] {
			raw := records[id]
			p, codec := plain.encode(raw)
			base := len(p)
			price.baseline += int64(base) + packRecordBytes
			if len(raw) >= 32<<10 {
				q, k := blocked.encode(raw)
				// Fixed prospective policy: prefer authenticated 16KiB blocked
				// records only if their actual native price is within a per-record
				// percentage of the incumbent. Never force a raw block or weaker proof.
				if k == packCodecBlocked && int64(len(q))*100 <= int64(base)*(100+pct) {
					p, codec = q, k
					price.blocked++
				}
			}
			price.chosen += int64(len(p)) + packRecordBytes
			b.addEncoded(id, len(raw), p, codec)
		}
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierWarm, path, entries)
		if e != nil {
			t.Fatal(e)
		}
		stored += info.size
		for _, r := range entries {
			codecs[r.codec]++
		}
		i = j
	}
	return s, stored, price, codecs
}
func TestBacklogExt98(t *testing.T) {
	root := os.Getenv("ZEROS3_EXT94_ROOT")
	for _, label := range []string{"A", "B"} {
		t.Run(label, func(t *testing.T) {
			img := ext94Read(t, filepath.Join(root, "image"+label+".ext4"))
			filePieces, fileRecords := ext94Files(t, filepath.Join(root, "tree"+label))
			refs := ext94Extents(t, filepath.Join(root, "extents"+label+".tsv"))
			m := ext94ModelFile(t, img, filePieces, refs, true)
			recipe, shared, n := ext94Recipe(t, m, img, fileRecords)
			for _, pct := range []int64{0, 2, 5, 10} {
				t.Run(fmt.Sprint(pct), func(t *testing.T) {
					fs, fp, fprice, fc := ext98Pack(t, fileRecords, nil, pct)
					defer fs.Close()
					is, ip, iprice, ic := ext98Pack(t, m.records, fileRecords, pct)
					defer is.Close()
					ext94VerifyRecipe(t, recipe, img, fileRecords, fs, is)
					ext96Range(t, m, img, fileRecords, fs, is)
					t.Logf("image=%s allowed_extra_pct=%d file_pack=%d image_pack=%d recipe=%d total=%d shared=%d refs=%d file_price_base=%d file_price_chosen=%d file_blocked=%d gap_price_base=%d gap_price_chosen=%d gap_blocked=%d file_codecs=%v gap_codecs=%v", label, pct, fp, ip, len(recipe), fp+ip+int64(len(recipe)), shared, n, fprice.baseline, fprice.chosen, fprice.blocked, iprice.baseline, iprice.chosen, iprice.blocked, fc, ic)
				})
			}
		})
	}
}

type ext98Arm struct {
	sum                   [32]byte
	logical               int
	base, blocked         []byte
	baseCodec, blockCodec byte
	benefit               float64
}

func ext98Choices(t *testing.T, records, known map[[32]byte][]byte, m ext94Model) []ext98Arm {
	t.Helper()
	coverage := map[[32]byte]int64{}
	for _, p := range m.pieces {
		if !p.zero {
			coverage[p.sum] += p.n + 4096
		}
	}
	plain := newBlockCompressor(true, 0)
	plain.static = true
	block := newBlockCompressor(true, 14)
	var arms []ext98Arm
	for id, raw := range records {
		if _, ok := known[id]; ok {
			continue
		}
		p, codec := plain.encode(raw)
		a := ext98Arm{sum: id, logical: len(raw), base: bytes.Clone(p), baseCodec: codec}
		if len(raw) >= 32<<10 && coverage[id] > 0 {
			q, k := block.encode(raw)
			if k == packCodecBlocked {
				a.blocked = bytes.Clone(q)
				a.blockCodec = k
				// Expected decoded-byte saving for uniformly located 4KiB ranges.
				// This is a geometry estimate, not a trace-trained actual read price.
				a.benefit = float64(coverage[id]) * float64(max(0, len(raw)-16384-4096)) / float64(m.logical)
			}
		}
		arms = append(arms, a)
	}
	slices.SortFunc(arms, func(a, b ext98Arm) int { return bytes.Compare(a.sum[:], b.sum[:]) })
	return arms
}
func ext98Budget(files, gaps []ext98Arm, bp int64) map[[32]byte]bool {
	all := append(slices.Clone(files), gaps...)
	var base int64
	for _, a := range all {
		base += int64(len(a.base)) + packRecordBytes
	}
	budget := base * bp / 10000
	var eligible []ext98Arm
	out := map[[32]byte]bool{}
	for _, a := range all {
		if a.blocked == nil || a.benefit <= 0 {
			continue
		}
		extra := int64(len(a.blocked) - len(a.base))
		if extra <= 0 {
			out[a.sum] = true
			budget -= extra
		} else {
			eligible = append(eligible, a)
		}
	}
	slices.SortFunc(eligible, func(a, b ext98Arm) int {
		av := a.benefit / float64(len(a.blocked)-len(a.base))
		bv := b.benefit / float64(len(b.blocked)-len(b.base))
		if av > bv {
			return -1
		}
		if av < bv {
			return 1
		}
		return bytes.Compare(a.sum[:], b.sum[:])
	})
	for _, a := range eligible {
		extra := int64(len(a.blocked) - len(a.base))
		if extra <= budget {
			budget -= extra
			out[a.sum] = true
		}
	}
	return out
}
func ext98SelectedPack(t *testing.T, arms []ext98Arm, selected map[[32]byte]bool) (*Store, int64, int) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	var total int64
	var count int
	for i := 0; i < len(arms); {
		j := i
		size := 0
		for j < len(arms) && (j == i || size+arms[j].logical <= 8<<20) {
			size += arms[j].logical
			j++
		}
		b, e := s.newPackBuilder(tierWarm, nil, j-i)
		if e != nil {
			t.Fatal(e)
		}
		for _, a := range arms[i:j] {
			p, k := a.base, a.baseCodec
			if selected[a.sum] && a.blocked != nil {
				p, k = a.blocked, a.blockCodec
				count++
			}
			b.addEncoded(a.sum, a.logical, p, k)
		}
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierWarm, path, entries)
		if e != nil {
			t.Fatal(e)
		}
		total += info.size
		i = j
	}
	return s, total, count
}
func TestBacklogExt98Budget(t *testing.T) {
	root := os.Getenv("ZEROS3_EXT94_ROOT")
	for _, label := range []string{"A", "B"} {
		t.Run(label, func(t *testing.T) {
			img := ext94Read(t, filepath.Join(root, "image"+label+".ext4"))
			filePieces, fileRecords := ext94Files(t, filepath.Join(root, "tree"+label))
			refs := ext94Extents(t, filepath.Join(root, "extents"+label+".tsv"))
			m := ext94ModelFile(t, img, filePieces, refs, true)
			recipe, _, _ := ext94Recipe(t, m, img, fileRecords)
			fileArms := ext98Choices(t, fileRecords, nil, m)
			gapArms := ext98Choices(t, m.records, fileRecords, m)
			for _, bp := range []int64{0, 50, 100, 200, 500} {
				t.Run(fmt.Sprint(bp), func(t *testing.T) {
					chosen := ext98Budget(fileArms, gapArms, bp)
					fs, fp, fc := ext98SelectedPack(t, fileArms, chosen)
					defer fs.Close()
					is, ip, ic := ext98SelectedPack(t, gapArms, chosen)
					defer is.Close()
					ext94VerifyRecipe(t, recipe, img, fileRecords, fs, is)
					ext96Range(t, m, img, fileRecords, fs, is)
					t.Logf("image=%s global_budget_bp=%d file_pack=%d gap_pack=%d recipe=%d combined=%d file_blocked=%d gap_blocked=%d", label, bp, fp, ip, len(recipe), fp+ip+int64(len(recipe)), fc, ic)
				})
			}
		})
	}
}

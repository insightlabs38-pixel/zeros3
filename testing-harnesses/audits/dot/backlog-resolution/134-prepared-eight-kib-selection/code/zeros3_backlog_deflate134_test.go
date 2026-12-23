package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func def134Files(t *testing.T, root string) [][]byte {
	t.Helper()
	var ps []string
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if info.Size() > 4<<10 && info.Size() <= 8<<10 {
			ps = append(ps, p)
		}
		return nil
	})
	if e != nil || len(ps) < 20 {
		t.Fatalf("actual objects %d %v", len(ps), e)
	}
	sort.Strings(ps)
	var out [][]byte
	n := min(len(ps), 160)
	for i := range n {
		b, e := os.ReadFile(ps[i*(len(ps)-1)/(n-1)])
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, b)
	}
	return out
}
func def134Slices(t *testing.T, p string) [][]byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil || len(b) < 64<<10 {
		t.Fatal(e)
	}
	var out [][]byte
	for _, n := range []int{4096, 4097, 6144, 8192, 8193} {
		for i := 0; i < 24; i++ {
			at := i * (len(b) - n) / 23
			out = append(out, b[at:at+n])
		}
	}
	return out
}
func def134Run(t *testing.T, data [][]byte) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	all := map[[32]byte][]byte{}
	var batch []compactCandidate
	for _, q := range data {
		h := sha256.Sum256(q)
		if all[h] == nil {
			all[h] = q
			batch = append(batch, compactCandidate{sum: h, size: int64(len(q))})
		}
	}
	c := newPackCompressor()
	c.static = true
	c.num = true
	type outRecord struct {
		wire  []byte
		codec byte
	}
	var out []outRecord
	var bytesSum, priceSum, errSum int64
	var codecs [256]int
	h := sha256.New()
	var source int64
	at, cpu := time.Now(), heat93CPU()
	for round := 0; round < 3; round++ {
		for _, r := range batch {
			q := all[r.sum]
			z, codec := c.encode(q)
			if round == 0 {
				out = append(out, outRecord{bytes.Clone(z), codec})
				source += int64(len(q))
				bytesSum += int64(len(z))
				codecs[codec]++
				h.Write(r.sum[:])
				h.Write([]byte{codec})
				h.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(z))))
				h.Write(z)
			}
		}
	}
	encCPU, encWall := heat93CPU()-cpu, time.Since(at)
	for i, r := range batch {
		z := out[i]
		p, e := decodePackPayload(z.codec, z.wire, uint32(r.size), r.sum, nil)
		if e != nil || !bytes.Equal(p, all[r.sum]) {
			t.Fatal("exact record", e)
		}
	}
	at, cpu = time.Now(), heat93CPU()
	for round := 0; round < 3; round++ {
		for i, r := range batch {
			n := packPriceLen(all[r.sum])
			if round == 0 {
				priceSum += n
				x := n - int64(len(out[i].wire))
				if x < 0 {
					x = -x
				}
				errSum += x
			}
		}
	}
	priceCPU := heat93CPU() - cpu
	// Actual verified staged hot pack additionally exercises reference/context
	// competition, source layout and fully serialized physical record framing.
	at, cpu = time.Now(), heat93CPU()
	path, _, e := s.stagePack(tierHot, batch, func(id [32]byte) ([]byte, error) {
		if q := all[id]; q != nil {
			return q, nil
		}
		return nil, fmt.Errorf("missing source")
	}, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	info, entries, e := verifyPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[[32]byte]bool{}
	var actual [256]int
	for _, r := range entries {
		actual[r.codec]++
		if isPackDict(r.codec) {
			continue
		}
		if all[r.sha] == nil || seen[r.sha] {
			t.Fatal("native pack logical identity")
		}
		seen[r.sha] = true
	}
	if len(seen) != len(batch) {
		t.Fatal("native pack missing")
	}
	t.Logf("records=%d source=%d standalone=%d price=%d absolute_price_error=%d raw=%d deflate=%d static=%d numeric=%d exact_record_set=%x encodeCPU=%s encodeWall=%s priceCPU=%s native_pack=%d native_pack_id=%s native_rel2=%d native_numeric=%d native_stage_and_verifyCPU=%s", len(batch), source, bytesSum, priceSum, errSum, codecs[packCodecRaw], codecs[packCodecDeflate], codecs[packCodecStatic], codecs[packCodecNum], h.Sum(nil), encCPU, encWall, priceCPU, info.size, info.id, actual[packCodecRel2], actual[packCodecNum], heat93CPU()-cpu)
}
func TestBacklogDeflate134(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	if root == "" {
		t.Fatal("root")
	}
	for _, v := range []string{"01", "02"} {
		t.Run("actual-cldr-"+v, func(t *testing.T) {
			def134Run(t, def134Files(t, filepath.Join(root, "ref72-structured", "cldr-numbers", v)))
		})
	}
	wheel, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheel) == 0 {
		t.Fatal(e)
	}
	for _, c := range []struct{ name, path string }{
		{"hist-source", filepath.Join(root, "wholetrace47", "corpus", "6a8f18084021014b79f5b379c56c77554baa746e.go.txt")},
		{"scientific", filepath.Join(root, "arrays108", "fixtures", "ncep-air-hold-2-53.bin")},
		{"elf", filepath.Join(root, "exe71", "6a8f18084021014b79f5b379c56c77554baa746e", "zeros3")},
		{"wheel", wheel[0]},
	} {
		t.Run(c.name, func(t *testing.T) { def134Run(t, def134Slices(t, c.path)) })
	}
}

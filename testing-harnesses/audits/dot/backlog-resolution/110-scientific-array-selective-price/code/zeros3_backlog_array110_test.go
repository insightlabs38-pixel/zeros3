package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type array110Part struct {
	array108Part
	mode byte
}

func array110Native(t *testing.T, s *Store, data []byte, w, row int, choice byte, policy string) (int64, time.Duration) {
	t.Helper()
	const size = 64 << 10
	comp := newPackCompressor()
	comp.static = true
	b, e := s.newPackBuilder(tierHot, comp, (len(data)+size-1)/size)
	if e != nil {
		t.Fatal(e)
	}
	var parts []array110Part
	seen := map[[32]byte]bool{}
	var shortlisted, trials, promoted int
	at, cpu := time.Now(), array108CPU()
	for off := 0; off < len(data); off += size {
		raw := data[off:min(off+size, len(data))]
		mode := byte(0)
		chosen := raw
		var payload []byte
		var codec byte
		if policy == "fixed" {
			mode = choice
			chosen = array108Transform(raw, w, row, off/w, mode, false)
			payload, codec = comp.encode(chosen)
		} else {
			// Prefix price uses the engine's existing cheap native price model only
			// to decide whether to try the one preselected transformation.
			try := policy == "oracle"
			if policy == "screen" {
				n := min(4<<10, len(raw))
				p := raw[:n]
				q := array108Transform(p, w, row, off/w, choice, false)
				if packPriceLen(q)+int64(max(16, n/50)) < packPriceLen(p) {
					try = true
					shortlisted++
				}
			}
			payload, codec = comp.encode(raw)
			if try && choice != 0 {
				trials++
				rp := bytes.Clone(payload)
				q := array108Transform(raw, w, row, off/w, choice, false)
				np, nc := comp.encode(q)
				if len(np)+1+max(16, len(rp)/100) < len(rp) {
					chosen, mode, payload, codec = q, choice, np, nc
					promoted++
				} else {
					payload = rp
				}
			}
		}
		id := sha256.Sum256(chosen)
		parts = append(parts, array110Part{array108Part{id, sha256.Sum256(raw), len(raw)}, mode})
		if !seen[id] {
			seen[id] = true
			b.addEncoded(id, len(chosen), payload, codec)
		}
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	elapsed, used := time.Since(at), array108CPU()-cpu
	whole := sha256.Sum256(data)
	recipe := append([]byte("AR110"), byte(w))
	recipe = binary.AppendUvarint(recipe, uint64(row))
	recipe = binary.AppendUvarint(recipe, uint64(len(data)))
	recipe = append(recipe, whole[:]...)
	recipe = binary.AppendUvarint(recipe, uint64(len(parts)))
	for _, p := range parts {
		recipe = append(recipe, p.mode)
		recipe = append(recipe, p.sha[:]...)
		recipe = append(recipe, p.orig[:]...)
		recipe = binary.AppendUvarint(recipe, uint64(p.size))
	}
	d := recipe[6:]
	read := func() uint64 {
		v, n := binary.Uvarint(d)
		if n <= 0 {
			t.Fatal("recipe field")
		}
		d = d[n:]
		return v
	}
	if string(recipe[:5]) != "AR110" || int(recipe[5]) != w || int(read()) != row || int(read()) != len(data) || !bytes.Equal(d[:32], whole[:]) {
		t.Fatal("recipe header")
	}
	d = d[32:]
	count := int(read())
	if count != len(parts) {
		t.Fatal("recipe count")
	}
	parsed := make([]array110Part, count)
	for i := range parsed {
		if len(d) < 65 {
			t.Fatal("recipe row")
		}
		parsed[i].mode = d[0]
		copy(parsed[i].sha[:], d[1:33])
		copy(parsed[i].orig[:], d[33:65])
		d = d[65:]
		parsed[i].size = int(read())
		if parsed[i] != parts[i] {
			t.Fatal("parsed row identity")
		}
	}
	if len(d) != 0 {
		t.Fatal("recipe tail")
	}
	parts = parsed
	info, entries, e := verifyPackFile(path)
	if e != nil || len(entries) != len(seen) {
		t.Fatal("physical verification", e)
	}
	idx := map[[32]byte]packEntry{}
	for _, pe := range entries {
		idx[pe.sha] = pe
	}
	st := &packState{packs: []packInfo{info}}
	readPart := func(i int) ([]byte, int64) {
		p := parts[i]
		pe, ok := idx[p.sha]
		if !ok {
			t.Fatal("recipe missing record")
		}
		loc := packLoc{pack: 0, tier: tierHot, codec: pe.codec, stored: pe.stored, logical: pe.logical, off: pe.off}
		z, e := st.readPacked(pe.sha, loc)
		if e != nil {
			t.Fatal(e)
		}
		raw := array108Transform(z, w, row, i*size/w, p.mode, true)
		if len(raw) != p.size || sha256.Sum256(raw) != p.orig || !bytes.Equal(raw, data[i*size:i*size+len(raw)]) {
			t.Fatal("native source data")
		}
		return raw, int64(pe.stored) + pe.recHdr()
	}
	h := sha256.New()
	for i := range parts {
		raw, _ := readPart(i)
		h.Write(raw)
	}
	if !bytes.Equal(h.Sum(nil), whole[:]) {
		t.Fatal("whole digest")
	}
	rng := rand.New(rand.NewPCG(108, 2))
	at, cpu = time.Now(), array108CPU()
	var storage int64
	for j := 0; j < 64; j++ {
		i := rng.IntN(len(parts))
		p, n := readPart(i)
		l := min(4096, len(p))
		off := rng.IntN(len(p) - l + 1)
		if !bytes.Equal(p[off:off+l], data[i*size+off:i*size+off+l]) {
			t.Fatal("range")
		}
		storage += n
	}
	total := info.size + int64(len(recipe))
	t.Logf("policy=%s choice=%d parts=%d unique=%d shortlisted=%d trials=%d promoted=%d total=%d pack=%d recipe=%d encode_cpu=%s encode_wall=%s range_cpu=%s range_wall=%s range_encoded_bytes=%d whole=%x", policy, choice, len(parts), len(entries), shortlisted, trials, promoted, total, info.size, len(recipe), used, elapsed, array108CPU()-cpu, time.Since(at), storage, whole)
	return total, used
}
func TestBacklogArray110(t *testing.T) {
	root := os.Getenv("ZEROS3_ARRAY108_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.bin"))
	if e != nil || len(files) != 6 {
		t.Fatal("inputs", e)
	}
	sort.Strings(files)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	// Fix the choice based on prior independent dev, before this holdout run.
	choices := map[string]byte{"ersst-sst": 2, "ncep-air": 4, "rasm-tair": 1}
	for _, f := range files {
		base := strings.TrimSuffix(filepath.Base(f), ".bin")
		ss := strings.Split(base, "-")
		w, _ := strconv.Atoi(ss[len(ss)-2])
		row, _ := strconv.Atoi(ss[len(ss)-1])
		family := strings.Join(ss[:len(ss)-3], "-")
		choice := choices[family]
		data, e := os.ReadFile(f)
		if e != nil || choice == 0 {
			t.Fatal("input", f, e)
		}
		t.Run(base, func(t *testing.T) {
			for _, p := range []string{"raw", "fixed", "screen", "oracle"} {
				array110Native(t, s, data, w, row, choice, p)
			}
		})
	}
}

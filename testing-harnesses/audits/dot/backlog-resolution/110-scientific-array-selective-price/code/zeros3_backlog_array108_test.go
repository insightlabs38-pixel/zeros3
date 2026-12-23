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
	"syscall"
	"testing"
	"time"
)

func array108CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func array108Word(b []byte, w int) uint64 {
	switch w {
	case 2:
		return uint64(binary.LittleEndian.Uint16(b))
	case 4:
		return uint64(binary.LittleEndian.Uint32(b))
	case 8:
		return binary.LittleEndian.Uint64(b)
	}
	panic("width")
}
func array108Put(b []byte, w int, v uint64) {
	switch w {
	case 2:
		binary.LittleEndian.PutUint16(b, uint16(v))
	case 4:
		binary.LittleEndian.PutUint32(b, uint32(v))
	case 8:
		binary.LittleEndian.PutUint64(b, v)
	default:
		panic("width")
	}
}
func array108Predict(data []byte, w, row, base, j int, mode byte) uint64 {
	if mode == 0 || mode == 1 {
		return 0
	}
	var left, up, diag uint64
	if j > 0 && (base+j)%row != 0 {
		left = array108Word(data[(j-1)*w:], w)
	}
	if mode != 4 {
		return left
	}
	if j >= row {
		up = array108Word(data[(j-row)*w:], w)
	}
	if j > row && (base+j)%row != 0 {
		diag = array108Word(data[(j-row-1)*w:], w)
	}
	return left + up - diag
}
func array108Transform(b []byte, w, row, base int, mode byte, undo bool) []byte {
	if mode == 0 {
		return bytes.Clone(b)
	}
	n := len(b) / w
	out := make([]byte, len(b))
	if !undo {
		for j := 0; j < n; j++ {
			v := array108Word(b[j*w:], w)
			pred := array108Predict(b, w, row, base, j, mode)
			if mode == 3 {
				v ^= pred
			} else {
				v -= pred
			}
			for k := 0; k < w; k++ {
				out[k*n+j] = byte(v >> uint(8*k))
			}
		}
	} else {
		for j := 0; j < n; j++ {
			var v uint64
			for k := 0; k < w; k++ {
				v |= uint64(b[k*n+j]) << uint(8*k)
			}
			pred := array108Predict(out, w, row, base, j, mode)
			if mode == 3 {
				v ^= pred
			} else {
				v += pred
			}
			array108Put(out[j*w:], w, v)
		}
	}
	return out
}

type array108Part struct {
	sha, orig [32]byte
	size      int
}

func array108Pack(t *testing.T, s *Store, data []byte, w, row int, mode byte, cold bool) (total int64) {
	t.Helper()
	const size = 64 << 10
	comp := newPackCompressor()
	comp.static = !cold
	comp.native = cold
	b, e := s.newPackBuilder(tierHot, comp, (len(data)+size-1)/size)
	if e != nil {
		t.Fatal(e)
	}
	var parts []array108Part
	seen := map[[32]byte]bool{}
	at, cpu := time.Now(), array108CPU()
	for off := 0; off < len(data); off += size {
		end := min(off+size, len(data))
		orig := data[off:end]
		enc := array108Transform(orig, w, row, off/w, mode, false)
		if !bytes.Equal(array108Transform(enc, w, row, off/w, mode, true), orig) {
			t.Fatal("transform inverse")
		}
		id := sha256.Sum256(enc)
		parts = append(parts, array108Part{id, sha256.Sum256(orig), len(orig)})
		if !seen[id] {
			b.Add(id, enc)
			seen[id] = true
		}
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	encWall, encCPU := time.Since(at), array108CPU()-cpu
	// Explicit research recipe: original whole identity, geometry, selection,
	// record identity and exact original block identity, including raw arm.
	recipe := append([]byte("AR108"), mode, byte(w))
	recipe = binary.AppendUvarint(recipe, uint64(row))
	recipe = binary.AppendUvarint(recipe, uint64(len(data)))
	whole := sha256.Sum256(data)
	recipe = append(recipe, whole[:]...)
	recipe = binary.AppendUvarint(recipe, uint64(len(parts)))
	for _, p := range parts {
		recipe = append(recipe, p.sha[:]...)
		recipe = append(recipe, p.orig[:]...)
		recipe = binary.AppendUvarint(recipe, uint64(p.size))
	}
	// Parse the independently serialized recipe used for reconstruction.
	d := recipe[7:]
	read := func() uint64 {
		x, n := binary.Uvarint(d)
		if n <= 0 {
			t.Fatal("recipe field")
		}
		d = d[n:]
		return x
	}
	if string(recipe[:5]) != "AR108" || recipe[5] != mode || int(recipe[6]) != w || int(read()) != row || int(read()) != len(data) || !bytes.Equal(d[:32], whole[:]) {
		t.Fatal("recipe header")
	}
	d = d[32:]
	count := int(read())
	if count != len(parts) {
		t.Fatal("record count")
	}
	parsed := make([]array108Part, count)
	for i := range parsed {
		if len(d) < 64 {
			t.Fatal("recipe fields")
		}
		copy(parsed[i].sha[:], d[:32])
		copy(parsed[i].orig[:], d[32:64])
		d = d[64:]
		parsed[i].size = int(read())
		if parsed[i] != parts[i] {
			t.Fatal("recipe row")
		}
	}
	if len(d) != 0 {
		t.Fatal("recipe trailing bytes")
	}
	parts = parsed
	// Ordinary native pack verifier first verifies all physical bytes and
	// unique record identities. Use the serialized logical order to rebuild,
	// including deduplicated transformed or raw blocks.
	at, cpu = time.Now(), array108CPU()
	info, entries, e := verifyPackFile(path)
	if e != nil || len(entries) != len(seen) {
		t.Fatal("native pack proof", e)
	}
	st := &packState{packs: []packInfo{info}}
	byID := make(map[[32]byte]packEntry, len(entries))
	for _, pe := range entries {
		byID[pe.sha] = pe
	}
	h := sha256.New()
	off := 0
	for _, part := range parts {
		pe, ok := byID[part.sha]
		if !ok {
			t.Fatal("recipe reference")
		}
		loc := packLoc{pack: 0, tier: tierHot, codec: pe.codec, stored: pe.stored, logical: pe.logical, off: pe.off}
		decoded, e := st.readPacked(pe.sha, loc)
		if e != nil {
			t.Fatal(e)
		}
		raw := array108Transform(decoded, w, row, off/w, mode, true)
		if len(raw) != part.size || sha256.Sum256(raw) != part.orig {
			t.Fatal("native full proof")
		}
		h.Write(raw)
		off += len(raw)
	}
	if off != len(data) || !bytes.Equal(h.Sum(nil), whole[:]) {
		t.Fatal("whole proof")
	}
	verWall, verCPU := time.Since(at), array108CPU()-cpu
	rng := rand.New(rand.NewPCG(108, 2))
	var stored int64
	at, cpu = time.Now(), array108CPU()
	for k := 0; k < 64; k++ {
		i := rng.IntN(len(parts))
		pe := byID[parts[i].sha]
		loc := packLoc{pack: 0, tier: tierHot, codec: pe.codec, stored: pe.stored, logical: pe.logical, off: pe.off}
		p, e := st.readPacked(pe.sha, loc)
		if e != nil {
			t.Fatal(e)
		}
		raw := array108Transform(p, w, row, i*size/w, mode, true)
		if sha256.Sum256(raw) != parts[i].orig || !bytes.Equal(raw, data[i*size:i*size+len(raw)]) {
			t.Fatal("native range record")
		}
		n := min(4096, len(raw))
		off := rng.IntN(len(raw) - n + 1)
		if !bytes.Equal(raw[off:off+n], data[i*size+off:i*size+off+n]) {
			t.Fatal("4KiB range")
		}
		stored += int64(pe.stored) + pe.recHdr()
	}
	t.Logf("mode=%d cold=%t decoded=%d unique=%d logical=%d pack=%d recipe=%d total=%d allocated=%d encode_wall=%s encode_cpu=%s verify_wall=%s verify_cpu=%s range_cpu=%s range_wall=%s range_encoded_bytes=%d whole=%x", mode, cold, len(data), len(entries), len(parts), info.size, len(recipe), info.size+int64(len(recipe)), allocatedBytes(path), encWall, encCPU, verWall, verCPU, array108CPU()-cpu, time.Since(at), stored, whole)
	return info.size + int64(len(recipe))
}
func TestBacklogArray108(t *testing.T) {
	root := os.Getenv("ZEROS3_ARRAY108_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.bin"))
	if e != nil || len(files) != 6 {
		t.Fatalf("fixtures %d %v", len(files), e)
	}
	sort.Strings(files)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	chosen := map[string]byte{}
	for _, f := range files {
		base := strings.TrimSuffix(filepath.Base(f), ".bin")
		ss := strings.Split(base, "-")
		w, _ := strconv.Atoi(ss[len(ss)-2])
		row, _ := strconv.Atoi(ss[len(ss)-1])
		phase := ss[len(ss)-3]
		family := strings.Join(ss[:len(ss)-3], "-")
		data, e := os.ReadFile(f)
		if e != nil || w == 0 || row == 0 || len(data)%w != 0 {
			t.Fatal("shape", f, e)
		}
		t.Run(base, func(t *testing.T) {
			var best int64 = 1 << 62
			var mode byte
			for m := byte(0); m <= 4; m++ {
				v := array108Pack(t, s, data, w, row, m, false)
				if v < best {
					best = v
					mode = m
				}
			}
			if phase == "dev" {
				chosen[family] = mode
			} else {
				t.Logf("holdout family=%s dev_selected=%d holdout_best=%d", family, chosen[family], mode)
			}
			// Compare cold coding separately on the same predetermined development
			// selection, rather than taking the best cold result from many extra trials.
			if phase == "dev" {
				array108Pack(t, s, data, w, row, 0, true)
				if mode != 0 {
					array108Pack(t, s, data, w, row, mode, true)
				}
			}
		})
	}
}

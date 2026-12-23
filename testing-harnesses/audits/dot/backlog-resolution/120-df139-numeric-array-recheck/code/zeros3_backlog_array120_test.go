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

func array120CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func array120Word(b []byte, w int) uint64 {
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
func array120Put(b []byte, w int, v uint64) {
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
func array120Predict(data []byte, w, row, base, j int, mode byte) uint64 {
	if mode == 0 || mode == 1 {
		return 0
	}
	var left, up, diag uint64
	if j > 0 && (base+j)%row != 0 {
		left = array120Word(data[(j-1)*w:], w)
	}
	if mode != 4 {
		return left
	}
	if j >= row {
		up = array120Word(data[(j-row)*w:], w)
	}
	if j > row && (base+j)%row != 0 {
		diag = array120Word(data[(j-row-1)*w:], w)
	}
	return left + up - diag
}
func array120Transform(b []byte, w, row, base int, mode byte, undo bool) []byte {
	if mode == 0 {
		return bytes.Clone(b)
	}
	n := len(b) / w
	out := make([]byte, len(b))
	if !undo {
		for j := 0; j < n; j++ {
			v := array120Word(b[j*w:], w)
			pred := array120Predict(b, w, row, base, j, mode)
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
			pred := array120Predict(out, w, row, base, j, mode)
			if mode == 3 {
				v ^= pred
			} else {
				v += pred
			}
			array120Put(out[j*w:], w, v)
		}
	}
	return out
}

type array120Part struct {
	sha, orig [32]byte
	size      int
}

func array120Pack(t *testing.T, s *Store, data []byte, w, row int, mode byte, num bool) (total int64) {
	t.Helper()
	const size = 64 << 10
	comp := newPackCompressor()
	comp.static = true
	comp.num = num
	b, e := s.newPackBuilder(tierHot, comp, (len(data)+size-1)/size)
	if e != nil {
		t.Fatal(e)
	}
	var parts []array120Part
	seen := map[[32]byte]bool{}
	at, cpu := time.Now(), array120CPU()
	for off := 0; off < len(data); off += size {
		end := min(off+size, len(data))
		orig := data[off:end]
		enc := array120Transform(orig, w, row, off/w, mode, false)
		if !bytes.Equal(array120Transform(enc, w, row, off/w, mode, true), orig) {
			t.Fatal("transform inverse")
		}
		id := sha256.Sum256(enc)
		parts = append(parts, array120Part{id, sha256.Sum256(orig), len(orig)})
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
	encWall, encCPU := time.Since(at), array120CPU()-cpu
	// Explicit research recipe: original whole identity, geometry, selection,
	// record identity and exact original block identity, including raw arm.
	recipe := append([]byte("AR120"), mode, byte(w))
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
	if string(recipe[:5]) != "AR120" || recipe[5] != mode || int(recipe[6]) != w || int(read()) != row || int(read()) != len(data) || !bytes.Equal(d[:32], whole[:]) {
		t.Fatal("recipe header")
	}
	d = d[32:]
	count := int(read())
	if count != len(parts) {
		t.Fatal("record count")
	}
	parsed := make([]array120Part, count)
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
	at, cpu = time.Now(), array120CPU()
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
		raw := array120Transform(decoded, w, row, off/w, mode, true)
		if len(raw) != part.size || sha256.Sum256(raw) != part.orig {
			t.Fatal("native full proof")
		}
		h.Write(raw)
		off += len(raw)
	}
	if off != len(data) || !bytes.Equal(h.Sum(nil), whole[:]) {
		t.Fatal("whole proof")
	}
	verWall, verCPU := time.Since(at), array120CPU()-cpu
	var codecs [256]int
	for _, pe := range entries {
		codecs[pe.codec]++
	}
	t.Logf("codec_raw=%d codec_deflate=%d codec_static=%d codec_num=%d", codecs[packCodecRaw], codecs[packCodecDeflate], codecs[packCodecStatic], codecs[packCodecNum])
	rng := rand.New(rand.NewPCG(108, 2))
	var stored int64
	at, cpu = time.Now(), array120CPU()
	for k := 0; k < 64; k++ {
		i := rng.IntN(len(parts))
		pe := byID[parts[i].sha]
		loc := packLoc{pack: 0, tier: tierHot, codec: pe.codec, stored: pe.stored, logical: pe.logical, off: pe.off}
		p, e := st.readPacked(pe.sha, loc)
		if e != nil {
			t.Fatal(e)
		}
		raw := array120Transform(p, w, row, i*size/w, mode, true)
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
	t.Logf("mode=%d num=%t decoded=%d unique=%d logical=%d pack=%d recipe=%d total=%d allocated=%d encode_wall=%s encode_cpu=%s verify_wall=%s verify_cpu=%s range_cpu=%s range_wall=%s range_encoded_bytes=%d whole=%x", mode, num, len(data), len(entries), len(parts), info.size, len(recipe), info.size+int64(len(recipe)), allocatedBytes(path), encWall, encCPU, verWall, verCPU, array120CPU()-cpu, time.Since(at), stored, whole)
	return info.size + int64(len(recipe))
}
func TestBacklogArray120(t *testing.T) {
	root := os.Getenv("ZEROS3_ARRAY120_ROOT")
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
	chosen := map[string]byte{"ersst-sst": 2, "ncep-air": 4, "rasm-tair": 1}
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
			mode := chosen[family]
			if mode == 0 {
				t.Fatal("prior development choice")
			}
			for _, num := range []bool{false, true} {
				array120Pack(t, s, data, w, row, 0, num)
				array120Pack(t, s, data, w, row, mode, num)
			}
			_ = phase
		})
	}
}

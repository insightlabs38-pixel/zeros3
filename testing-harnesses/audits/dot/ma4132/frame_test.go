package exponentprobe

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"testing"
)

type ma4132Slice struct {
	Family, Role, File, Dtype, Sha256 string
	Step, Count                       int
}
type ma4132Block struct {
	rawOff, rawN int
	bodyOff      int64
	bodyN        int
	sum          [32]byte
}

func ma4132Deflate(t *testing.T, p []byte, level int) []byte {
	t.Helper()
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, level)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(p); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func ma4132Inflate(t *testing.T, p []byte, n int) []byte {
	t.Helper()
	r := flate.NewReader(bytes.NewReader(p))
	b, e := io.ReadAll(io.LimitReader(r, int64(n+1)))
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Close(); e != nil || len(b) != n {
		t.Fatalf("decoded length %d != %d: %v", len(b), n, e)
	}
	return b
}
func ma4132Planes(raw []byte, w int) []byte {
	n := len(raw) / w
	p := make([]byte, len(raw))
	for i, b := range raw {
		p[(i%w)*n+i/w] = b
	}
	return p
}
func ma4132Split(raw []byte, w int) (e, rest []byte) {
	n := len(raw) / w
	e, rest = make([]byte, n), make([]byte, (w-1)*n)
	for i := range n {
		p := raw[w*i:][:w]
		for j := 0; j < w-2; j++ {
			rest[j*n+i] = p[j]
		}
		e[i] = p[w-2]>>7 | p[w-1]<<1
		rest[(w-2)*n+i] = (p[w-2] & 127) | (p[w-1] & 128)
	}
	return
}
func ma4132Join(e, rest []byte, w int) []byte {
	n := len(e)
	p := make([]byte, n*w)
	for i, x := range e {
		for j := 0; j < w-2; j++ {
			p[w*i+j] = rest[j*n+i]
		}
		y := rest[(w-2)*n+i]
		p[w*i+w-2] = (y & 127) | x<<7
		p[w*i+w-1] = (y & 128) | x>>1
	}
	return p
}

// Mirror the DF110 record entropy gate and minimum saving, under the same
// comparably sized, standalone test frames. No preset/dictionary is modeled.
func ma4132StockPayload(t *testing.T, raw []byte) []byte {
	z := ma4132Deflate(t, raw, 6)
	if len(raw) >= 256 && len(z) > len(raw)-len(raw)/8 {
		if h := ma4132Deflate(t, raw, flate.HuffmanOnly); len(h) < len(z) {
			z = h
		}
	}
	if len(z) > len(raw)-max(1, len(raw)/16) {
		return raw
	}
	return z
}
func ma4132Encode(t *testing.T, raw []byte, w int, arm string) []byte {
	t.Helper()
	// All arms quote a mode and two lane lengths, including the incumbent.
	mode := byte(0)
	old := raw
	if z := ma4132StockPayload(t, raw); len(z) < len(old) {
		mode, old = 1, z
	}
	if z := ma4132StockPayload(t, ma4132Planes(raw, w)); len(z) < len(old) {
		mode, old = 2, z
	}
	head := make([]byte, 9)
	if arm != "current-style" {
		e, rest := ma4132Split(raw, w)
		level := 6
		if arm == "split-huffman-only" {
			level = flate.HuffmanOnly
		}
		z := ma4132Deflate(t, e, level)
		m := byte(3)
		if len(z) < len(e) {
			e = z
			m |= 16
		}
		z = ma4132Deflate(t, rest, 6)
		if len(z) < len(rest) {
			rest = z
			m |= 32
		}
		if len(e)+len(rest) < len(old) {
			head[0] = m
			binary.LittleEndian.PutUint32(head[1:5], uint32(len(e)))
			binary.LittleEndian.PutUint32(head[5:9], uint32(len(rest)))
			return append(append(head, e...), rest...)
		}
	}
	head[0] = mode
	binary.LittleEndian.PutUint32(head[1:5], uint32(len(old)))
	return append(head, old...)
}
func ma4132Decode(t *testing.T, p []byte, w, n int) []byte {
	t.Helper()
	if len(p) < 9 {
		t.Fatal("short frame")
	}
	a, b := int(binary.LittleEndian.Uint32(p[1:5])), int(binary.LittleEndian.Uint32(p[5:9]))
	if a < 0 || a > len(p)-9 || b != len(p)-9-a {
		t.Fatal("bad frame length")
	}
	switch p[0] & 15 {
	case 0:
		if a != n || b != 0 {
			t.Fatal("wrong raw size")
		}
		return p[9:]
	case 1:
		return ma4132Inflate(t, p[9:9+a], n)
	case 2:
		plane := ma4132Inflate(t, p[9:9+a], n)
		raw := make([]byte, n)
		for i := range raw {
			raw[i] = plane[i%w*(n/w)+i/w]
		}
		return raw
	case 3:
		e, rest := p[9:9+a], p[9+a:]
		if p[0]&16 != 0 {
			e = ma4132Inflate(t, e, n/w)
		}
		if p[0]&32 != 0 {
			rest = ma4132Inflate(t, rest, n-n/w)
		}
		if len(e) != n/w || len(rest) != n-n/w {
			t.Fatal("wrong split")
		}
		return ma4132Join(e, rest, w)
	default:
		t.Fatal("test frame mode")
		return nil
	}
}

func ma4132Write(t *testing.T, path string, sections [][]byte, w, window int, arm string) (int64, int64, int) {
	t.Helper()
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	count := 0
	for _, s := range sections {
		count += (len(s) + window - 1) / window
	}
	index := make([]byte, 8+48*count)
	copy(index, "PX01")
	binary.LittleEndian.PutUint32(index[4:8], uint32(count))
	if _, e = f.Write(index); e != nil {
		t.Fatal(e)
	}
	pos, rawOff, slot := len(index), 0, 8
	for _, s := range sections {
		for at := 0; at < len(s); at += window {
			raw := s[at:min(at+window, len(s))]
			payload := ma4132Encode(t, raw, w, arm)
			sum := sha256.Sum256(raw)
			binary.LittleEndian.PutUint64(index[slot:slot+8], uint64(pos))
			binary.LittleEndian.PutUint32(index[slot+8:slot+12], uint32(len(payload)))
			binary.LittleEndian.PutUint32(index[slot+12:slot+16], uint32(len(raw)))
			copy(index[slot+16:slot+48], sum[:])
			if _, e = f.Write(payload); e != nil {
				t.Fatal(e)
			}
			pos += len(payload)
			rawOff += len(raw)
			slot += 48
		}
	}
	if _, e = f.WriteAt(index, 0); e != nil {
		t.Fatal(e)
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if int64(pos) != st.Size() || rawOff == 0 {
		t.Fatal("bad packed length")
	}
	return st.Size(), st.Sys().(*syscall.Stat_t).Blocks * 512, len(index)
}

func ma4132Open(t *testing.T, f *os.File, total int) ([]ma4132Block, int) {
	t.Helper()
	var h [8]byte
	if _, e := f.ReadAt(h[:], 0); e != nil {
		t.Fatal(e)
	}
	count := int(binary.LittleEndian.Uint32(h[4:]))
	if string(h[:4]) != "PX01" || count < 1 || count > 4096 {
		t.Fatal("bad table")
	}
	tableN := 8 + 48*count
	tab := make([]byte, tableN)
	copy(tab, h[:])
	if _, e := f.ReadAt(tab[8:], 8); e != nil {
		t.Fatal(e)
	}
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	blocks := make([]ma4132Block, 0, (tableN-8)/48)
	var off int
	var end = int64(tableN)
	for p := 8; p < len(tab); p += 48 {
		r := ma4132Block{rawOff: off, bodyOff: int64(binary.LittleEndian.Uint64(tab[p : p+8])),
			bodyN: int(binary.LittleEndian.Uint32(tab[p+8 : p+12])), rawN: int(binary.LittleEndian.Uint32(tab[p+12 : p+16]))}
		copy(r.sum[:], tab[p+16:p+48])
		if r.rawN <= 0 || r.rawN > 256<<10 || r.bodyN < 9 || r.bodyN > r.rawN+9 || r.bodyOff != end {
			t.Fatal("bad record index")
		}
		end += int64(r.bodyN)
		off += r.rawN
		blocks = append(blocks, r)
	}
	if off != total || end != st.Size() {
		t.Fatal("index coverage differs")
	}
	return blocks, tableN
}

func ma4132Read(t *testing.T, f *os.File, b []ma4132Block, w, lo, n int) ([]byte, int) {
	t.Helper()
	res := make([]byte, 0, n)
	source := 0
	for _, r := range b {
		if r.rawOff >= lo+n {
			break
		}
		if r.rawOff+r.rawN <= lo {
			continue
		}
		payload := make([]byte, r.bodyN)
		if _, e := f.ReadAt(payload, r.bodyOff); e != nil {
			t.Fatal(e)
		}
		plain := ma4132Decode(t, payload, w, r.rawN)
		if sha256.Sum256(plain) != r.sum {
			t.Fatal("test record SHA mismatch")
		}
		res = append(res, plain[max(0, lo-r.rawOff):min(r.rawN, lo+n-r.rawOff)]...)
		source += r.bodyN
	}
	return res, source
}

func TestMA4132RealFrames(t *testing.T) {
	var fs syscall.Statfs_t
	if e := syscall.Statfs(os.TempDir(), &fs); e != nil || fs.Type != 0xef53 {
		t.Fatalf("expected ext4 tmp: %#x %v", fs.Type, e)
	}
	root := os.Getenv("MA4132_ROOT")
	path := filepath.Join(root, "ma4106", "manifest.json")
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var entries []ma4132Slice
	if e = json.Unmarshal(raw, &entries); e != nil {
		t.Fatal(e)
	}
	for _, family := range []string{"olmo", "pythia", "smol"} {
		t.Run(family, func(t *testing.T) {
			last := 0
			for _, r := range entries {
				if r.Family == family {
					last = max(last, r.Step)
				}
			}
			var selected []ma4132Slice
			for _, r := range entries {
				if r.Family == family && r.Step == last {
					selected = append(selected, r)
				}
			}
			if len(selected) != 3 {
				t.Fatal("not three actual roles")
			}
			sort.Slice(selected, func(i, j int) bool { return selected[i].Role < selected[j].Role })
			var sections [][]byte
			var oracle []byte
			w := 2
			if selected[0].Dtype == "F32" {
				w = 4
			}
			for _, r := range selected {
				p, e := os.ReadFile(filepath.Join(root, "ma4106", "data", r.File))
				sum := sha256.Sum256(p)
				if e != nil || r.Dtype != selected[0].Dtype || len(p) != r.Count || len(p)%w != 0 || hex.EncodeToString(sum[:]) != r.Sha256 {
					t.Fatal("fixture digest differs", r.File, e)
				}
				sections = append(sections, p)
				oracle = append(oracle, p...)
			}
			for _, window := range []int{16 << 10, 64 << 10, 256 << 10} {
				for _, arm := range []string{"current-style", "split-deflate", "split-huffman-only"} {
					file := filepath.Join(t.TempDir(), "frames.bin")
					logical, blocks, index := ma4132Write(t, file, sections, w, window, arm)
					f, e := os.Open(file)
					if e != nil {
						t.Fatal(e)
					}
					b, actualIndex := ma4132Open(t, f, len(oracle))
					if actualIndex != index {
						t.Fatal("reopened index size differs")
					}
					total := map[string]int{}
					for i := 0; i < 24; i++ {
						for _, n := range []int{4096, 128 << 10, 512 << 10} {
							lo := (i*97_531 + 371) % (len(oracle) - n + 1)
							got, c := ma4132Read(t, f, b, w, lo, n)
							if !bytes.Equal(got, oracle[lo:lo+n]) {
								t.Fatal("range differs", lo, n)
							}
							total[fmt.Sprint(n)] += c
						}
					}
					got, whole := ma4132Read(t, f, b, w, 0, len(oracle))
					if !bytes.Equal(got, oracle) {
						t.Fatal("whole differs")
					}
					// Edge-crossing tests at each section boundary are distinct from the spread batch.
					boundary := 0
					for _, raw := range sections[:len(sections)-1] {
						boundary += len(raw)
						got, _ := ma4132Read(t, f, b, w, boundary-17, 4096)
						if !bytes.Equal(got, oracle[boundary-17:boundary-17+4096]) {
							t.Fatal("section boundary differs")
						}
					}
					if e = f.Close(); e != nil {
						t.Fatal(e)
					}
					t.Logf("MA4132 frame family=%s width=%d arm=%s logical=%d ext4=%d index=%d read4k=%d read128k=%d read512k=%d whole=%d", family, window, arm, logical, blocks, index, total["4096"], total["131072"], total["524288"], whole)
				}
			}
			t.Logf("MA4132 exact: %s at three widths and three encoder arms", family)
		})
	}
}

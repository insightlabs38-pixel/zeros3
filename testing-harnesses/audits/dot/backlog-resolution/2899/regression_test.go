package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

const ransL2899 = uint32(1 << 23)

type ransTable2899 struct {
	freq, cum [256]uint16
	sym       [4096]byte
}
type ransRead2899 struct {
	raw []byte
	at  int
}

func (r *ransRead2899) get() (byte, error) {
	if r.at >= len(r.raw) {
		return 0, io.ErrUnexpectedEOF
	}
	x := r.raw[r.at]
	r.at++
	return x, nil
}
func (r *ransRead2899) symbols(fn func(byte) error) error {
	x, e := r.get()
	if e != nil {
		return e
	}
	run := 0
	var seen [256]bool
	for {
		if seen[x] {
			return fmt.Errorf("frequency duplicate")
		}
		seen[x] = true
		if e = fn(x); e != nil {
			return e
		}
		if run > 0 {
			if x == 255 {
				return fmt.Errorf("frequency run overflow")
			}
			x++
			run--
		} else if x < 255 && r.at < len(r.raw) && r.raw[r.at] == x+1 {
			x, e = r.get()
			if e != nil {
				return e
			}
			n, e := r.get()
			if e != nil {
				return e
			}
			run = int(n)
		} else {
			x, e = r.get()
			if e != nil {
				return e
			}
		}
		if x == 0 {
			return nil
		}
	}
}
func (r *ransRead2899) table(order byte) (*ransTable2899, error) {
	t := new(ransTable2899)
	e := r.symbols(func(s byte) error {
		v, e := r.get()
		if e != nil {
			return e
		}
		f := uint16(v)
		if v >= 128 {
			b, e := r.get()
			if e != nil {
				return e
			}
			f = uint16(v&127)<<8 | uint16(b)
		}
		if f == 0 && order == 1 {
			f = 4096
		}
		if f == 0 || f > 4096 {
			return fmt.Errorf("frequency range")
		}
		t.freq[s] = f
		return nil
	})
	if e != nil {
		return nil, e
	}
	n := 0
	for i, f := range t.freq {
		t.cum[i] = uint16(n)
		if n+int(f) > 4096 {
			return nil, fmt.Errorf("frequency sum")
		}
		for j := 0; j < int(f); j++ {
			t.sym[n+j] = byte(i)
		}
		n += int(f)
	}
	if n != 4095 && n != 4096 {
		return nil, fmt.Errorf("frequency total")
	}
	if n == 4095 {
		t.sym[n] = t.sym[n-1]
	}
	return t, nil
}

type ransRecipe2899 struct {
	order    byte
	prefix   []byte
	tables   [256]*ransTable2899
	terminal [4]uint32
}

func ransDecode2899(raw []byte, expected int) ([]byte, ransRecipe2899, error) {
	var rec ransRecipe2899
	if expected < 0 || len(raw) < 25 || raw[0] > 1 || uint64(binary.LittleEndian.Uint32(raw[1:5])) != uint64(len(raw)-9) || uint64(binary.LittleEndian.Uint32(raw[5:9])) != uint64(expected) {
		return nil, rec, fmt.Errorf("block identity")
	}
	rec.order = raw[0]
	r := &ransRead2899{raw, 9}
	var e error
	if rec.order == 0 {
		rec.tables[0], e = r.table(0)
	} else {
		e = r.symbols(func(s byte) error { t, e := r.table(1); rec.tables[s] = t; return e })
	}
	if e != nil {
		return nil, rec, e
	}
	if len(raw)-r.at < 16 {
		return nil, rec, io.ErrUnexpectedEOF
	}
	rec.prefix = bytes.Clone(raw[:r.at])
	var states [4]uint32
	var last [4]byte
	for i := range states {
		states[i] = binary.LittleEndian.Uint32(raw[r.at : r.at+4])
		r.at += 4
		if states[i] < ransL2899 || states[i] >= 1<<31 {
			return nil, rec, fmt.Errorf("state bound")
		}
	}
	out := make([]byte, expected)
	get := func(j, pos int) error {
		t := rec.tables[last[j]]
		if rec.order == 0 {
			t = rec.tables[0]
		}
		if t == nil {
			return fmt.Errorf("context missing")
		}
		x := states[j]
		res := x & 4095
		s := t.sym[res]
		f, c := uint32(t.freq[s]), uint32(t.cum[s])
		if f == 0 || res < c {
			return fmt.Errorf("symbol range")
		}
		xx := uint64(x>>12)*uint64(f) + uint64(res-c)
		if xx >= 1<<32 {
			return fmt.Errorf("state overflow")
		}
		x = uint32(xx)
		for x < ransL2899 {
			b, e := r.get()
			if e != nil {
				return e
			}
			x = x<<8 | uint32(b)
		}
		states[j], last[j], out[pos] = x, s, s
		return nil
	}
	q := expected / 4
	if rec.order == 0 {
		for i := range out {
			if e = get(i&3, i); e != nil {
				return nil, rec, e
			}
		}
	} else {
		for i := 0; i < q; i++ {
			for j := 0; j < 4; j++ {
				if e = get(j, i+j*q); e != nil {
					return nil, rec, e
				}
			}
		}
		for i := 4 * q; i < expected; i++ {
			if e = get(3, i); e != nil {
				return nil, rec, e
			}
		}
	}
	if r.at != len(raw) {
		return nil, rec, fmt.Errorf("unconsumed input")
	}
	rec.terminal = states
	return out, rec, nil
}
func ransReplay2899(p []byte, r ransRecipe2899) ([]byte, error) {
	if len(r.prefix) < 9 || uint64(binary.LittleEndian.Uint32(r.prefix[5:9])) != uint64(len(p)) {
		return nil, fmt.Errorf("decoded size")
	}
	states := r.terminal
	var emit []byte
	put := func(j, pos int, prev byte) error {
		t := r.tables[prev]
		if r.order == 0 {
			t = r.tables[0]
		}
		if t == nil {
			return fmt.Errorf("context missing")
		}
		sym := p[pos]
		f, c := uint32(t.freq[sym]), uint32(t.cum[sym])
		if f == 0 {
			return fmt.Errorf("symbol missing")
		}
		x := states[j]
		limit := ((ransL2899 >> 12) << 8) * f
		for x >= limit {
			emit = append(emit, byte(x))
			x >>= 8
		}
		xx := uint64(x/f)*4096 + uint64(x%f) + uint64(c)
		if xx >= 1<<32 {
			return fmt.Errorf("state overflow")
		}
		states[j] = uint32(xx)
		return nil
	}
	q := len(p) / 4
	if r.order == 0 {
		for i := len(p) - 1; i >= 0; i-- {
			if e := put(i&3, i, 0); e != nil {
				return nil, e
			}
		}
	} else {
		for i := len(p) - 1; i >= 4*q; i-- {
			var prev byte
			if i > 3*q {
				prev = p[i-1]
			}
			if e := put(3, i, prev); e != nil {
				return nil, e
			}
		}
		for i := q - 1; i >= 0; i-- {
			for j := 3; j >= 0; j-- {
				pos := i + j*q
				var prev byte
				if i > 0 {
					prev = p[pos-1]
				}
				if e := put(j, pos, prev); e != nil {
					return nil, e
				}
			}
		}
	}
	out := bytes.Clone(r.prefix)
	for _, x := range states {
		out = binary.LittleEndian.AppendUint32(out, x)
	}
	slices.Reverse(emit)
	out = append(out, emit...)
	if uint64(binary.LittleEndian.Uint32(out[1:5])) != uint64(len(out)-9) {
		return nil, fmt.Errorf("exact compressed extent")
	}
	return out, nil
}
func TestBacklogCRAMRANSExactTable2899(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Source                              string
		Method, Offset, Compressed, Decoded int
		OriginalSHA                         string `json:"original_sha"`
		PlainSHA                            string `json:"plain_sha"`
	}
	var ref struct{ Rows []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/2897/out/result.json")
	must(e)
	must(json.Unmarshal(b, &ref))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("rans"))
	files := map[string][]byte{}
	n, compressed, decoded, tables := 0, 0, 0, 0
	at := time.Now()
	for _, x := range ref.Rows {
		if x.Method != 4 {
			continue
		}
		if files[x.Source] == nil {
			raw, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cram2894", x.Source))
			must(e)
			files[x.Source] = raw
		}
		raw := files[x.Source][x.Offset : x.Offset+x.Compressed]
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != x.OriginalSHA {
			t.Fatal("actual pinned block")
		}
		// Store the true original compressed primitive and its exact decoded body
		// ordinary native CAS; native graph-format development is separate.
		entry, e := s.PutObject("rans", fmt.Sprintf("raw-%d", n), raw, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
		must(e)
		rd := s.newManifestReaderAt(m)
		got := make([]byte, len(raw))
		k, e := rd.ReadAt(got, 0)
		if e != nil && e != io.EOF {
			t.Fatal(e)
		}
		rd.close()
		if k != len(raw) || !bytes.Equal(got, raw) {
			t.Fatal("native exact source")
		}
		p, rec, e := ransDecode2899(got, x.Decoded)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(p)) != x.PlainSHA {
			t.Fatal("official decoded identity", x.Source, x.Offset)
		}
		for _, st := range rec.terminal {
			if st != ransL2899 {
				t.Fatal("producer terminal state", st)
			}
		}
		rebuilt, e := ransReplay2899(p, rec)
		must(e)
		if !bytes.Equal(rebuilt, raw) {
			t.Fatal("exact replay", x.Source, x.Offset)
		}
		_, e = s.PutObject("rans", fmt.Sprintf("decoded-%d", n), p, "application/octet-stream", nil)
		must(e)
		n++
		compressed += len(raw)
		decoded += len(p)
		tables += len(rec.prefix) - 9
	}
	if n != 20 || compressed != 48011 || tables != 1068 {
		t.Fatal("actual external scope", n, compressed, tables)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual native source/CAS independent Go rANS4x8 blocks=%d compressed=%d decoded=%d exact frequency bytes=%d all 4 states L, exact wire, wall=%s", n, compressed, decoded, tables, time.Since(at))
}

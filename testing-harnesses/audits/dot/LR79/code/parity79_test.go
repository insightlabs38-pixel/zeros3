package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

var lr79RowsPerPage = 128

const lr79ThinHeader = 12

type row79 struct {
	h               [32]byte
	off             int64
	stored, logical int
	code            byte
}
type bank79 struct {
	wire     []byte
	head     int
	body     int
	index    int
	anchor   [32]byte // treated as trusted/caller-held, charged in storage
	roots    []byte
	rootAuth [32]byte
}
type io79 struct {
	io.ReaderAt
	calls, bytes int64
}

func (r *io79) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(p, off)
	r.calls++
	r.bytes += int64(n)
	return n, e
}
func (b *bank79) append(c byte, raw, encoded []byte, thin bool, rows *[]row79) {
	row := row79{sha256.Sum256(raw), int64(len(b.wire)), len(encoded), len(raw), c}
	var hdr [12]byte
	binary.LittleEndian.PutUint32(hdr[:], uint32(len(encoded)))
	binary.LittleEndian.PutUint32(hdr[4:], uint32(len(raw)))
	hdr[8] = c
	b.wire = append(b.wire, hdr[:]...)
	if !thin {
		b.wire = append(b.wire, row.h[:]...)
	}
	b.wire = append(b.wire, encoded...)
	*rows = append(*rows, row)
}
func rowImage79(xs []row79) []byte {
	b := make([]byte, 0, len(xs)*52)
	for _, r := range xs {
		b = append(b, r.h[:]...)
		b = binary.LittleEndian.AppendUint64(b, uint64(r.off))
		b = binary.LittleEndian.AppendUint32(b, uint32(r.stored))
		b = binary.LittleEndian.AppendUint32(b, uint32(r.logical))
		b = append(b, r.code, 0, 0, 0)
	}
	return b
}
func (b *bank79) finish(rows []row79) {
	b.body = len(b.wire)
	x := rowImage79(rows)
	b.index = len(x)
	b.anchor = sha256.Sum256(x)
	for i := 0; i < len(x); i += lr79RowsPerPage * 52 {
		h := sha256.Sum256(x[i:min(len(x), i+lr79RowsPerPage*52)])
		b.roots = append(b.roots, h[:]...)
	}
	b.rootAuth = sha256.Sum256(b.roots)
	b.wire = append(b.wire, x...)
}
func unpack79(r *io79, row row79, thin bool) ([]byte, error) {
	head := 12
	if !thin {
		head += 32
	}
	v := make([]byte, head+row.stored)
	if _, e := r.ReadAt(v, row.off); e != nil {
		return nil, e
	}
	if binary.LittleEndian.Uint32(v) != uint32(row.stored) || binary.LittleEndian.Uint32(v[4:]) != uint32(row.logical) || v[8] != row.code {
		return nil, fmt.Errorf("geometry")
	}
	if !thin && [32]byte(v[12:44]) != row.h {
		return nil, fmt.Errorf("identity")
	}
	return decodePackPayload(row.code, v[head:], uint32(row.logical), row.h, nil)
}
func parseRow79(src []byte) row79 {
	return row79{[32]byte(src[:32]), int64(binary.LittleEndian.Uint64(src[32:])), int(binary.LittleEndian.Uint32(src[40:])), int(binary.LittleEndian.Uint32(src[44:])), src[48]}
}
func coldRows79(r *io79, b *bank79, ord int, paged bool, cached bool) (row79, error) {
	if !paged {
		x := make([]byte, b.index)
		if _, e := r.ReadAt(x, int64(b.body)); e != nil {
			return row79{}, e
		}
		if sha256.Sum256(x) != b.anchor {
			return row79{}, fmt.Errorf("index hash")
		}
		return parseRow79(x[ord*52:]), nil
	}
	// The root is itself hashed under an independent trusted anchor.
	// Root and 4 B/ordinal locator overhead are counted separately.
	root := b.roots
	if !cached {
		root = make([]byte, len(b.roots))
		if _, e := r.ReadAt(root, int64(b.body+b.index)); e != nil {
			return row79{}, e
		}
	}
	if sha256.Sum256(root) != b.rootAuth {
		return row79{}, fmt.Errorf("root hash")
	}
	page := ord / lr79RowsPerPage
	pos := page * lr79RowsPerPage * 52
	extent := min(lr79RowsPerPage*52, b.index-pos)
	x := make([]byte, extent)
	if _, e := r.ReadAt(x, int64(b.body+pos)); e != nil {
		return row79{}, e
	}
	if sha256.Sum256(x) != [32]byte(root[page*32:page*32+32]) {
		return row79{}, fmt.Errorf("page hash")
	}
	return parseRow79(x[(ord%lr79RowsPerPage)*52:]), nil
}
func rebuild79(raw []byte, b *bank79, thin bool, count int) ([]row79, int, error) {
	// Raw and independent DEFLATE only. No damaged record is trusted.
	// Every decoded recovery row must later match the independent index root.
	head := 12
	if !thin {
		head += 32
	}
	rs := make([]row79, 0, count)
	pos := b.head
	decoded := 0
	for pos < b.body {
		if pos+head > b.body {
			return nil, decoded, io.ErrUnexpectedEOF
		}
		v := raw[pos : pos+head]
		n, z, c := int(binary.LittleEndian.Uint32(v)), int(binary.LittleEndian.Uint32(v[4:])), v[8]
		if n < 0 || z < 1 || z > 4096 || n > b.body-pos-head {
			return nil, decoded, fmt.Errorf("extent")
		}
		x := raw[pos+head : pos+head+n]
		var h [32]byte
		if thin {
			switch c {
			case packCodecRaw:
				if len(x) != z {
					return nil, decoded, fmt.Errorf("raw length")
				}
				h = sha256.Sum256(x)
			case packCodecDeflate:
				dst := make([]byte, z)
				if e := inflateExact(dst, x, nil); e != nil {
					return nil, decoded, e
				}
				h = sha256.Sum256(dst)
			default:
				return nil, decoded, fmt.Errorf("not independent")
			}
			decoded += z
		} else {
			h = [32]byte(v[12:44])
		}
		rs = append(rs, row79{h, int64(pos), n, z, c})
		pos += head + n
	}
	if len(rs) != count || sha256.Sum256(rowImage79(rs)) != b.anchor {
		return nil, decoded, fmt.Errorf("not original index")
	}
	return rs, decoded, nil
}
func TestLR79Projection(t *testing.T) {
	if n, e := strconv.Atoi(os.Getenv("LR79_PAGE_ROWS")); e == nil && n >= 16 && n <= 512 {
		lr79RowsPerPage = n
	}
	fs := os.Getenv("LR79_INPUTS")
	if fs == "" {
		t.Skip("set LR79_INPUTS")
	}
	for _, f := range strings.Split(fs, ":") {
		src, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{64, 256, 768, 4096} {
			t.Run(fmt.Sprintf("%s/%d", filepath.Base(f), size), func(t *testing.T) {
				// Projection excludes full engine framing fixed costs shared by both lanes.
				full, thin := bank79{wire: make([]byte, 16), head: 16}, bank79{wire: make([]byte, 16), head: 16}
				c := newPackCompressor()
				f0, e := os.CreateTemp(t.TempDir(), "original-*.pack")
				if e != nil {
					t.Fatal(e)
				}
				pb := &packBuilder{f: f0, path: f0.Name(), w: newPackWriter(f0), off: packHeaderSize}
				var ph [packHeaderSize]byte
				putPackHeader(ph[:])
				pb.w.Write(ph[:])
				var a, b []row79
				bodies := make([][]byte, 0, 512)
				seen := map[[32]byte]bool{}
				for i := range 512 {
					off := (i*98317 + i*i*13) % (len(src) - size + 1)
					v := src[off : off+size]
					h := sha256.Sum256(v)
					if seen[h] {
						continue
					}
					seen[h] = true
					out, k := c.encodeIndependent(v)
					pb.addEncoded(h, len(v), out, k)
					full.append(k, v, out, false, &a)
					thin.append(k, v, out, true, &b)
					bodies = append(bodies, v)
				}
				n := len(a)
				if n == 0 {
					t.Fatal("empty sample")
				}
				full.finish(a)
				thin.finish(b)
				parity79(t, filepath.Base(f), size, &thin, len(b))
				f0path, _, e := pb.Finish()
				if e != nil {
					t.Fatal(e)
				}
				info, rr, e := verifyPackFile(f0path)
				if e != nil || len(rr) != n {
					t.Fatalf("native: %v", e)
				}
				st, e := os.Stat(f0path)
				if e != nil {
					t.Fatal(e)
				}
				fmt.Printf("NATIVE79\t%s\t%d\t%d\t%d\t%d\n", filepath.Base(f), size, n, info.size, st.Sys().(*syscall.Stat_t).Blocks*512)

				dir := t.TempDir()
				for _, c := range []struct {
					label               string
					bank                *bank79
					rows                []row79
					thin, paged, cached bool
				}{{"full", &full, a, false, false, false}, {"thin", &thin, b, true, false, false}, {"paged", &thin, b, true, true, false}, {"cachedroot", &thin, b, true, true, true}} {
					x := c.bank.wire
					total := len(x) + 32
					if c.paged {
						x = append(bytes.Clone(x), c.bank.roots...)
						total += len(c.bank.roots) + 4*n
					}
					p := filepath.Join(dir, c.label)
					if e := os.WriteFile(p, x, 0600); e != nil {
						t.Fatal(e)
					}
					file, e := os.OpenFile(p, os.O_RDWR, 0600)
					if e != nil {
						t.Fatal(e)
					}
					if e := file.Sync(); e != nil {
						t.Fatal(e)
					}
					st, e := file.Stat()
					if e != nil {
						t.Fatal(e)
					}
					blocks := st.Sys().(*syscall.Stat_t).Blocks * 512
					whole := &io79{ReaderAt: file}
					for i, r := range c.rows {
						got, e := unpack79(whole, r, c.thin)
						if e != nil || !bytes.Equal(got, bodies[i]) {
							t.Fatalf("restore %d: %v", i, e)
						}
					}
					warm, cold := &io79{ReaderAt: file}, &io79{ReaderAt: file}
					for i := range 64 {
						j := (i*97 + 17) % n
						w, e := unpack79(warm, c.rows[j], c.thin)
						if e != nil || !bytes.Equal(w, bodies[j]) {
							t.Fatal("warm", e)
						}
						row, e := coldRows79(cold, c.bank, j, c.paged, c.cached)
						if e != nil || row != c.rows[j] {
							t.Fatal("cold row", e)
						}
						v, e := unpack79(cold, row, c.thin)
						if e != nil || !bytes.Equal(v, bodies[j]) {
							t.Fatal("cold", e)
						}
					}
					t0 := time.Now()
					rebuilt, d, e := rebuild79(x, c.bank, c.thin, n)
					recovery := time.Since(t0).Nanoseconds()
					if e != nil || len(rebuilt) != n {
						t.Fatal("rebuild", e)
					}
					if e = file.Close(); e != nil {
						t.Fatal(e)
					}
					fmt.Printf("PAGED79\t%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", filepath.Base(f), size, lr79RowsPerPage, c.label, n, total, blocks, warm.calls, warm.bytes, cold.calls, cold.bytes, d, recovery)
				}
			})
		}
	}
}

func parity79(t *testing.T, name string, width int, b *bank79, records int) {
	t.Helper()
	// An in-memory trusted page-root table remains available. This control
	// prices one parity page per eight identity pages, never payload parity.
	const stripe = 8
	per := lr79RowsPerPage * 52
	pages := (b.index + per - 1) / per
	stripes := (pages + stripe - 1) / stripe
	parity := make([]byte, stripes*per)
	idx := b.wire[b.body : b.body+b.index]
	for page := 0; page < pages; page++ {
		u := idx[page*per : min(len(idx), (page+1)*per)]
		v := parity[(page/stripe)*per:]
		for i, x := range u {
			v[i] ^= x
		}
	}
	fd, e := os.CreateTemp(t.TempDir(), "parity79-*.bin")
	if e != nil {
		t.Fatal(e)
	}
	defer fd.Close()
	if _, e = fd.Write(idx); e != nil {
		t.Fatal(e)
	}
	if _, e = fd.Write(parity); e != nil {
		t.Fatal(e)
	}
	r := &io79{ReaderAt: fd}
	maxCalls, maxBytes := int64(0), int64(0)
	for lost := 0; lost < pages; lost++ {
		c0, b0 := r.calls, r.bytes
		g := lost / stripe
		out := make([]byte, per)
		if _, e = r.ReadAt(out, int64(b.index+g*per)); e != nil {
			t.Fatal(e)
		}
		for i := g * stripe; i < min(pages, (g+1)*stripe); i++ {
			if i == lost {
				continue
			}
			v := make([]byte, min(per, b.index-i*per))
			if _, e = r.ReadAt(v, int64(i*per)); e != nil {
				t.Fatal(e)
			}
			if sha256.Sum256(v) != [32]byte(b.roots[i*32:i*32+32]) {
				t.Fatal("sibling hash")
			}
			for j, x := range v {
				out[j] ^= x
			}
		}
		out = out[:min(per, b.index-lost*per)]
		original := idx[lost*per : lost*per+len(out)]
		if sha256.Sum256(out) != [32]byte(b.roots[lost*32:lost*32+32]) || !bytes.Equal(out, original) {
			t.Fatal("one-page reconstruction")
		}
		maxCalls, maxBytes = max(maxCalls, r.calls-c0), max(maxBytes, r.bytes-b0)
	}
	total := len(b.wire) + len(b.roots) + 4*records + 32 + len(parity)
	fmt.Printf("PARITY79\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", name, width, lr79RowsPerPage, pages, len(parity), total, maxCalls, maxBytes)
}

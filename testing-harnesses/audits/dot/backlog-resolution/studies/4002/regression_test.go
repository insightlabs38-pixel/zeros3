package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type orcChunk4002 struct{ p, q, l, h int }

func orcDecode4002(b []byte, kind uint64, block int) ([]byte, []orcChunk4002, error) {
	if kind == 0 {
		return b, []orcChunk4002{{0, len(b), 0, len(b)}}, nil
	}
	var out []byte
	var geo []orcChunk4002
	pos := 0
	for pos < len(b) {
		start := pos
		if len(b)-pos < 3 {
			return nil, nil, io.ErrUnexpectedEOF
		}
		h := uint32(b[pos]) | uint32(b[pos+1])<<8 | uint32(b[pos+2])<<16
		pos += 3
		n := int(h >> 1)
		if n <= 0 || n > len(b)-pos {
			return nil, nil, fmt.Errorf("chunk")
		}
		p := b[pos : pos+n]
		pos += n
		if h&1 == 0 {
			if kind == 1 {
				src := bytes.NewReader(p)
				rd := flate.NewReader(src)
				q, e := io.ReadAll(io.LimitReader(rd, int64(block)+1))
				ce := rd.Close()
				if e != nil || ce != nil || src.Len() != 0 {
					return nil, nil, fmt.Errorf("flate framing")
				}
				p = q
			} else if kind == 5 {
				var e error
				p, e = pqUnzstdCheck(p, block, nil, true)
				if e != nil {
					return nil, nil, e
				}
			} else {
				return nil, nil, fmt.Errorf("codec")
			}
		}
		if len(p) > block {
			return nil, nil, fmt.Errorf("chunk output")
		}
		geo = append(geo, orcChunk4002{start, pos, len(out), len(out) + len(p)})
		out = append(out, p...)
	}
	return out, geo, nil
}
func orcByteRLE4002(raw []byte) ([]byte, error) {
	var out []byte
	for p := 0; p < len(raw); {
		h := raw[p]
		p++
		if h < 128 {
			if p >= len(raw) {
				return nil, io.ErrUnexpectedEOF
			}
			for range int(h) + 3 {
				out = append(out, raw[p])
			}
			p++
		} else {
			n := 256 - int(h)
			if n > len(raw)-p {
				return nil, io.ErrUnexpectedEOF
			}
			out = append(out, raw[p:p+n]...)
			p += n
		}
	}
	return out, nil
}
func orcOffset4002(p []uint64, kind uint64, geo []orcChunk4002, total, physical int) (int, int, error) {
	if len(p) == 0 {
		return 0, 0, io.ErrUnexpectedEOF
	}
	if kind == 0 {
		if p[0] > uint64(total) {
			return 0, 0, fmt.Errorf("raw offset")
		}
		return int(p[0]), 1, nil
	}
	if len(p) < 2 {
		return 0, 0, io.ErrUnexpectedEOF
	}
	if p[0] == uint64(physical) && p[1] == 0 {
		return total, 2, nil
	}
	for _, g := range geo {
		if p[0] == uint64(g.p) && p[1] <= uint64(g.h-g.l) {
			return g.l + int(p[1]), 2, nil
		}
	}
	return 0, 0, fmt.Errorf("compressed offset")
}
func orcPositions4002(b []byte) ([][]uint64, error) {
	var rows [][]uint64
	e := pbEach(b, func(f pbField) error {
		if f.num != 1 {
			return nil
		}
		if f.typ != 2 {
			return fmt.Errorf("entry")
		}
		var p []uint64
		e := pbEach(f.data, func(x pbField) error {
			if x.num != 1 {
				return nil
			}
			if x.typ == 0 {
				p = append(p, x.v)
				return nil
			}
			if x.typ != 2 {
				return fmt.Errorf("position")
			}
			raw := x.data
			for len(raw) > 0 {
				v, n := binary.Uvarint(raw)
				if n <= 0 {
					return fmt.Errorf("position varint")
				}
				p = append(p, v)
				raw = raw[n:]
			}
			return nil
		})
		if e != nil {
			return e
		}
		rows = append(rows, p)
		return nil
	})
	return rows, e
}
func TestBacklogNativeORCFloatSeek4002(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var r struct {
		Files []struct {
			StripeTarget     int
			Codec            string
			SHA              string
			Compression      uint64
			CompressionBlock int
			Stripes          []struct {
				Rows    int
				Streams [][]json.RawMessage
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3996/out/result.json")
	must(e)
	must(json.Unmarshal(b, &r))
	var witness struct {
		Files []struct {
			File, SHA       string
			Groups, NonNull int
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4002/out/witness.json")
	must(e)
	must(json.Unmarshal(b, &witness))
	for fi, f := range r.Files {
		name := fmt.Sprintf("%d-%s.orc", f.StripeTarget, f.Codec)
		raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4002_INPUT"), name))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != f.SHA {
			t.Fatal("source")
		}
		h := sha256.New()
		groups, values, checks := 0, 0, 0
		for j, st := range f.Stripes {
			type stream struct {
				b        []byte
				g        []orcChunk4002
				physical int
				exists   bool
			}
			streams := map[[2]int]stream{}
			for _, a := range st.Streams {
				var v [4]int
				for i := range v {
					must(json.Unmarshal(a[i], &v[i]))
				}
				if v[2] < 0 || v[3] < 0 || v[2] > len(raw) || v[3] > len(raw)-v[2] {
					t.Fatal("span")
				}
				b, g, e := orcDecode4002(raw[v[2]:v[2]+v[3]], f.Compression, f.CompressionBlock)
				must(e)
				var sha string
				must(json.Unmarshal(a[6], &sha))
				if fmt.Sprintf("%x", sha256.Sum256(b)) != sha {
					t.Fatal("stream SHA")
				}
				streams[[2]int{v[0], v[1]}] = stream{b, g, v[3], true}
			}
			for c := 1; c <= 8; c++ {
				p, d, idx := streams[[2]int{0, c}], streams[[2]int{1, c}], streams[[2]int{6, c}]
				if !idx.exists {
					t.Fatal("index")
				}
				// Independently exact bit width from plain source schema: first six float64, final two float32.
				width := 8
				if c >= 7 {
					width = 4
				}
				valid := make([]bool, st.Rows)
				if p.exists {
					pb, e := orcByteRLE4002(p.b)
					must(e)
					if len(pb)*8 < st.Rows || len(pb)*8-st.Rows >= 8 {
						t.Fatal("presence size")
					}
					for i := range valid {
						valid[i] = pb[i/8]&(1<<uint(7-i%8)) != 0
					}
				} else {
					for i := range valid {
						valid[i] = true
					}
				}
				pre := make([]int, st.Rows+1)
				for i, v := range valid {
					pre[i+1] = pre[i]
					if v {
						pre[i+1]++
					}
				}
				if len(d.b) != pre[len(pre)-1]*width {
					t.Fatal("value length")
				}
				rows, e := orcPositions4002(idx.b)
				must(e)
				if len(rows) != (st.Rows+4095)/4096 {
					t.Fatal("groups")
				}
				for g, pos := range rows {
					lo, hi := g*4096, min((g+1)*4096, st.Rows)
					at := 0
					if p.exists {
						off, n, e := orcOffset4002(pos, f.Compression, p.g, len(p.b), p.physical)
						must(e)
						at += n
						if len(pos) < at+2 || pos[at+1] >= 8 {
							t.Fatal("RLE position")
						}
						tail, e := orcByteRLE4002(p.b[off:])
						must(e)
						skip := int(pos[at])*8 + int(pos[at+1])
						at += 2
						if skip < 0 || skip+hi-lo > len(tail)*8 {
							t.Fatal("presence seek")
						}
						for i := lo; i < hi; i++ {
							k := skip + i - lo
							if (tail[k/8]&(1<<uint(7-k%8)) != 0) != valid[i] {
								t.Fatal("presence position")
							}
						}
					}
					off := 0
					if d.exists {
						var n int
						off, n, e = orcOffset4002(pos[at:], f.Compression, d.g, len(d.b), d.physical)
						must(e)
						at += n
					}
					if at != len(pos) || off != pre[lo]*width {
						t.Fatal("float seek")
					}
					var header []byte
					for _, v := range []int{j, c, g, lo, hi - lo} {
						header = binary.LittleEndian.AppendUint64(header, uint64(v))
					}
					h.Write(header)
					for i := lo; i < hi; i++ {
						if valid[i] {
							h.Write([]byte{1})
							h.Write(d.b[pre[i]*width : pre[i+1]*width])
							values++
						} else {
							h.Write([]byte{0})
						}
					}
					groups++
					checks += len(pos)
				}
			}
		}
		want := witness.Files[fi]
		if want.File != name || want.Groups != groups || want.NonNull != values || want.SHA != fmt.Sprintf("%x", h.Sum(nil)) {
			t.Fatal("independent original value/null witness", name, groups, values, fmt.Sprintf("%x", h.Sum(nil)), want)
		}
		t.Logf("actual %s groups=%d values=%d positions=%d exact witness", name, groups, values, checks)
	}
}

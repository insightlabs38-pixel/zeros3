package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

type gitPhysicalSpan2054 struct {
	off, n  int64
	id      [32]byte
	literal []byte
}

func gitPhysicalLayout2054(c *repCall) ([]gitPhysicalSpan2054, int64, error) {
	meta, pieces, e := gitTable(c)
	if e != nil {
		return nil, 0, e
	}
	m := &repGTmreader{b: meta}
	if m.byte() != repGTmetaMagic {
		return nil, 0, repGTcorrupt("recipe magic")
	}
	a := repGTAlgo(m.byte())
	if a != repGTSHA1 && a != repGTSHA256 {
		return nil, 0, repGTcorrupt("recipe algo")
	}
	ver, n := m.uv(3), m.uv(1<<32)
	if m.err != nil {
		return nil, 0, m.err
	}
	if ver < 2 || n > uint64(len(pieces)) {
		return nil, 0, repGTcorrupt("recipe version/count")
	}
	var hdr [12]byte
	copy(hdr[:], "PACK")
	binary.BigEndian.PutUint32(hdr[4:], uint32(ver))
	binary.BigEndian.PutUint32(hdr[8:], uint32(n))
	out := []gitPhysicalSpan2054{{off: 0, n: 12, literal: hdr[:]}}
	off := int64(12)
	offsets := make([]int64, 0, n)
	pi := 0
	for i := uint64(0); i < n; i++ {
		b := m.byte()
		kind, mode, zcode := b&7, int(b>>3)&1, (b>>4)&7
		if zcode == 7 {
			_ = m.take(2)
		} else if zcode >= 4 {
			return nil, 0, repGTcorrupt("zlib header code")
		}
		var base []byte
		switch kind {
		case 1, 2, 3, 4:
		case repGTofsDelta:
			d := m.uv(i)
			if d == 0 || d > i || m.err != nil {
				return nil, 0, repGTcorrupt("OFS distance")
			}
			base = repGTencodeOfs(nil, uint64(off-offsets[i-d]))
		case repGTrefDelta:
			base = append([]byte(nil), m.take(a.Size())...)
		default:
			return nil, 0, repGTcorrupt("entry kind")
		}
		if mode != repGTModeZ {
			return nil, 0, repGTErrUnsupported
		}
		size := int64(m.uv(1 << 40))
		nz := int(m.uv(1 << 20))
		if m.err != nil {
			return nil, 0, m.err
		}
		if nz == 0 || nz > len(pieces)-pi {
			return nil, 0, repGTcorrupt("recipe pieces exhausted")
		}
		eh := append(repGTencodeEntryHeader(nil, kind, size), base...)
		if int64(len(eh)) > c.Rep.Size-off {
			return nil, 0, repGTcorrupt("header size")
		}
		offsets = append(offsets, off)
		out = append(out, gitPhysicalSpan2054{off: off, n: int64(len(eh)), literal: eh})
		off += int64(len(eh))
		var total int64
		for _, pc := range pieces[pi : pi+nz] {
			if pc.size < 0 || pc.size > 64<<20-total || pc.size > c.Rep.Size-off {
				return nil, 0, repGTcorrupt("compressed entry size")
			}
			out = append(out, gitPhysicalSpan2054{off: off, n: pc.size, id: pc.sha})
			off += pc.size
			total += pc.size
		}
		pi += nz
	}
	if m.err != nil {
		return nil, 0, m.err
	}
	if pi != len(pieces) || m.pos != len(m.b) || off != c.Rep.Size-int64(a.Size()) {
		return nil, 0, repGTcorrupt("complete pre-checksum geometry")
	}
	return out, off, nil
}
func gitRangeReference2054(c *repCall, off, n int64, w io.Writer) error {
	spans, end, e := gitPhysicalLayout2054(c)
	if e != nil {
		return e
	}
	if off < 0 || n < 0 || off > end || n > end-off {
		return repGTErrUnsupported
	}
	for _, q := range spans {
		lo, hi := max(off, q.off), min(off+n, q.off+q.n)
		if lo >= hi {
			continue
		}
		b := q.literal
		if b == nil {
			b, e = c.getExact(q.id, q.n)
			if e != nil {
				return e
			}
		}
		if int64(len(b)) != q.n {
			return repGTcorrupt("exact span length")
		}
		if _, e = w.Write(b[lo-q.off : hi-q.off]); e != nil {
			return e
		}
	}
	return nil
}
func TestBacklogActualGitPhysicalRange2054(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		Mode, File, SHA256 string
		Bytes, Objects     int
		DeltaObjects       int `json:"delta_objects"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2054/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m) != 2 {
		t.Fatal("two actual native Git producer configurations")
	}
	for _, x := range m {
		t.Run(x.Mode, func(t *testing.T) {
			raw, e := os.ReadFile(x.File)
			must(e)
			sha := sha256.Sum256(raw)
			if len(raw) != x.Bytes || fmt.Sprintf("%x", sha) != x.SHA256 || x.Objects != 565 {
				t.Fatal("actual Git input")
			}
			p, e := repGTParsePackAt(bytes.NewReader(raw), int64(len(raw)), repGTSHA256, repGitLimits())
			must(e)
			_, e = p.Resolve()
			must(e)
			delta := 0
			for _, q := range p.Entries {
				if q.Kind == repGTofsDelta || q.Kind == repGTrefDelta {
					delta++
				}
			}
			if delta != x.DeltaObjects {
				t.Fatal("actual Git delta count")
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			builder := s.newRepBuilder(int64(len(raw)), nil, nil)
			defer builder.close()
			rep, e := builder.encodeGit(bytes.NewReader(raw), int64(len(raw)))
			must(e)
			id, e := builder.finishRep(rep)
			must(e)
			must(builder.flush())
			must(builder.proof(id, int64(len(raw)), sha))
			// Native whole reconstruction control through independent fresh physical source.
			source := s.newRepSource(builder.descs, nil)
			env := &repEnv{Src: source, Limits: repProdLimits}
			var full bytes.Buffer
			n, sum, e := env.reconstruct(id, &full)
			must(e)
			source.close()
			if n != int64(len(raw)) || sum != sha || !bytes.Equal(full.Bytes(), raw) {
				t.Fatal("complete native exact proof")
			}
			t.Logf("actual mode=%s objects=%d delta=%d pack=%d whole-physical-decoded=%d whole-records=%d", x.Mode, x.Objects, delta, len(raw), source.stats.LogicalBytes, source.stats.Chunks)
			for _, shape := range []string{"cold", "warm"} {
				var shared *storeRepSource
				if shape == "warm" {
					shared = s.newRepSource(builder.descs, nil)
				}
				var fetched, records int64
				var noNative bool
				for i := 0; i < 64; i++ {
					src := shared
					if src == nil {
						src = s.newRepSource(builder.descs, nil)
					}
					en := &repEnv{Src: src, Limits: repProdLimits}
					call, e := en.open(id)
					must(e)
					off := int64(i*104729+17) % int64(len(raw)-sha256Size2054-4096)
					if i == 0 {
						off = 0
					}
					if i == 1 {
						off = 8
					}
					if i == 2 {
						off = int64(len(raw) - sha256Size2054 - 4096)
					}
					if i == 0 {
						native, e := repRangeReader(call, off, 4096)
						must(e)
						noNative = native == nil
					}
					var out bytes.Buffer
					must(gitRangeReference2054(call, off, 4096, &out))
					if !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
						t.Fatal("actual exact original PACK range")
					}
					if shared == nil {
						src.close()
						fetched += src.stats.LogicalBytes
						records += src.stats.Chunks
					}
				}
				if shared != nil {
					shared.close()
					fetched = shared.stats.LogicalBytes
					records = shared.stats.Chunks
				}
				t.Logf("actual mode=%s shape=%s native-direct-range-absent=%t requests=64 logical-output=%d fetched-decoded=%d records=%d", x.Mode, shape, noNative, 64*4096, fetched, records)
			}
			src := s.newRepSource(builder.descs, nil)
			env = &repEnv{Src: src, Limits: repProdLimits}
			c, e := env.open(id)
			must(e)
			if e := gitRangeReference2054(c, int64(len(raw)-1), 1, io.Discard); e == nil {
				t.Fatal("checksum must not be reconstructed without full proof")
			}
			src.close()
		})
	}
}

const sha256Size2054 = 32

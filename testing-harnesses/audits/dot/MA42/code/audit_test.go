package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var ma42Names = []string{"tiny", "tiny256", "delta", "big", "authentic"}

type ma42Meter struct {
	b                   []byte
	calls, asked, bytes int64
}

func (r *ma42Meter) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	r.asked += int64(len(p))
	n, e := bytes.NewReader(r.b).ReadAt(p, off)
	r.bytes += int64(n)
	return n, e
}

type ma42CAS map[[32]byte][]byte

func (m ma42CAS) Size(id [32]byte) (int64, error) {
	b, ok := m[id]
	if !ok {
		return 0, fmt.Errorf("missing %x", id[:6])
	}
	return int64(len(b)), nil
}
func (m ma42CAS) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	return bytes.NewReader(m[id]).ReadAt(p, off)
}
func (m ma42CAS) store(b []byte) [32]byte {
	s := sha256.Sum256(b)
	m[s] = b
	return s
}

func ma42Fixture(t testing.TB, name string) (pack, idx []byte, a repGTAlgo) {
	t.Helper()
	from := os.Getenv("MA42_FIXTURES")
	if from == "" {
		t.Fatal("set MA42_FIXTURES")
	}
	var e error
	pack, e = os.ReadFile(filepath.Join(from, name+".pack"))
	if e != nil {
		t.Fatal(e)
	}
	idx, e = os.ReadFile(filepath.Join(from, name+".idx"))
	if e != nil {
		t.Fatal(e)
	}
	a = repGTSHA1
	if name == "tiny256" {
		a = repGTSHA256
	}
	return
}

// Construct the existing exact ModeZ representation table. Independent Git
// validates the fixture first; no test path relaxes engine content validation.
func ma42Replay(raw []byte, p *repGTPack, w io.Writer) *repCall {
	return ma42ReplayLayout(raw, p, w, false)
}

func ma42ReplayLayout(raw []byte, p *repGTPack, w io.Writer, split bool) *repCall {
	m := make(ma42CAS)
	meta := []byte{repGTmetaMagic, byte(p.Algo)}
	meta = binary.AppendUvarint(meta, uint64(p.Version))
	meta = binary.AppendUvarint(meta, uint64(len(p.Entries)))
	parts := 1
	if split {
		parts = 2
	}
	pieces := binary.AppendUvarint(nil, uint64(len(p.Entries)*parts))
	for i, e := range p.Entries {
		z := raw[e.ZOff:e.ZEnd]
		code, explicit := repGTzhdrCode(z[:2])
		meta = append(meta, e.Kind|byte(repGTModeZ)<<3|code<<4)
		if explicit {
			meta = append(meta, z[:2]...)
		}
		if e.Kind == repGTofsDelta {
			meta = binary.AppendUvarint(meta, uint64(i-e.Base))
		}
		if e.Kind == repGTrefDelta {
			meta = append(meta, e.BaseRef...)
		}
		meta = binary.AppendUvarint(meta, uint64(e.Size))
		meta = binary.AppendUvarint(meta, uint64(parts))
		chunks := [][]byte{z}
		if split {
			chunks = [][]byte{z[:2], z[2:]}
		}
		for _, chunk := range chunks {
			id := m.store(chunk)
			pieces = append(pieces, id[:]...)
			pieces = binary.AppendUvarint(pieces, uint64(len(chunk)))
		}
	}
	table := binary.AppendUvarint(nil, uint64(len(meta)))
	table = append(table, meta...)
	table = append(table, pieces...)
	id := m.store(table)
	rep := &repObject{Kind: repKindGit, Size: int64(len(raw)), Members: []repMember{{Role: repStored, SHA: id, Size: int64(len(table))}}}
	return &repCall{Rep: rep, W: w, env: &repEnv{Src: m, Limits: repProdLimits}, declared: map[[32]byte]int64{id: int64(len(table))}}
}

func TestMA42Exact(t *testing.T) {
	for _, name := range ma42Names {
		t.Run(name, func(t *testing.T) {
			raw, index, a := ma42Fixture(t, name)
			r := &ma42Meter{b: raw}
			ir := &ma42Meter{b: index}
			p, e := repGTParsePackAt(r, int64(len(raw)), a, repGitLimits())
			if e != nil {
				t.Fatal(e)
			}
			reads, seen := r.calls, r.bytes
			st, e := p.Resolve()
			if e != nil {
				t.Fatal(e)
			}
			x, e := repGTParseIdxAt(ir, int64(len(index)), a, repGitLimits())
			if e != nil {
				t.Fatal(e)
			}
			indexReads, indexBytes := ir.calls, ir.bytes
			if e = x.CheckAgainstPack(p); e != nil {
				t.Fatal(e)
			}
			if st.Full+st.Delta != len(p.Entries) {
				t.Fatal("resolve counts")
			}
			h := sha256.New()
			for _, z := range p.Entries {
				fmt.Fprintf(h, "%x:%d:%d:%08x:%d:%d:%d\n", z.ID, z.Off, z.End, z.CRC, z.Base, z.RSize, z.Depth)
			}
			var out bytes.Buffer
			if e = (gitDecoder{}).Decode(ma42Replay(raw, p, &out)); e != nil || !bytes.Equal(out.Bytes(), raw) {
				t.Fatalf("exact Git wire: %v", e)
			}
			t.Logf("MA42 %s entries=%d full=%d delta=%d depth=%d parseCalls=%d parseBytes=%d resolveCalls=%d resolveBytes=%d indexCalls=%d indexBytes=%d pack=%d idx=%d tape=%x wire=%x", name, len(p.Entries), st.Full, st.Delta, st.MaxDepth, reads, seen, r.calls-reads, r.bytes-seen, indexReads, indexBytes, len(raw), len(index), h.Sum(nil), sha256.Sum256(out.Bytes()))
		})
	}
}

func BenchmarkMA42(b *testing.B) {
	for _, name := range ma42Names {
		b.Run(name, func(b *testing.B) {
			raw, index, a := ma42Fixture(b, name)
			p, e := repGTParsePackAt(bytes.NewReader(raw), int64(len(raw)), a, repGitLimits())
			if e != nil {
				b.Fatal(e)
			}
			if _, e := p.Resolve(); e != nil {
				b.Fatal(e)
			}
			replay := ma42Replay(raw, p, io.Discard)
			b.Run("pack", func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(raw)))
				for b.Loop() {
					if _, e := repGTParsePackAt(bytes.NewReader(raw), int64(len(raw)), a, repGitLimits()); e != nil {
						b.Fatal(e)
					}
				}
			})
			b.Run("resolve", func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(raw)))
				for b.Loop() {
					if _, e := p.Resolve(); e != nil {
						b.Fatal(e)
					}
				}
			})
			b.Run("index", func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(index)))
				for b.Loop() {
					if _, e := repGTParseIdxAt(bytes.NewReader(index), int64(len(index)), a, repGitLimits()); e != nil {
						b.Fatal(e)
					}
				}
			})
			b.Run("replay", func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(raw)))
				for b.Loop() {
					if e := (gitDecoder{}).Decode(replay); e != nil {
						b.Fatal(e)
					}
				}
			})
		})
	}
}

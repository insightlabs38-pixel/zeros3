package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Explicit exact probability-table projection: no padding/unsafe layout,
// deterministic order, model state and repeat distances reset when no window.
func visit157(p *lzrcProbs, fn func(*uint16)) {
	row := func(v []uint16) {
		for i := range v {
			fn(&v[i])
		}
	}
	for _, s := range [][]uint16{p.isMatch[:], p.isRep[:], p.isRepG0[:], p.isRepG1[:], p.isRepG2[:], p.isRep0Long[:], p.lit[:], p.special[:], p.align[:]} {
		row(s)
	}
	for i := range p.slot {
		row(p.slot[i][:])
	}
	for _, l := range []*lzrcLenProbs{&p.mlen, &p.rlen} {
		fn(&l.choice)
		fn(&l.choice2)
		for i := range l.low {
			row(l.low[i][:])
			row(l.mid[i][:])
		}
		row(l.high[:])
	}
}
func entropy157Snapshot(t *testing.T, m *lzrcModel) (*lzrcModel, int) {
	t.Helper()
	var raw []byte
	visit157(&m.p, func(v *uint16) { raw = binary.AppendVarint(raw, int64(*v)-int64(rcProbInit)) })
	z := xdDeflate(raw, flate.BestCompression)
	buf, e := xdInflate(z, int64(len(raw)))
	if e != nil || !bytes.Equal(buf, raw) {
		t.Fatal("model snapshot replay", e)
	}
	out := new(lzrcModel)
	out.reset()
	visit157(&out.p, func(v *uint16) {
		delta, n := binary.Varint(buf)
		if n <= 0 || delta+int64(rcProbInit) <= 0 || delta+int64(rcProbInit) >= 1<<16 {
			t.Fatal("probability snapshot")
		}
		*v = uint16(delta + int64(rcProbInit))
		buf = buf[n:]
	})
	if len(buf) != 0 || out.p != m.p {
		t.Fatal("exact probability projection")
	}
	return out, len(z)
}
func entropy157Blocks(t *testing.T, data []byte) [][]byte {
	t.Helper()
	var rows [][]byte
	for off := 0; off+(64<<10) <= len(data) && len(rows) < 48; off += 64 << 10 {
		rows = append(rows, data[off:off+(64<<10)])
	}
	if len(rows) < 16 {
		t.Fatalf("real block count %d", len(rows))
	}
	return rows
}
func TestBacklogEntropy157(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, v := range []struct{ name, path string }{
		{"source", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"},
		{"cldr-crd", "ingest84/corpus/real-cldr-crd-concat"},
		{"elf", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"},
	} {
		t.Run(v.name, func(t *testing.T) {
			data, e := os.ReadFile(filepath.Join(root, v.path))
			if e != nil {
				t.Fatal(e)
			}
			rows := entropy157Blocks(t, data)
			var train, held [][]byte
			for i, p := range rows {
				if i%3 == 0 {
					train = append(train, p)
				} else {
					held = append(held, p)
				}
			}
			var batch []compactCandidate
			known := map[[32]byte][]byte{}
			unique := held[:0]
			for _, p := range held {
				h := sha256.Sum256(p)
				if known[h] != nil {
					continue
				}
				known[h] = p
				unique = append(unique, p)
				batch = append(batch, compactCandidate{sum: h, size: int64(len(p))})
			}
			held = unique
			current := selectNativeDict(batch, func(h [32]byte) ([]byte, error) { return known[h], nil }, nativeDictMaxBytes)
			type arm struct {
				name  string
				dict  []byte
				model *lzrcModel
				extra int
			}
			arms := []arm{{name: "reset"}}
			if current != nil {
				arms = append(arms, arm{"native-selected", current.data, current.model, 2*len(current.stream) + 2*packRecordBytes + len(nativeDictCopyMagic)})
			}
			for _, n := range []int{32 << 10, 128 << 10, 512 << 10} {
				if n > len(train)*(64<<10) {
					continue
				}
				start, cpu := time.Now(), heat93CPU()
				dict := coverPackDict(train, n)
				d := newNativeDict(dict, batch)
				if d == nil {
					t.Logf("train=%d no compressed train stream", n)
					continue
				}
				modelOnly, snapshot := entropy157Snapshot(t, d.model)
				if n == 32<<10 {
					arms = append(arms, arm{"window-only-32k", d.data, nil, 2*len(d.stream) + 2*packRecordBytes + len(nativeDictCopyMagic)})
					arms = append(arms, arm{"window+model-32k", d.data, d.model, 2*len(d.stream) + 2*packRecordBytes + len(nativeDictCopyMagic)})
				}
				name := "model-only-" + fmtSize157(n)
				arms = append(arms, arm{name, nil, modelOnly, 2*snapshot + 2*packRecordBytes})
				t.Logf("train=%d actual=%d stream=%d snapshot=%d train_wall=%s train_cpu=%s", n, len(d.data), len(d.stream), snapshot, time.Since(start), heat93CPU()-cpu)
			}
			if len(arms) < 4 {
				t.Logf("only %d actual candidates: incompressible training controls withheld", len(arms))
			}
			for _, a := range arms {
				enc := newLZRCEncoder()
				enc.setDict(a.dict, a.model)
				var payload, raw, compressed int
				start := time.Now()
				cpu := heat93CPU()
				out := make([][]byte, len(held))
				for i, p := range held {
					raw += len(p)
					if z, ok := enc.encodeBlock(nil, p, len(p)-1); ok {
						out[i] = z
						payload += len(z)
						compressed++
					} else {
						payload += len(p)
					}
				}
				encWall, encCPU := time.Since(start), heat93CPU()-cpu
				start, cpu = time.Now(), heat93CPU()
				for i, z := range out {
					if z == nil {
						continue
					}
					p := held[i]
					win := make([]byte, len(a.dict)+len(p))
					copy(win, a.dict)
					var m lzrcModel
					if a.model == nil {
						m.reset()
					} else {
						m = *a.model
					}
					if e = lzrcDecode(win, len(a.dict), z, &m); e != nil || !bytes.Equal(win[len(a.dict):], p) {
						t.Fatal("exact actual block", a.name, i, e)
					}
				}
				t.Logf("mode=%s logical=%d payload=%d extra_two_copies=%d total=%d compressed=%d/%d encode_wall=%s encode_cpu=%s decode_wall=%s decode_cpu=%s", a.name, raw, payload, a.extra, payload+a.extra, compressed, len(held), encWall, encCPU, time.Since(start), heat93CPU()-cpu)
			}
		})
	}
}
func fmtSize157(n int) string {
	switch n {
	case 32 << 10:
		return "32k"
	case 128 << 10:
		return "128k"
	case 512 << 10:
		return "512k"
	default:
		return "other"
	}
}

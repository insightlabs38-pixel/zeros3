package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type frame5302 struct {
	rawHash, wireHash [32]byte
	rawSize           int
	wire              []byte
}
type report5302 struct {
	Label                                                       string
	Frames, NewFrames, ReusedFrames                             int
	PlainBytes, EncodedBytes, NewPlain, ReusedPlain, ReusedWire int64
	BaselineNS, ReuseNS                                         int64
	EncodedSHA                                                  string
}

func encode5302(raw []byte, old map[[32]byte]frame5302) ([]byte, map[[32]byte]frame5302, report5302, error) {
	var out bytes.Buffer
	table := []byte{}
	next := map[[32]byte]frame5302{}
	r := report5302{PlainBytes: int64(len(raw))}
	for off := 0; off < len(raw); {
		end := min(len(raw), off+cdcMaxChunkSize)
		cut := findCDCBoundary(raw[off:end])
		if cut <= 0 {
			return nil, nil, r, fmt.Errorf("invalid cut")
		}
		b := raw[off : off+cut]
		h := sha256.Sum256(b)
		var wire []byte
		if prior, ok := old[h]; ok {
			if prior.rawHash != h || prior.rawSize != len(b) || sha256.Sum256(prior.wire) != prior.wireHash {
				return nil, nil, r, fmt.Errorf("old frame receipt mismatch")
			}
			wire = prior.wire
			r.ReusedFrames++
			r.ReusedPlain += int64(len(b))
			r.ReusedWire += int64(len(wire))
		} else {
			wire = arrayZstd(b, true)
			r.NewFrames++
			r.NewPlain += int64(len(b))
		}
		dec, e := pqUnzstdCheck(wire, len(b), nil, true)
		if e != nil || !bytes.Equal(dec, b) {
			return nil, nil, r, fmt.Errorf("exact frame verification: %v", e)
		}
		wh := sha256.Sum256(wire)
		next[h] = frame5302{h, wh, len(b), wire}
		if _, e = out.Write(wire); e != nil {
			return nil, nil, r, e
		}
		sum := repZSnewXXH64()
		sum.write(b)
		table = binary.LittleEndian.AppendUint32(table, uint32(len(wire)))
		table = binary.LittleEndian.AppendUint32(table, uint32(len(b)))
		table = binary.LittleEndian.AppendUint32(table, uint32(sum.sum()))
		r.Frames++
		off += cut
	}
	footer := binary.LittleEndian.AppendUint32(nil, uint32(r.Frames))
	footer = append(footer, 128)
	footer = binary.LittleEndian.AppendUint32(footer, 0x8f92eab1)
	header := binary.LittleEndian.AppendUint32(nil, 0x184d2a5e)
	header = binary.LittleEndian.AppendUint32(header, uint32(len(table)+len(footer)))
	for _, b := range [][]byte{header, table, footer} {
		if _, e := out.Write(b); e != nil {
			return nil, nil, r, e
		}
	}
	wire := out.Bytes()
	r.EncodedBytes = int64(len(wire))
	r.EncodedSHA = fmt.Sprintf("%x", sha256.Sum256(wire))
	return wire, next, r, nil
}
func TestNativeFrameReuse5302(t *testing.T) {
	source := os.Getenv("ZS_SOURCE5288")
	out := os.Getenv("ZS_OUTPUT5288")
	var rows []report5302
	for _, fam := range []string{"owner", "photo"} {
		var old map[[32]byte]frame5302
		for v := 0; v < 3; v++ {
			label := fmt.Sprintf("%s-r%d", fam, v)
			raw, e := os.ReadFile(filepath.Join(source, label+".raw"))
			if e != nil {
				t.Fatal(e)
			}
			start := time.Now()
			base, _, br, e := encode5302(raw, nil)
			if e != nil {
				t.Fatal(e)
			}
			baseNS := time.Since(start)
			start = time.Now()
			wire, next, r, e := encode5302(raw, old)
			if e != nil {
				t.Fatal(e)
			}
			reuseNS := time.Since(start)
			if !bytes.Equal(base, wire) || br.EncodedSHA != r.EncodedSHA || r.NewPlain+r.ReusedPlain != int64(len(raw)) || r.NewFrames+r.ReusedFrames != r.Frames {
				t.Fatal("reuse target not exact")
			}
			if v > 0 && r.ReusedFrames == 0 {
				t.Fatal("nonvacuous reuse")
			}
			r.Label = label
			r.BaselineNS = int64(baseNS)
			r.ReuseNS = int64(reuseNS)
			rows = append(rows, r)
			old = next
			if e = os.WriteFile(filepath.Join(out, label+"-reuse.zst"), wire, 0600); e != nil {
				t.Fatal(e)
			}
			t.Logf("%s frames=%d reused=%d new=%d plain reuse=%d/%d compressed reuse=%d base=%s reuse=%s", label, r.Frames, r.ReusedFrames, r.NewFrames, r.ReusedPlain, r.PlainBytes, r.ReusedWire, baseNS, reuseNS)
		}
	}
	if len(rows) != 6 {
		t.Fatal("source count")
	}
	b, e := json.MarshalIndent(rows, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, "reuse.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}

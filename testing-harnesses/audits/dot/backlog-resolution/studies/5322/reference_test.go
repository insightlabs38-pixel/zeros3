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
	"sort"
	"testing"
	"time"
)

type frame5322 struct {
	RawSHA, EncodedSHA   [32]byte
	Off                  int64
	RawSize, EncodedSize int
}
type report5322 struct {
	Label                                          string
	Frames, NewFrames, ReusedFrames                int
	Plain, Encoded, OldRead, NewPlain, ReusedPlain int64
	InventoryBytes                                 int
	EncodedSHA                                     string
	BaselineNS, ReuseNS                            []int64
	BaselineMedian, ReuseMedian                    int64
}

func enc5322(raw []byte, prior io.ReaderAt, inventory map[[32]byte]frame5322) ([]byte, map[[32]byte]frame5322, report5322, error) {
	var out bytes.Buffer
	table := []byte{}
	next := map[[32]byte]frame5322{}
	r := report5322{Plain: int64(len(raw))}
	for off := 0; off < len(raw); {
		k := findCDCBoundary(raw[off:min(len(raw), off+cdcMaxChunkSize)])
		if k <= 0 {
			return nil, nil, r, fmt.Errorf("boundary")
		}
		b := raw[off : off+k]
		h := sha256.Sum256(b)
		var wire []byte
		if p, ok := inventory[h]; ok {
			if prior == nil || p.RawSHA != h || p.RawSize != len(b) || p.EncodedSize <= 0 || p.EncodedSize > len(b)*2+1024 {
				return nil, nil, r, fmt.Errorf("inventory record")
			}
			wire = make([]byte, p.EncodedSize)
			n, e := prior.ReadAt(wire, p.Off)
			if e != nil || n != len(wire) || sha256.Sum256(wire) != p.EncodedSHA {
				return nil, nil, r, fmt.Errorf("old frame receipt")
			}
			r.ReusedFrames++
			r.ReusedPlain += int64(len(b))
			r.OldRead += int64(n)
		} else {
			wire = arrayZstd(b, true)
			r.NewFrames++
			r.NewPlain += int64(len(b))
		}
		plain, e := pqUnzstdCheck(wire, len(b), nil, true)
		if e != nil || !bytes.Equal(plain, b) {
			return nil, nil, r, fmt.Errorf("decoded frame mismatch %v", e)
		}
		if _, ok := next[h]; !ok {
			next[h] = frame5322{h, sha256.Sum256(wire), int64(out.Len()), len(b), len(wire)}
		}
		out.Write(wire)
		sum := repZSnewXXH64()
		sum.write(b)
		table = binary.LittleEndian.AppendUint32(table, uint32(len(wire)))
		table = binary.LittleEndian.AppendUint32(table, uint32(len(b)))
		table = binary.LittleEndian.AppendUint32(table, uint32(sum.sum()))
		r.Frames++
		off += k
	}
	footer := binary.LittleEndian.AppendUint32(nil, uint32(r.Frames))
	footer = append(footer, 128)
	footer = binary.LittleEndian.AppendUint32(footer, 0x8f92eab1)
	header := binary.LittleEndian.AppendUint32(nil, 0x184d2a5e)
	header = binary.LittleEndian.AppendUint32(header, uint32(len(table)+len(footer)))
	out.Write(header)
	out.Write(table)
	out.Write(footer)
	b := out.Bytes()
	r.Encoded = int64(len(b))
	r.InventoryBytes = len(next) * 80
	r.EncodedSHA = fmt.Sprintf("%x", sha256.Sum256(b))
	return b, next, r, nil
}
func TestNativeFileFrameReuse5322(t *testing.T) {
	source := os.Getenv("ZS_SOURCE5288")
	out := os.Getenv("ZS_OUTPUT5288")
	var rows []report5322
	for _, fam := range []string{"owner", "photo"} {
		var old *os.File
		var inventory map[[32]byte]frame5322
		for v := 0; v < 3; v++ {
			label := fmt.Sprintf("%s-r%d", fam, v)
			raw, e := os.ReadFile(filepath.Join(source, label+".raw"))
			if e != nil {
				t.Fatal(e)
			}
			var expected []byte
			var next map[[32]byte]frame5322
			var info report5322
			var at, bt []int64
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 2; j++ {
					reuse := (rep+j)%2 == 1
					var r io.ReaderAt
					var inv map[[32]byte]frame5322
					if reuse && old != nil {
						r = old
						inv = inventory
					}
					start := time.Now()
					wire, m, q, e := enc5322(raw, r, inv)
					ns := time.Since(start).Nanoseconds()
					if e != nil {
						t.Fatal(label, e)
					}
					if expected == nil {
						expected = wire
					} else if !bytes.Equal(expected, wire) {
						t.Fatal("whole archive differing")
					}
					if reuse {
						next = m
						info = q
						bt = append(bt, ns)
					} else {
						at = append(at, ns)
					}
				}
			}
			info.Label = label
			info.BaselineNS = at
			info.ReuseNS = bt
			as, bs := append([]int64(nil), at...), append([]int64(nil), bt...)
			sort.Slice(as, func(i, j int) bool { return as[i] < as[j] })
			sort.Slice(bs, func(i, j int) bool { return bs[i] < bs[j] })
			info.BaselineMedian = (as[1] + as[2]) / 2
			info.ReuseMedian = (bs[1] + bs[2]) / 2
			if v > 0 && info.ReusedFrames == 0 {
				t.Fatal("no reuse")
			}
			if old != nil {
				old.Close()
			}
			p := filepath.Join(out, label+"-file-reuse.zst")
			if e = os.WriteFile(p, expected, 0600); e != nil {
				t.Fatal(e)
			}
			old, e = os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			inventory = next
			rows = append(rows, info)
			t.Logf("%s frames=%d reused=%d raw_reuse=%d old_read=%d inv=%d baseline=%.2fms reuse=%.2fms", label, info.Frames, info.ReusedFrames, info.ReusedPlain, info.OldRead, info.InventoryBytes, float64(info.BaselineMedian)/1e6, float64(info.ReuseMedian)/1e6)
		}
		if old != nil {
			old.Close()
		}
	}
	b, e := json.MarshalIndent(rows, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, "reuse.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}

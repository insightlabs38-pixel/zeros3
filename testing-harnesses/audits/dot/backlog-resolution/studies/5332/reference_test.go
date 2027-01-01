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

type frame5332 struct {
	RawSHA, EncodedSHA   [32]byte
	Off                  int64
	RawSize, EncodedSize int
	Checksum             uint32
}
type report5332 struct {
	Label                                          string
	Frames, NewFrames, ReusedFrames                int
	Plain, Encoded, OldRead, NewPlain, ReusedPlain int64
	InventoryBytes                                 int
	EncodedSHA                                     string
	BaselineNS, ReuseNS                            []int64
	BaselineMedian, ReuseMedian                    int64
	ProofNS                                        []int64
	ProofMedian                                    int64
}

func enc5332(raw []byte, prior io.ReaderAt, inventory map[[32]byte]frame5332, trusted bool) ([]byte, map[[32]byte]frame5332, report5332, error) {
	var out bytes.Buffer
	table := []byte{}
	next := map[[32]byte]frame5332{}
	r := report5332{Plain: int64(len(raw))}
	for off := 0; off < len(raw); {
		k := findCDCBoundary(raw[off:min(len(raw), off+cdcMaxChunkSize)])
		if k <= 0 {
			return nil, nil, r, fmt.Errorf("boundary")
		}
		b := raw[off : off+k]
		h := sha256.Sum256(b)
		var wire []byte
		var wireSHA [32]byte
		var checksum uint32
		p, reused := inventory[h]
		if reused {
			if prior == nil || p.RawSHA != h || p.RawSize != len(b) || p.EncodedSize <= 0 || p.EncodedSize > len(b)*2+1024 {
				return nil, nil, r, fmt.Errorf("inventory record")
			}
			wire = make([]byte, p.EncodedSize)
			n, e := prior.ReadAt(wire, p.Off)
			wireSHA = sha256.Sum256(wire)
			if e != nil || n != len(wire) || wireSHA != p.EncodedSHA {
				return nil, nil, r, fmt.Errorf("old frame receipt")
			}
			r.ReusedFrames++
			r.ReusedPlain += int64(len(b))
			r.OldRead += int64(n)
		} else {
			wire = arrayZstd(b, true)
			wireSHA = sha256.Sum256(wire)
			r.NewFrames++
			r.NewPlain += int64(len(b))
		}
		if !trusted || !reused {
			plain, e := pqUnzstdCheck(wire, len(b), nil, true)
			if e != nil || !bytes.Equal(plain, b) {
				return nil, nil, r, fmt.Errorf("decoded frame mismatch %v", e)
			}
			sum := repZSnewXXH64()
			sum.write(b)
			checksum = uint32(sum.sum())
			if reused && checksum != p.Checksum {
				return nil, nil, r, fmt.Errorf("prior checksum receipt")
			}
		} else {
			checksum = p.Checksum
		}
		if _, ok := next[h]; !ok {
			next[h] = frame5332{h, wireSHA, int64(out.Len()), len(b), len(wire), checksum}
		}
		out.Write(wire)
		table = binary.LittleEndian.AppendUint32(table, uint32(len(wire)))
		table = binary.LittleEndian.AppendUint32(table, uint32(len(b)))
		table = binary.LittleEndian.AppendUint32(table, checksum)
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
	r.InventoryBytes = len(next) * 84
	r.EncodedSHA = fmt.Sprintf("%x", sha256.Sum256(b))
	return b, next, r, nil
}
func TestNativeTrustedFrameReuse5332(t *testing.T) {
	source := os.Getenv("ZS_SOURCE5288")
	out := os.Getenv("ZS_OUTPUT5288")
	var rows []report5332
	for _, fam := range []string{"owner", "photo"} {
		var old *os.File
		var inventory map[[32]byte]frame5332
		for v := 0; v < 3; v++ {
			label := fmt.Sprintf("%s-r%d", fam, v)
			raw, e := os.ReadFile(filepath.Join(source, label+".raw"))
			if e != nil {
				t.Fatal(e)
			}
			var expected []byte
			var next map[[32]byte]frame5332
			var info report5332
			var at, bt, ct []int64
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 3; j++ {
					arm := (rep + j) % 3
					if rep%2 == 1 {
						arm = (rep + 2 - j) % 3
					}
					reuse := arm != 0
					trusted := arm == 2
					var r io.ReaderAt
					var inv map[[32]byte]frame5332
					if reuse && old != nil {
						r = old
						inv = inventory
					}
					start := time.Now()
					wire, m, q, e := enc5332(raw, r, inv, trusted)
					ns := time.Since(start).Nanoseconds()
					if e != nil {
						t.Fatal(label, e)
					}
					if expected == nil {
						expected = wire
					} else if !bytes.Equal(expected, wire) {
						t.Fatal("whole archive differing")
					}
					if arm == 0 {
						at = append(at, ns)
						next = m /* fully decoded new receipt */
					} else if arm == 1 {
						info = q
						bt = append(bt, ns)
					} else {
						ct = append(ct, ns)
					}
				}
			}
			info.Label = label
			info.BaselineNS = at
			info.ReuseNS = bt
			info.ProofNS = ct
			median := func(a []int64) int64 {
				x := append([]int64(nil), a...)
				sort.Slice(x, func(i, j int) bool { return x[i] < x[j] })
				return (x[2] + x[3]) / 2
			}
			info.BaselineMedian = median(at)
			info.ReuseMedian = median(bt)
			info.ProofMedian = median(ct)
			if v > 0 && info.ReusedFrames == 0 {
				t.Fatal("no reuse")
			}
			if old != nil {
				// An actual reused frame must reject corrupted bytes before trusted proof can omit its decode.
				oldWire, e := os.ReadFile(old.Name())
				if e != nil {
					t.Fatal(e)
				}
				found := false
				for off := 0; off < len(raw); {
					n := findCDCBoundary(raw[off:min(len(raw), off+cdcMaxChunkSize)])
					h := sha256.Sum256(raw[off : off+n])
					off += n
					if f, ok := inventory[h]; ok {
						if cut := f.Off + int64(f.EncodedSize) - 1; cut < 0 || cut >= int64(len(oldWire)) {
							t.Fatal("bad control extent")
						} else if _, _, _, e = enc5332(raw, bytes.NewReader(oldWire[:cut]), inventory, true); e == nil {
							t.Fatal("truncation accepted")
						}
						oldWire[f.Off] ^= 1
						found = true
						break
					}
				}
				if !found {
					t.Fatal("missing control frame")
				}
				if _, _, _, e = enc5332(raw, bytes.NewReader(oldWire), inventory, true); e == nil {
					t.Fatal("corruption accepted")
				}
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
			t.Logf("%s frames=%d reused=%d raw_reuse=%d old_read=%d inv=%d baseline=%.2fms reuse=%.2fms trusted=%.2fms", label, info.Frames, info.ReusedFrames, info.ReusedPlain, info.OldRead, info.InventoryBytes, float64(info.BaselineMedian)/1e6, float64(info.ReuseMedian)/1e6, float64(info.ProofMedian)/1e6)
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

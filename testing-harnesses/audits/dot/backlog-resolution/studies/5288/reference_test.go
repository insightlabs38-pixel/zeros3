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
	"testing"
	"time"
)

type nativeSeekFrame5288 struct {
	Compressed, Decoded int
	SHA                 string
}
type nativeSeekReport5288 struct {
	Label, Mode, Path, PlainSHA, EncodedSHA string
	PlainBytes, EncodedBytes, TableBytes    int64
	Frames                                  []nativeSeekFrame5288
	ElapsedNS                               int64
	ReusedBytes, NewDistinctPlusTable       int64
}

func nativeSeekEncode5288(in io.Reader, out io.Writer, cdc bool) ([]nativeSeekFrame5288, int, int64, string, error) {
	cap := cdcTargetChunkSize
	if cdc {
		cap = cdcMaxChunkSize
	}
	buf := make([]byte, cap)
	n := 0
	final := false
	table := []byte{}
	var rows []nativeSeekFrame5288
	var written int64
	h := sha256.New()
	emit := func(b []byte) error {
		k, e := out.Write(b)
		written += int64(k)
		if e != nil {
			return e
		}
		if k != len(b) {
			return io.ErrShortWrite
		}
		h.Write(b)
		return nil
	}
	for {
		if !final && n < cap {
			k, e := io.ReadFull(in, buf[n:])
			n += k
			if e == io.EOF || e == io.ErrUnexpectedEOF {
				final = true
			} else if e != nil {
				return nil, 0, written, "", e
			}
		}
		if n == 0 {
			if final {
				break
			}
			continue
		}
		cut := n
		if cdc {
			cut = findCDCBoundary(buf[:n])
		}
		raw := buf[:cut]
		wire := arrayZstd(raw, true)
		decoded, e := pqUnzstdCheck(wire, len(raw), nil, true)
		if e != nil || !bytes.Equal(raw, decoded) {
			return nil, 0, written, "", fmt.Errorf("native frame exact: %v", e)
		}
		if e = emit(wire); e != nil {
			return nil, 0, written, "", e
		}
		sum := repZSnewXXH64()
		sum.write(raw)
		table = binary.LittleEndian.AppendUint32(table, uint32(len(wire)))
		table = binary.LittleEndian.AppendUint32(table, uint32(len(raw)))
		table = binary.LittleEndian.AppendUint32(table, uint32(sum.sum()))
		rows = append(rows, nativeSeekFrame5288{len(wire), len(raw), fmt.Sprintf("%x", sha256.Sum256(wire))})
		copy(buf, buf[cut:n])
		n -= cut
	}
	footer := binary.LittleEndian.AppendUint32(nil, uint32(len(rows)))
	footer = append(footer, 128)
	footer = binary.LittleEndian.AppendUint32(footer, 0x8f92eab1)
	header := binary.LittleEndian.AppendUint32(nil, 0x184d2a5e)
	header = binary.LittleEndian.AppendUint32(header, uint32(len(table)+len(footer)))
	for _, b := range [][]byte{header, table, footer} {
		if e := emit(b); e != nil {
			return nil, 0, written, "", e
		}
	}
	return rows, len(header) + len(table) + len(footer), written, fmt.Sprintf("%x", h.Sum(nil)), nil
}
func TestNativeSeekableWriter5288(t *testing.T) {
	sources := os.Getenv("ZS_SOURCE5288")
	out := os.Getenv("ZS_OUTPUT5288")
	var rec []nativeSeekReport5288
	for _, family := range []string{"owner", "photo"} {
		for _, mode := range []string{"fixed", "cdc"} {
			prior := map[string]int{}
			for v := 0; v < 3; v++ {
				label := fmt.Sprintf("%s-r%d", family, v)
				source := filepath.Join(sources, label+".raw")
				raw, e := os.ReadFile(source)
				if e != nil {
					t.Fatal(e)
				}
				dest := filepath.Join(out, label+"-"+mode+".zst")
				f, e := os.Create(dest)
				if e != nil {
					t.Fatal(e)
				}
				start := time.Now()
				rows, table, n, sha, e := nativeSeekEncode5288(bytes.NewReader(raw), f, mode == "cdc")
				elapsed := time.Since(start)
				ce := f.Close()
				if e != nil || ce != nil {
					t.Fatal(e, ce)
				}
				next := map[string]int{}
				new := map[string]int{}
				var reused int64
				for _, r := range rows {
					next[r.SHA] = r.Compressed
					if prior[r.SHA] == r.Compressed {
						reused += int64(r.Compressed)
					} else {
						new[r.SHA] = r.Compressed
					}
				}
				prior = next
				inc := int64(table)
				for _, v := range new {
					inc += int64(v)
				}
				rec = append(rec, nativeSeekReport5288{label, mode, dest, fmt.Sprintf("%x", sha256.Sum256(raw)), sha, int64(len(raw)), n, int64(table), rows, int64(elapsed), reused, inc})
				t.Logf("%s %s raw=%d compressed=%d frames=%d new+table=%d elapsed=%s", label, mode, len(raw), n, len(rows), inc, elapsed)
			}
		}
	}
	if len(rec) != 12 {
		t.Fatal(len(rec))
	}
	b, e := json.MarshalIndent(rec, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, "native.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}

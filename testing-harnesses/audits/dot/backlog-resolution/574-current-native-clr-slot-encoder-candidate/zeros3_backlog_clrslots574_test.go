package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func clr574cpu() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}

type clr574read struct {
	*bytes.Reader
	calls, n int64
}

func (r *clr574read) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.Reader.ReadAt(b, off)
	r.calls++
	r.n += int64(n)
	return n, e
}
func TestBacklogCLRSlots574(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_574_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.dll"))
	if e != nil || len(files) < 5 {
		t.Fatal("need five genuine managed assemblies", e)
	}
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			raw, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
			if e != nil {
				t.Fatal(e)
			}
			runners := []func(*repCLFile, *repCLclrSource, []repCLSlot) ([]repCLSlot, error){repCLcompactTableSlotsAtOracle574, repCLcompactTableSlotsAt}
			var golden []repCLSlot
			var gr, gb int64
			// Native per-field read sequence retained, with an exact sorted slot oracle and physical source call/byte parity.
			for round := 0; round < 4; round++ {
				for j := 0; j < 2; j++ {
					i := (j + round) % 2
					r := &clr574read{Reader: bytes.NewReader(raw)}
					d := &repCLclrSource{r: r, size: int64(len(raw)), lo: -1}
					capn := 0
					for k, tb := range f.Tables {
						for _, cd := range repCLschema[k] {
							if cd.K != repCLKConst {
								capn += int(tb.Rows)
							}
						}
					}
					dst := make([]repCLSlot, 0, capn)
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					cpu, start := clr574cpu(), time.Now()
					slots, e := runners[i](f, d, dst)
					wall := time.Since(start)
					cpu = clr574cpu() - cpu
					runtime.ReadMemStats(&m1)
					if e != nil || d.err != nil {
						t.Fatal(e, d.err)
					}
					if golden == nil {
						golden = append([]repCLSlot(nil), slots...)
						gr, gb = r.calls, r.n
					}
					if !slices.Equal(golden, slots) || gr != r.calls || gb != r.n {
						t.Fatal("slot or source read mismatch")
					}
					t.Logf("slots round=%d arm=%d rows=%d source_calls=%d source_bytes=%d allocation=%d cpu=%s wall=%s", round, i, len(slots), r.calls, r.n, m1.TotalAlloc-m0.TotalAlloc, cpu, wall)
				}
			}
			// Nonempty caller prefix retains stock stable-sort behavior and identical read sequence.
			prefix := repCLSlot{Off: golden[len(golden)/2].Off, Row: 0}
			r0 := &clr574read{Reader: bytes.NewReader(raw)}
			r1 := &clr574read{Reader: bytes.NewReader(raw)}
			d0 := &repCLclrSource{r: r0, size: int64(len(raw)), lo: -1}
			d1 := &repCLclrSource{r: r1, size: int64(len(raw)), lo: -1}
			a0, a1 := make([]repCLSlot, 1, len(golden)+1), make([]repCLSlot, 1, len(golden)+1)
			a0[0], a1[0] = prefix, prefix
			v0, e0 := repCLcompactTableSlotsAtOracle574(f, d0, a0)
			v1, e1 := repCLcompactTableSlotsAt(f, d1, a1)
			if e0 != nil || e1 != nil || !slices.Equal(v0, v1) || r0.calls != r1.calls || r0.n != r1.n {
				t.Fatal("nonempty prefix fallback differs", e0, e1)
			}
			var meta0, stream0 []byte
			var lengths0 []int
			for round := 0; round < 1; round++ {
				for j := 0; j < 2; j++ {
					i := (j + round) % 2
					r := &clr574read{Reader: bytes.NewReader(raw)}
					var out bytes.Buffer
					var lens []int
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					cpu, start := clr574cpu(), time.Now()
					rep, e := repCLEncodeAt(f, r, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { lens = append(lens, len(b)); _, e := out.Write(b); return e }})
					wall := time.Since(start)
					cpu = clr574cpu() - cpu
					runtime.ReadMemStats(&m1)
					if e != nil {
						t.Fatal(e)
					}
					if meta0 == nil {
						t.Logf("GOLDEN name=%s meta=%x stream=%x", filepath.Base(p), sha256.Sum256(rep.Meta), sha256.Sum256(out.Bytes()))
						meta0 = append([]byte(nil), rep.Meta...)
						stream0 = append([]byte(nil), out.Bytes()...)
						lengths0 = append([]int(nil), lens...)
					}
					if !bytes.Equal(meta0, rep.Meta) || !bytes.Equal(stream0, out.Bytes()) || !slices.Equal(lengths0, lens) {
						t.Fatal("native canonical stream changed")
					}
					at := []int{0}
					for _, n := range lens {
						at = append(at, at[len(at)-1]+n)
					}
					back, e := repCLDecodeFrom(rep.Meta, len(lens), func(i int) ([]byte, error) { return out.Bytes()[at[i]:at[i+1]:at[i+1]], nil })
					if e != nil || !bytes.Equal(raw, back) {
						t.Fatal("native whole roundtrip", e)
					}
					// Hash component lengths as part of the exact output receipt.
					geom := []byte{}
					for _, n := range lens {
						geom = binary.AppendUvarint(geom, uint64(n))
					}
					t.Logf("native round=%d arm=%d raw=%d stream=%d meta=%d geomSHA=%x originalSHA=%x source_calls=%d source_bytes=%d allocation=%d cpu=%s wall=%s", round, i, len(raw), out.Len(), len(rep.Meta), sha256.Sum256(geom), sha256.Sum256(back), r.calls, r.n, m1.TotalAlloc-m0.TotalAlloc, cpu, wall)
				}
			}

		})
	}
}

func repCLcompactTableSlotsAtOracle574(f *repCLFile, d *repCLclrSource, dst []repCLSlot) ([]repCLSlot, error) {
	count := 0
	for t, tb := range f.Tables {
		for _, cd := range repCLschema[t] {
			if cd.K != repCLKConst {
				if uint64(tb.Rows) > uint64((2<<20)-count) {
					return nil, repCLlimit("table slot metadata")
				}
				count += int(tb.Rows)
			}
		}
	}
	if cap(dst)-len(dst) < count {
		return nil, repCLlimit("slot capacity")
	}
	out := dst
	for t := 0; t < repCLNumTables; t++ {
		tb := &f.Tables[t]
		if tb.Rows == 0 {
			continue
		}
		for c, cd := range repCLschema[t] {
			if cd.K == repCLKConst {
				continue
			}
			cl := tb.Cols[c]
			s := repCLSlot{Len: uint8(cl.W), Table: uint8(t), Col: uint8(c), Self: -1, Stream: repCLcolStream(t, cd)}
			switch cd.K {
			case repCLKStr:
				s.Sp = repCLSpStr
			case repCLKGuid:
				s.Sp = repCLSpGuid
			case repCLKBlob:
				s.Sp = repCLSpBlob
			case repCLKTable:
				if t == repCLTNestedClass {
					s.Sp, s.Stream = repCLSpLayout, repCLStL
					s.Lay = repCLLNestedA
					if c == 1 {
						s.Lay = repCLLNestedB
					}
				} else {
					s.Sp, s.Set = repCLSpRow, uint8(cd.T)
				}
			case repCLKCoded:
				s.Sp, s.Set = repCLSpRow, uint8(repCLSetCoded0+cd.T)
				if t == repCLTTypeRef || t == repCLTExportedType {
					s.Self = int8(t)
				}
			case repCLKList:
				s.Sp, s.Stream, s.Lay = repCLSpLayout, repCLStL, repCLLList
			case repCLKRVA:
				s.Sp, s.Stream = repCLSpLayout, repCLStL
				switch t {
				case repCLTMethodDef:
					s.Lay = repCLLRVA
				case repCLTFieldRVA:
					s.Lay = repCLLFieldRVA
				default:
					s.Lay = repCLLResOff
				}
			}
			for r := uint32(1); r <= tb.Rows; r++ {
				x := s
				x.Row = r
				x.Off = tb.Off + int64(r-1)*int64(tb.RowSize) + int64(cl.Off)
				if cl.W == 2 {
					x.Val = uint32(uint16(d.col(f, t, r, c)))
				} else {
					x.Val = d.col(f, t, r, c)
				}
				out = append(out, x)
			}
		}
	}
	repCLsortSlots(out)
	return out, nil
}

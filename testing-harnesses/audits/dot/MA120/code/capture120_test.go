package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var hook120Decode func(int, uint32)
var hook120Encode func(int, int, uint32)
var hook120Set func(uint8)
var hook120Layout func(*repCLFile)

type row120 struct {
	N    uint32
	C, T int8
}
type width120 struct {
	Valid                           uint64
	Heap                            byte
	Tables                          [repCLNumTables]uint32
	Width                           [repCLNumTables]uint8
	Coded                           [repCLNumCoded]uint8
	Off, End, StreamOff, StreamSize int64
}
type trace120 struct {
	Name                                 string
	SHA                                  [32]byte
	Enc, Dec, SetN, ParseN, ReverseTests uint64
	EncCalls, DecCalls                   []row120
	Families                             [2][repCLNumCoded]uint64
	TagHits                              [repCLNumCoded][32]uint64
	Sets                                 [256]uint64
	Layouts                              []width120
}

const sampleBudget120 = 1 << 15

func sampled120(x []row120, n uint64, r row120) []row120 {
	// Keep a deterministic run of real order, plus a later fixed-stride
	// sample. Reports never treat the capped sample count as a total.
	if n <= sampleBudget120/2 || n%64 == 0 && len(x) < sampleBudget120 {
		return append(x, r)
	}
	return x
}
func TestMA120Trace(t *testing.T) {
	dest := os.Getenv("MA120_OUT")
	if dest == "" {
		t.Skip("set MA120_OUT")
	}
	if e := os.Mkdir(dest, 0700); e != nil {
		t.Fatal(e)
	}
	for _, a := range assets116(t) {
		x := trace120{Name: a.name, SHA: sha256.Sum256(a.buf)}
		hook120Encode = func(c, t int, v uint32) {
			x.Enc++
			x.Families[0][c]++
			for _, j := range repCLcoded[c].tabs {
				x.ReverseTests++
				if j == t {
					break
				}
			}
			x.EncCalls = sampled120(x.EncCalls, x.Enc, row120{v, int8(c), int8(t)})
		}
		hook120Decode = func(c int, v uint32) {
			x.Dec++
			x.Families[1][c]++
			x.TagHits[c][v&(1<<uint(repCLcoded[c].bits)-1)]++
			x.DecCalls = sampled120(x.DecCalls, x.Dec, row120{v, int8(c), 0})
		}
		hook120Set = func(s uint8) { x.SetN++; x.Sets[s]++ }
		hook120Layout = func(f *repCLFile) {
			x.ParseN++
			v := width120{Valid: f.Valid, Heap: f.HeapSizes, Off: f.TabData, End: f.TabEnd, StreamOff: f.Tab.Off, StreamSize: f.Tab.Size}
			for i, t := range f.Tables {
				v.Tables[i] = t.Rows
				v.Width[i] = uint8(f.tabW[i])
			}
			for i, c := range f.codedW {
				v.Coded[i] = uint8(c)
			}
			for _, q := range x.Layouts {
				if v == q {
					return
				}
			}
			x.Layouts = append(x.Layouts, v)
		}
		// The original standalone parse is visible here in addition to the
		// replay parser inside the unmodified record format.
		if _, e := repCLParse(bytes.NewReader(a.buf), int64(len(a.buf)), repCLLimits{}); e != nil {
			t.Fatal(a.name, e)
		}
		var ch [][]byte
		r, e := repCLEncodeAt(a.f, bytes.NewReader(a.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(q []byte) error { ch = append(ch, bytes.Clone(q)); return nil },
		})
		if e != nil {
			t.Fatal(a.name, e)
		}
		restore, e := repCLDecode(r.Meta, ch)
		hook120Encode, hook120Decode, hook120Set, hook120Layout = nil, nil, nil, nil
		if e != nil || !bytes.Equal(restore, a.buf) {
			t.Fatal(a.name, "native inverse", e)
		}
		f, e := os.OpenFile(filepath.Join(dest, a.name+".gob"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			t.Fatal(e)
		}
		w := bufio.NewWriter(f)
		e = gob.NewEncoder(w).Encode(x)
		if e2 := w.Flush(); e == nil {
			e = e2
		}
		if e2 := f.Close(); e == nil {
			e = e2
		}
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("CAP120\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x", a.name, x.Enc, x.Dec, x.SetN, x.ParseN, x.ReverseTests, len(x.EncCalls), len(x.DecCalls), len(x.Layouts), x.SHA)
	}
}

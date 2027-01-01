package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

type niExpected struct {
	Label        string
	Shape        []int64
	Dtype        string
	Version      int
	Offset       int64
	Slope, Inter float64
	QCode        int32 `json:"qform_code"`
	SCode        int32 `json:"sform_code"`
	Q, S         [][]float64
	QForm        [][]float64 `json:"qform"`
	SForm        [][]float64 `json:"sform"`
	Extensions   []struct {
		Code int32
		Size int64
	}
	Raw     string `json:"raw_sha"`
	Scaled  string `json:"scaled_sha"`
	Queries []struct {
		Lo, Hi []int64
		Raw    string `json:"raw_sha"`
		Scaled string `json:"scaled_sha"`
	}
}

func niScaled5266(b []byte, m niInfo) string {
	w := niWidth(m.DataType)
	out := make([]byte, len(b)/w*8)
	for i := 0; i < len(b)/w; i++ {
		p := b[i*w:]
		var x float64
		switch m.DataType {
		case 2:
			x = float64(p[0])
		case 256:
			x = float64(int8(p[0]))
		case 4:
			x = float64(int16(binary.LittleEndian.Uint16(p)))
		case 512:
			x = float64(binary.LittleEndian.Uint16(p))
		case 8:
			x = float64(int32(binary.LittleEndian.Uint32(p)))
		case 768:
			x = float64(binary.LittleEndian.Uint32(p))
		case 16:
			x = float64(math.Float32frombits(binary.LittleEndian.Uint32(p)))
		case 64:
			x = math.Float64frombits(binary.LittleEndian.Uint64(p))
		case 1024:
			x = float64(int64(binary.LittleEndian.Uint64(p)))
		case 1280:
			x = float64(binary.LittleEndian.Uint64(p))
		}
		scaled := float64(x * m.Slope)
		scaled += m.Inter
		binary.LittleEndian.PutUint64(out[i*8:], math.Float64bits(scaled))
	}
	return fmt.Sprintf("%x", sha256.Sum256(out))
}
func TestNiftiActual5266(t *testing.T) {
	b, e := os.ReadFile("../5265/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []niExpected
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	src := niDisk("/tmp/zs-nifti5265-restored")
	limits := niBudget{Input: 16 << 20, Decoded: 16 << 20, Output: 16 << 20, Metadata: 4 << 20, Ranges: 65536}
	fresh := func() *niReader { return &niReader{src: src, lim: limits, cached: map[string][]byte{}} }
	n := 0
	for _, x := range rows {
		r := fresh()
		m, e := r.open(x.Label)
		if e != nil {
			t.Fatal(x.Label, e)
		}
		if fmt.Sprint(m.Shape) != fmt.Sprint(x.Shape) || m.Version != x.Version || m.Offset != x.Offset || m.Slope != x.Slope || m.Inter != x.Inter || m.QFormCode != x.QCode || m.SFormCode != x.SCode || len(m.Extensions) != len(x.Extensions) {
			t.Fatal("header", x.Label, m, x)
		}
		for i, v := range m.Extensions {
			if v.Code != x.Extensions[i].Code || v.Size != x.Extensions[i].Size {
				t.Fatal("extension", x.Label, v)
			}
		}
		for _, pair := range []struct {
			a [16]float64
			b [][]float64
		}{{m.QForm, x.QForm}, {m.SForm, x.SForm}} {
			if pair.b == nil {
				continue
			}
			for i := range 4 {
				for j := range 4 {
					v := pair.b[i][j]
					if math.Abs(pair.a[i*4+j]-v) > 1e-4+1e-6*math.Abs(v) {
						t.Fatal("affine", x.Label, i, j, pair.a[i*4+j], v)
					}
				}
			}
		}
		raw, e := r.selection(m, nil, nil)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Raw || niScaled5266(raw, m) != x.Scaled {
			t.Fatal("whole", x.Label, e, niScaled5266(raw, m), x.Scaled)
		}
		t.Logf("%s whole bytes=%d input=%d gzip_decoded=%d reads=%d ext=%d", x.Label, len(raw), r.stats.Input, r.stats.Decoded, r.stats.Reads, len(m.Extensions))
		for _, q := range x.Queries {
			r = fresh()
			m, e = r.open(x.Label)
			if e != nil {
				t.Fatal(e)
			}
			raw, e = r.selection(m, q.Lo, q.Hi)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != q.Raw || niScaled5266(raw, m) != q.Scaled {
				t.Fatal("query", x.Label, q, e)
			}
			n++
		}
	}
	if len(rows) != 13 || n != 416 {
		t.Fatal(len(rows), n)
	}
	t.Logf("full %d selected %d exact raw+scale", len(rows), n)
}

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type ma102Reads struct {
	r          io.ReaderAt
	n, bytes   int64
	transcript []byte
}

func (r *ma102Reads) ReadAt(p []byte, off int64) (int, error) {
	r.n++
	n, e := r.r.ReadAt(p, off)
	r.bytes += int64(n)
	r.transcript = binary.LittleEndian.AppendUint64(r.transcript, uint64(off))
	r.transcript = binary.LittleEndian.AppendUint64(r.transcript, uint64(len(p)))
	return n, e
}
func ma102DexFiles(t testing.TB) []string {
	t.Helper()
	var files []string
	for _, f := range ma100Files(t) {
		if strings.HasSuffix(f, ".dex") {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		t.Skip("no DEX paths")
	}
	return files
}
func TestMA102Geometry(t *testing.T) {
	for _, f := range ma102DexFiles(t) {
		input, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		meter := &ma102Reads{r: bytes.NewReader(input)}
		parsed, e := repDXParse(meter, int64(len(input)), repDXLimits{})
		if e != nil {
			t.Fatal(f, e)
		}
		direct, e := repDXParse(bytes.NewReader(input), int64(len(input)), repDXLimits{})
		if e != nil || !slices.Equal(parsed.Map, direct.Map) || !slices.Equal(parsed.Spans, direct.Spans) || parsed.Raw != direct.Raw {
			t.Fatal("materialized reader exact geometry", f, e)
		}
		var buf []byte
		pos := int64(0)
		for _, a := range parsed.Spans {
			if a.Off != pos || a.Len < 0 || a.Len > int64(len(input))-pos {
				t.Fatal("not a partition", f, a, pos)
			}
			pos += a.Len
			buf = binary.LittleEndian.AppendUint16(buf, a.Type)
			buf = binary.LittleEndian.AppendUint64(buf, uint64(a.Off))
			buf = binary.LittleEndian.AppendUint64(buf, uint64(a.Len))
			buf = binary.LittleEndian.AppendUint32(buf, a.Count)
		}
		if pos != int64(len(input)) {
			t.Fatal("coverage", f, pos)
		}
		t.Logf("geometry\t%s\t%d\t%d\t%d\t%d\t%x\t%x", filepath.Base(f), len(parsed.Map), len(parsed.Spans), meter.n, meter.bytes, sha256.Sum256(buf), sha256.Sum256(meter.transcript))
	}
}
func TestMA102NativeStages(t *testing.T) {
	for _, f := range ma102DexFiles(t) {
		name := filepath.Base(f)
		if !strings.Contains(name, "loop") && !strings.Contains(name, "calendar") && !strings.Contains(name, "kiss229-classes.dex") {
			continue
		}
		data, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		r := bytes.NewReader(data)
		file, e := repDXParse(r, int64(len(data)), repDXLimits{})
		if e != nil {
			t.Fatal(e)
		}
		dir := t.TempDir()
		for lap := 0; lap < 3; lap++ {
			var prev, m runtime.MemStats
			runtime.ReadMemStats(&prev)
			when := time.Now()
			parser := repDXStreamConfig{Auto: 12, TempDir: dir, Emit: func([]byte) error { return nil }, Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Observe: func(stage string) {
				delta := time.Since(when)
				runtime.ReadMemStats(&m)
				t.Logf("stage\t%s\t%d\t%s\t%d\t%d\t%d", name, lap, stage, delta.Nanoseconds(), m.TotalAlloc-prev.TotalAlloc, m.Mallocs-prev.Mallocs)
				prev = m
				when = time.Now()
			}}
			if _, e := repDXEncodeAt(file, r, parser); e != nil {
				t.Fatal(e)
			}
		}
	}
}

var ma102Parsed *repDXFile

func BenchmarkMA102Parse(b *testing.B) {
	for _, p := range ma102DexFiles(b) {
		in, e := os.ReadFile(p)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(filepath.Base(p), func(b *testing.B) {
			r := bytes.NewReader(in)
			b.ReportAllocs()
			for b.Loop() {
				var e error
				ma102Parsed, e = repDXParse(r, int64(len(in)), repDXLimits{})
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func BenchmarkMA102SemanticTables(b *testing.B) {
	for _, p := range ma102DexFiles(b) {
		name := filepath.Base(p)
		if !strings.Contains(name, "loop") && !strings.Contains(name, "calendar") && !strings.Contains(name, "kiss229-classes.dex") {
			continue
		}
		in, e := os.ReadFile(p)
		if e != nil {
			b.Fatal(e)
		}
		r := bytes.NewReader(in)
		f, e := repDXParse(r, int64(len(in)), repDXLimits{})
		if e != nil {
			b.Fatal(e)
		}
		w, e := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error { return nil })
		if e != nil {
			b.Fatal(e)
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				d := &repDXwalkSource{r: r, size: f.Size, lo: -1}
				s, e := repDXidentStringsAt(d, f, w)
				if e != nil {
					b.Fatal(e)
				}
				t, e := repDXidentTypesAt(d, f, s)
				if e != nil {
					b.Fatal(e)
				}
				p, e := repDXidentProtosAt(d, f, t)
				if e != nil {
					b.Fatal(e)
				}
				a, e := repDXidentFieldsAt(d, f, t, s)
				if e != nil {
					b.Fatal(e)
				}
				m, e := repDXidentMethodsAt(d, f, t, p, s)
				if e != nil {
					b.Fatal(e)
				}
				ma100Sink102 = fmt.Sprint(len(a), len(m))
			}
		})
	}
}

var ma100Sink102 string

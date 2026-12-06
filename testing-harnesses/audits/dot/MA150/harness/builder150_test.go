package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"testing"
)

type builder150 func(io.ReaderAt, int64, string, int64) ([]byte, error)

var builders150 = []struct {
	name string
	f    builder150
}{
	{"base", buildSidecar150base}, {"scratch", buildSidecar150scratch},
	{"validation", buildSidecar150validation}, {"flat", buildSidecar150flat}, {"all", buildSidecar150all},
}

type metered150 struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (m *metered150) ReadAt(dst []byte, off int64) (int, error) {
	n, e := m.r.ReadAt(dst, off)
	m.calls++
	m.bytes += int64(n)
	return n, e
}

func make150(tb testing.TB, mode string, n int) packInfo {
	tb.Helper()
	s, e := OpenStore(tb.TempDir())
	if e != nil {
		tb.Fatal(e)
	}
	defer s.Close()
	width, log, want := 80<<10, uint8(14), byte(packCodecBlocked)
	switch mode {
	case "raw":
		width, log, want = 40<<10, 0, packCodecRaw
	case "long":
		width, log = 248<<10, 16
	case "short":
		width, log, want = 288, 0, packCodecRaw
	case "blocked", "mixed":
	default:
		tb.Fatal(mode)
	}
	var comp *packCompressor
	if log != 0 {
		comp = &packCompressor{blockLog: log}
	}
	p, e := s.newPackBuilder(tierCold, comp, n)
	if e != nil {
		tb.Fatal(e)
	}
	defer p.Abort()
	text := b5Text(8215, width)
	raw := make([]byte, width)
	_, e = rand.New(rand.NewSource(675210)).Read(raw)
	if e != nil {
		tb.Fatal(e)
	}
	for i := range n {
		d := text
		if log == 0 || mode == "mixed" && i%3 == 0 {
			d = raw
		}
		binary.LittleEndian.PutUint64(d, uint64(i)<<24|uint64(n))
		p.Add(sha256.Sum256(d), d)
	}
	path, rows, e := p.Finish()
	if e != nil {
		tb.Fatal(e)
	}
	nRaw, nBlocked := 0, 0
	for _, r := range rows {
		if r.codec == packCodecRaw {
			nRaw++
		}
		if r.codec == packCodecBlocked {
			nBlocked++
		}
		if mode != "mixed" && r.codec != want {
			tb.Fatalf("%s codec=%d want=%d", mode, r.codec, want)
		}
	}
	if mode == "mixed" && (nRaw == 0 || nBlocked == 0) {
		tb.Fatalf("mixed pack lost coverage: %d/%d", nRaw, nBlocked)
	}
	inf, e := s.publishPack(tierCold, path, rows)
	if e != nil {
		tb.Fatal(e)
	}
	return inf
}

func parity150(t *testing.T, inf packInfo, label string, expect byte) {
	t.Helper()
	f, e := os.Open(inf.path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	for _, delta := range []int64{0, 65536 - 73, 65536 + 81} {
		orig := &metered150{r: f}
		want, e := buildRemoteReadIndex(orig, inf.size, inf.id, delta)
		if e != nil {
			t.Fatal(e)
		}
		if expect == 255 && want != nil {
			t.Fatal("short-only pack produced a sidecar")
		}
		if expect != 255 {
			if len(want) == 0 {
				t.Fatalf("%s missing encoded index", label)
			}
			ri, e := parseRemoteReadIndex(want)
			if e != nil {
				t.Fatal(e)
			}
			found := false
			for _, row := range ri.entries {
				found = found || row.kind == expect
			}
			if !found {
				t.Fatalf("%s missing index kind %d", label, expect)
			}
		}
		for _, v := range builders150 {
			md := &metered150{r: f}
			got, e := v.f(md, inf.size, inf.id, delta)
			if e != nil || !bytes.Equal(got, want) || (got == nil) != (want == nil) || md.calls != orig.calls || md.bytes != orig.bytes {
				t.Fatalf("%s/%s differs: %v (%d/%d wire, %d/%d calls, %d/%d bytes)", label, v.name, e, len(got), len(want), md.calls, orig.calls, md.bytes, orig.bytes)
			}
			if delta == 0 {
				fmt.Printf("SIDECAR150\t%s\t%s\t%d\t%d\t%d\t%d\n", label, v.name, inf.size, len(got), md.calls, md.bytes)
			}
			// Invalid identity never yields any publishable sidecar.
			bad, e := v.f(f, inf.size, "incorrect-pack-id", delta)
			if e == nil || bad != nil {
				t.Fatalf("%s returned bytes without an exact pack identity", v.name)
			}
		}
	}
}

func TestMA150SidecarParity(t *testing.T) {
	for _, mode := range []string{"raw", "blocked", "mixed", "long", "short"} {
		inf := make150(t, mode, 29)
		kind := byte(remoteReadTable)
		if mode == "raw" {
			kind = remoteReadRaw
		}
		if mode == "short" {
			kind = 255
		}
		parity150(t, inf, mode, kind)
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	dir := df23Native(t, df23NativeObjs())
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	found := false
	for _, pk := range s.packSnap().packs {
		f, e := os.Open(pk.path)
		if e != nil {
			t.Fatal(e)
		}
		data, e := buildRemoteReadIndex(f, pk.size, pk.id, 0)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if data == nil {
			continue
		}
		ri, e := parseRemoteReadIndex(data)
		if e != nil {
			t.Fatal(e)
		}
		for _, row := range ri.entries {
			if row.kind == remoteReadRecord {
				parity150(t, pk, "lzrc-dictionary", remoteReadRecord)
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("no real cited LZRC dictionary")
	}
}

var wireSink150 []byte

func BenchmarkMA150(b *testing.B) {
	for _, c := range []struct {
		mode string
		n    int
	}{{"short", 192}, {"raw", 192}, {"blocked", 256}, {"mixed", 192}, {"long", 96}} {
		inf := make150(b, c.mode, c.n)
		pack, e := os.ReadFile(inf.path)
		if e != nil {
			b.Fatal(e)
		}
		for _, v := range builders150 {
			b.Run(c.mode+"/"+v.name, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(inf.size)
				r := bytes.NewReader(pack)
				for b.Loop() {
					wire, e := v.f(r, inf.size, inf.id, 81)
					if e != nil {
						b.Fatal(e)
					}
					wireSink150 = wire
				}
			})
		}
	}
	wireSink150 = nil
}

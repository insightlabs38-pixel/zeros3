package main

// Exact owner test helper declarations extracted from zeros3_df172_test.go.
import (
	"encoding/binary"
	"bytes"
	"context"
	"io"
	"math"
	"os"
	"math/rand/v2"
	"slices"
	"testing"
)

type df172Mark struct {
	at     int
	kind   byte // 'd' dictionary page, 'p' data page, 'm' inline metadata, 'e' end of the chain
	values int
	enc    int
}

type df172File struct {
	data  []byte
	marks []df172Mark
	cols  [][2]int // offset and length of each column chunk
}

func df172Varint(b []byte, v int) []byte { return binary.AppendUvarint(b, uint64(v)<<1) }

func (f *df172File) page(r *rand.Rand, typ, size, values, enc int) {
	kind := byte('p')
	if typ == 2 {
		kind = 'd'
	}
	f.marks = append(f.marks, df172Mark{len(f.data), kind, values, enc})
	b := df172Varint(append(f.data, 0x15), typ)
	b = df172Varint(append(b, 0x15), size+size/3)
	b = df172Varint(append(b, 0x15), size)
	switch typ {
	case 2: // field 7, DictionaryPageHeader
		b = append(b, 0x4c)
	case 3: // field 8, DataPageHeaderV2
		b = append(b, 0x5c)
	default: // field 5, DataPageHeader
		b = append(b, 0x2c)
	}
	b = df172Varint(append(b, 0x15), values)
	if typ == 3 { // num_nulls, num_rows, encoding, levels lengths
		b = append(b, 0x15, 0x00)
		b = df172Varint(append(b, 0x15), values)
	}
	b = df172Varint(append(b, 0x15), enc)
	b = append(b, 0x15, 0x06, 0x15, 0x06, 0x00, 0x00)
	n := len(b)
	b = append(b, make([]byte, size)...)
	df172Fill(r, b[n:])
	f.data = b
}

func df172Fill(r *rand.Rand, p []byte) {
	for i := 0; i < len(p); i += 8 {
		var w [8]byte
		binary.LittleEndian.PutUint64(w[:], r.Uint64())
		copy(p[i:], w[:])
	}
}

func df172Make(seed uint64, groups int, spec string, meta bool, v2 bool, page int) *df172File {
	r := rand.New(rand.NewPCG(seed, 172))
	f := &df172File{data: []byte("PAR1")}
	typ := 0
	if v2 {
		typ = 3
	}
	for g := range groups {
		rows := 100_000
		if g == groups-1 {
			rows = 37_123
		}
		for _, c := range spec {
			start := len(f.data)
			values := rows
			enc := 0
			switch c {
			case 'd', 'f':
				f.page(r, 2, 16+r.IntN(4000), 50, 0)
				enc = 8
			case 'x':
				enc = 5
			case 'l':
				values = rows*2 + r.IntN(rows)
			}
			for n := 1 + r.IntN(4); n > 0; n-- {
				v := values / n
				f.page(r, typ, 200+r.IntN(page), v, enc)
				if values -= v; c == 'f' {
					enc = 0
				}
			}
			f.cols = append(f.cols, [2]int{start, len(f.data) - start})
			if meta {
				f.marks = append(f.marks, df172Mark{len(f.data), 'm', 0, 0})
				f.data = append(f.data, 0x15, 0x04, 0x19, 0x18, 0x03, 'c', 'o', 'l', 0x16)
				f.data = append(df172Varint(f.data, r.IntN(1<<30)), 0x16, 0x02, 0x00)
			}
		}
	}
	f.marks = append(f.marks, df172Mark{len(f.data), 'e', 0, 0})
	foot := []byte{0x15, 0x02, 0x19, 0x1c, 0x00, 0x00}
	f.data = append(binary.LittleEndian.AppendUint32(append(f.data, foot...), uint32(len(foot))), "PAR1"...)
	return f
}

func (f *df172File) ref() []int {
	type position struct{ at, least int }
	pos := []position{}
	col, rows, enc, after := 0, 0, 0, true
	for i, m := range f.marks {
		if m.kind == 'm' && f.marks[i+1].kind == 'e' {
			m.kind = 'e' // no page follows: the chain ends before the metadata
		} else if m.kind == 'e' && i > 0 && f.marks[i-1].kind == 'm' {
			break
		}
		plain := m.kind == 'p' && m.enc != 8
		starts := m.kind == 'd' || m.kind == 'p' && after || plain && col > 0 && (col == rows || enc != m.enc)
		p := position{m.at, cdcFormatMinSegment}
		switch {
		case after:
			p.least = 1
		case m.kind == 'p' && !starts && (col < rows || !plain):
			p.least = math.MaxInt
		case m.kind == 'p' && !starts:
			p.least = cdcPageSegment
		}
		pos = append(pos, p)
		if starts || m.kind == 'm' {
			if col > 0 {
				rows = col
			}
			col = 0
		}
		if m.kind == 'p' {
			col, enc = col+m.values, m.enc
		}
		after = m.kind == 'm'
	}
	var cuts []int
	for start := 0; start < len(f.data); {
		end := start + findCDCBoundary(f.data[start:])
		for _, p := range pos {
			if p.at > start && p.at < end && p.at-start >= p.least {
				end = p.at
				break
			}
		}
		cuts = append(cuts, end)
		start = end
	}
	return cuts
}

func df172Ends(t testing.TB, r io.Reader) (ends []int) {
	t.Helper()
	c := newCDCChunker(r)
	defer c.release()
	at := 0
	for {
		d, err := c.nextView()
		if err == io.EOF {
			return ends
		}
		if err != nil {
			t.Fatal(err)
		}
		if len(d) == 0 || len(d) > cdcMaxChunkSize {
			t.Fatalf("chunk of %d bytes", len(d))
		}
		at += len(d)
		ends = append(ends, at)
	}
}

func df172Stored(t *testing.T, s *Store, key string, want []byte) (ends []int, sums []string) {
	t.Helper()
	_, man, err := s.HeadObject("b", key)
	mustOK(t, err)
	at := 0
	for _, c := range man.Chunks {
		at += int(c.Length)
		ends, sums = append(ends, at), append(sums, c.SHA256)
	}
	_, got, err := s.GetObject("b", key)
	mustOK(t, err)
	if !bytes.Equal(got, want) {
		t.Fatalf("%s: read differs", key)
	}
	return ends, sums
}

var df172Retired = os.Getenv("ZEROS3_G1_RETIRE_ALL") != ""

func TestDF172ComposeCuts(t *testing.T) {
	f := df172Make(2, 4, "dnndn", false, false, 300<<10)
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	_, err := s.PutObject("b", "src", f.data, "", nil)
	mustOK(t, err)
	_, sums := df172Stored(t, s, "src", f.data)
	have := map[string]bool{}
	for _, x := range sums {
		have[x] = true
	}
	src := 0
	fresh := func(key string, want []byte) (n int) {
		at := 0
		ends, sums := df172Stored(t, s, key, want)
		for i, e := range ends {
			if !have[sums[i]] {
				n += e - at
			}
			have[sums[i]] = true
			at = e
		}
		return n
	}
	ranges, want := []ComposeRange{{Data: []byte("PAR1")}}, []byte("PAR1")
	for i, c := range f.cols {
		if i%5 == 1 || i%5 == 2 || i%5 == 4 {
			n := int64(c[1])
			ranges, want = append(ranges, ComposeRange{Source: &src, Offset: int64(c[0]), Length: &n}), append(want, f.data[c[0]:c[0]+c[1]]...)
		}
	}
	foot := []byte{0x15, 0x02, 0x00, 3, 0, 0, 0, 'P', 'A', 'R', '1'}
	ranges, want = append(ranges, ComposeRange{Data: foot}), append(want, foot...)
	req := ComposeRequest{Bucket: "b", Key: "columns", Sources: []ComposeSource{{Bucket: "b", Key: "src"}}, Ranges: ranges, CutAtRanges: true}
	res, err := s.Compose(context.Background(), req)
	mustOK(t, err)
	if n := fresh("columns", want); n > 4+len(foot) || !df172Retired && res.Reused < int64(len(want)-n-4) { // the magic is literal
		t.Fatalf("%d of %d bytes are new, %d reused", n, len(want), res.Reused)
	}
	// Pieces at places no cut knows: the source is cut anew once, then each piece is only a list of its chunks.
	raw := make([]byte, 6<<20)
	df172Fill(rand.New(rand.NewPCG(4, 172)), raw)
	_, err = s.PutObject("b", "raw", raw, "", nil)
	mustOK(t, err)
	fresh("raw", raw)
	req = ComposeRequest{Bucket: "b", Key: "raw", Sources: []ComposeSource{{Bucket: "b", Key: "raw"}}, CutAtRanges: true}
	var pieces [][2]int64
	for off, n := int64(1000), int64(0); off < int64(len(raw)); off += n {
		n = min(int64(len(raw))-off, 100_000+off%200_000)
		pieces = append(pieces, [2]int64{off, n})
	}
	lead := pieces[0][0]
	req.Ranges = []ComposeRange{{Source: &src, Length: &lead}}
	for i := range pieces {
		req.Ranges = append(req.Ranges, ComposeRange{Source: &src, Offset: pieces[i][0], Length: &pieces[i][1]})
	}
	_, err = s.Compose(context.Background(), req)
	mustOK(t, err)
	fresh("raw", raw)
	for i := range pieces {
		p := pieces[i]
		_, err = s.Compose(context.Background(), ComposeRequest{Bucket: "b", Key: "piece", Sources: req.Sources, Ranges: []ComposeRange{{Source: &src, Offset: p[0], Length: &p[1]}}, CutAtRanges: true})
		mustOK(t, err)
		if n := fresh("piece", raw[p[0]:p[0]+p[1]]); n != 0 {
			t.Fatalf("piece %d: %d new bytes", i, n)
		}
	}
	// Without the field the object is what a PUT makes, as before.
	req.CutAtRanges = false
	_, err = s.Compose(context.Background(), req)
	mustOK(t, err)
	if got, _ := df172Stored(t, s, "raw", raw); !slices.Equal(got, df172Ends(t, bytes.NewReader(raw))) {
		t.Fatal("an ordinary compose is not cut like a PUT")
	}
	// Many small ranges do not make many small chunks.
	req = ComposeRequest{Bucket: "b", Key: "small", Sources: req.Sources, CutAtRanges: true}
	n := int64(300)
	for i := range 5000 {
		req.Ranges = append(req.Ranges, ComposeRange{Source: &src, Offset: int64(i) * 700, Length: &n})
	}
	_, err = s.Compose(context.Background(), req)
	mustOK(t, err)
	_, man, err := s.HeadObject("b", "small")
	mustOK(t, err)
	if most := int(man.TotalLength/cdcMinChunkSize) + 1; len(man.Chunks) > most {
		t.Fatalf("%d chunks of %d bytes", len(man.Chunks), man.TotalLength)
	}
	req.Sources, req.Ranges = []ComposeSource{{Snapshot: "x", Tar: true}}, nil
	if _, err = s.Compose(context.Background(), req); err == nil {
		t.Fatal("cuts for a tar were accepted")
	}
}

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/iotest"
)

// A synthetic Parquet byte layout that also says what lies where, so that the reference below needs no parser.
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

func df172Varint(b []byte, v int) []byte { return binary.AppendUvarint(b, uint64(v)<<1) } // a Thrift i32 or i64 >= 0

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

// df172Make lays out row groups of the columns in spec: 'd' with a dictionary, 'f' with one that is given up on the way,
// 'n' and 'x' without (plain, delta), 'l' a list (more values than rows, no dictionary).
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

// ref cuts f as section 3a says, from the marks: a list of positions, each with the least chunk before it.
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

// df172Upload uploads data in parts of the given size, in the given order, and completes it. between runs before the
// completion and may replace the store.
func df172Upload(t *testing.T, s *Store, key string, data []byte, part int, order func(int) []int, between func(*Store) *Store) *Store {
	t.Helper()
	uid, err := s.CreateMultipartUpload("b", key, "", nil)
	mustOK(t, err)
	n := (len(data) + part - 1) / part
	done := make([]completedPart, n)
	for _, i := range order(n) {
		etag, err := s.UploadPart("b", key, uid, i+1, data[i*part:min(len(data), (i+1)*part)])
		mustOK(t, err)
		done[i] = completedPart{PartNumber: i + 1, ETag: etag}
	}
	if between != nil {
		s = between(s)
	}
	_, _, err = s.CompleteMultipartUpload("b", key, uid, done)
	mustOK(t, err)
	return s
}

func df172Forward(n int) (o []int) {
	for i := range n {
		o = append(o, i)
	}
	return o
}

func df172Backward(n int) []int { o := df172Forward(n); slices.Reverse(o); return o }

// Every way in cuts a Parquet layout alike, and as the reference does: the chunker however its source fragments, a PUT,
// parts in any order, a completion after a restart, and a compose of the object.
func TestDF172CutsAgree(t *testing.T) {
	for _, c := range []struct {
		name, spec string
		meta, v2   bool
		groups     int
	}{{"dictionary", "ddddd", false, false, 5}, {"metadata", "dnd", true, false, 7}, {"mixed", "dnnndnl", false, true, 4}, {"plain", "nnnn", false, false, 6}, {"nested", "dlnldn", false, false, 4},
		{"given up", "fdfnf", false, false, 4}, {"encodings", "dnxdxn", false, true, 4}} {
		t.Run(c.name, func(t *testing.T) {
			f := df172Make(uint64(len(c.name)), c.groups, c.spec, c.meta, c.v2, 700<<10)
			want := f.ref()
			for name, r := range map[string]io.Reader{"whole": bytes.NewReader(f.data), "halves": iotest.HalfReader(bytes.NewReader(f.data)), "steps": &df172Stepper{bytes.NewReader(f.data), 1021}} {
				if got := df172Ends(t, r); !slices.Equal(got, want) {
					t.Fatalf("%s: %d chunks, the reference has %d", name, len(got), len(want))
				}
			}
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			defer func() { s.Close() }()
			mustOK(t, s.CreateBucket("b"))
			_, err = s.PutObject("b", "put", f.data, "", nil)
			mustOK(t, err)
			keys := []string{"put", "forward", "backward", "reopened", "composed"}
			s = df172Upload(t, s, "forward", f.data, 5<<20, df172Forward, nil)
			s = df172Upload(t, s, "backward", f.data, 5<<20+4321, df172Backward, nil)
			s = df172Upload(t, s, "reopened", f.data, 6<<20, df172Forward, func(s *Store) *Store {
				mustOK(t, s.Close())
				s, err := OpenStore(dir)
				mustOK(t, err)
				return s
			})
			_, err = s.Compose(context.Background(), ComposeRequest{Bucket: "b", Key: "composed", Sources: []ComposeSource{{Bucket: "b", Key: "put"}}})
			mustOK(t, err)
			for _, k := range keys {
				if got, _ := df172Stored(t, s, k, f.data); !slices.Equal(got, want) {
					t.Fatalf("%s: %d chunks, the reference has %d", k, len(got), len(want))
				}
			}
		})
	}
}

// Parts that find page headers in an object that is not a Parquet file, or find what only looks like one, cut where
// the whole object has no cut. The completed object is that of a PUT all the same.
func TestDF172PartsGuessWrong(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 172))
	inner := df172Make(3, 5, "dndnd", false, false, 500<<10).data
	tar := append(make([]byte, 512), inner...) // as a tar would hold it
	noise := make([]byte, 16<<20)
	df172Fill(r, noise)
	for at := 5 << 20; at+100 < len(noise); at += 40_000 + r.IntN(200_000) { // headers of pages that are not there
		h := &df172File{}
		h.page(r, []int{0, 2, 3}[r.IntN(3)], 1+r.IntN(300_000), 7, 0)
		copy(noise[at:], h.data[:30])
	}
	broken := slices.Clone(inner) // the chain of the whole breaks early, the parts' chains go on
	copy(broken[1<<20:], bytes.Repeat([]byte{0xff}, 1<<20))
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	for name, data := range map[string][]byte{"tar": tar, "noise": noise, "broken": broken, "parquet of noise": append([]byte("PAR1"), noise...)} {
		want := df172Ends(t, bytes.NewReader(data))
		for i, order := range []func(int) []int{df172Forward, df172Backward} {
			k := name + string(rune('0'+i))
			s = df172Upload(t, s, k, data, 5<<20+i*777, order, nil)
			if got, _ := df172Stored(t, s, k, data); !slices.Equal(got, want) {
				t.Fatalf("%s: %d chunks, a PUT has %d", k, len(got), len(want))
			}
		}
	}
}

// Most chunks of parts are the object's: little is written again at the completion.
func TestDF172PartsKept(t *testing.T) {
	f := df172Make(9, 5, "dndnd", false, false, 900<<10)
	if len(f.data) < 20<<20 {
		t.Fatalf("%d bytes", len(f.data))
	}
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	have := map[string]bool{}
	s = df172Upload(t, s, "k", f.data, 5<<20, df172Backward, func(s *Store) *Store {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, up := range s.uploads {
			for _, p := range up.parts {
				if !p.noted {
					t.Errorf("part %d has no note of its cuts", p.partNumber)
				}
				for _, c := range p.chunks {
					have[c.SHA256] = true
				}
			}
		}
		return s
	})
	ends, sums := df172Stored(t, s, "k", f.data)
	fresh, at := 0, 0
	for i, e := range ends {
		if !have[sums[i]] {
			fresh += e - at
		}
		at = e
	}
	seams := len(f.data) / (5 << 20)
	t.Logf("%d MB in %d parts: %d KiB written again", len(f.data)>>20, seams+1, fresh>>10)
	if fresh > seams*(1<<20) { // up to a page and a chunk at each seam
		t.Fatalf("%d bytes written again at %d seams", fresh, seams)
	}
}

// df172Retired: the chunks of every manifest are retired onto delta bodies, so a compose finds none to take whole. The
// chunk lists are the same.
var df172Retired = os.Getenv("ZEROS3_G1_RETIRE_ALL") != ""

// Columns of a Parquet file as an object of their own, and pieces of a file that only an index knows, take their bytes
// from the source when the request says where to cut.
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

// A request of version 1 cannot ask for cuts, and an unknown version is refused.
func TestDF172ComposeVersions(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	x := df145Serve(t, s)
	for body, want := range map[string]int{
		`{"compose_version":1,"bucket":"b","key":"out","sources":[]}`:                       http.StatusOK,
		`{"compose_version":2,"bucket":"b","key":"out","sources":[]}`:                       http.StatusOK,
		`{"compose_version":2,"bucket":"b","key":"out","sources":[],"cut_at_ranges":true}`:  http.StatusOK,
		`{"compose_version":1,"bucket":"b","key":"out","sources":[],"cut_at_ranges":true}`:  http.StatusBadRequest,
		`{"compose_version":3,"bucket":"b","key":"out","sources":[],"cut_at_ranges":true}`:  http.StatusOK,
		`{"compose_version":4,"bucket":"b","key":"out","sources":[],"cut_at_ranges":true}`:  http.StatusOK,
		`{"compose_version":5,"bucket":"b","key":"out","sources":[],"cut_at_ranges":true}`:  http.StatusBadRequest,
		`{"compose_version":-1,"bucket":"b","key":"out","sources":[],"cut_at_ranges":true}`: http.StatusBadRequest,
	} {
		resp, _, err := x.signAndDo(context.Background(), http.MethodPost, zeros3ComposePath, []byte(body), nil)
		if err != nil || resp.StatusCode != want {
			t.Errorf("%s: %v %v, want %d", body, resp, err, want)
		}
	}
}

// The answer to a HEAD declares the object's length and has no body: the bound on bodies is not for it. A sync over an
// object of more than 64 MiB failed there.
func TestDF172HeadOfLarge(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	x := df145Serve(t, s)
	body := bytes.Repeat([]byte("0123456789abcdef"), (maxPeerResponseBytes>>4)+1)
	_, err := s.PutObject("b", "large", body, "", nil)
	mustOK(t, err)
	x.Bucket, x.Key = "b", "large"
	if exists, etag, err := headSyncDestination(x); err != nil || !exists || etag == "" {
		t.Fatalf("%v %q %v", exists, etag, err)
	}
	d, err := datasetOpen(x, "b", "large")
	mustOK(t, err)
	if got, err := d.read(int64(len(body))-20, 20); err != nil || string(got) != "cdef0123456789abcdef" {
		t.Fatalf("%q %v", got, err)
	}
}

// Streams that are not Parquet, and Parquet with the cuts switched off, are cut by content alone, as before.
func TestDF172CutsOff(t *testing.T) {
	plain := func(data []byte) (ends []int) {
		for at := 0; at < len(data); {
			at += findCDCBoundary(data[at:])
			ends = append(ends, at)
		}
		return ends
	}
	rnd := make([]byte, 3<<20)
	df172Fill(rand.New(rand.NewPCG(3, 172)), rnd)
	pq := df172Make(4, 2, "ddnd", true, false, 300<<10).data
	for name, data := range map[string][]byte{"random": rnd, "magic at the end": append(slices.Clone(rnd), "PAR1"...), "not PAR1": append([]byte("PAR2"), pq[4:]...), "empty": nil, "magic": []byte("PAR1")} {
		if got, want := df172Ends(t, bytes.NewReader(data)), plain(data); !slices.Equal(got, want) {
			t.Fatalf("%s: %d chunks, by content %d", name, len(got), len(want))
		}
	}
	ingestAblate.noPageCut = true
	defer func() { ingestAblate.noPageCut = false }()
	if got, want := df172Ends(t, bytes.NewReader(pq)), plain(pq); !slices.Equal(got, want) {
		t.Fatal("nopagecut does not restore content-defined cuts")
	}
}

// A crafted file of empty metadata and pages makes no more than a chunk per cdcMinChunkSize beyond the content-defined
// ones; damaged, truncated and real files keep their bytes, also when they are appended to.
func TestDF172CutsBounded(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 172))
	crafted := &df172File{data: []byte("PAR1")}
	for len(crafted.data) < 2<<20 {
		crafted.data = append(crafted.data, 0) // an empty struct: "metadata"
		crafted.page(r, 0, 0, 1, 0)
	}
	if n, limit := len(df172Ends(t, bytes.NewReader(crafted.data))), 9+2*len(crafted.data)/cdcMinChunkSize; n > limit {
		t.Fatalf("%d chunks for %d crafted bytes (limit %d)", n, len(crafted.data), limit)
	}
	bodies := [][]byte{crafted.data, df172Make(6, 2, "dln", false, true, 300<<10).data}
	for _, dir := range []string{"df113", "p7"} {
		names, _ := filepath.Glob(filepath.Join("testdata", dir, "*.parquet"))
		for _, n := range names {
			b, err := os.ReadFile(n)
			mustOK(t, err)
			bodies = append(bodies, b)
		}
	}
	if len(bodies) == 2 {
		t.Fatal("no Parquet fixtures")
	}
	for _, b := range slices.Clone(bodies) {
		for _, cut := range []int{len(b) / 3, len(b) - 9, 5} {
			if cut > 0 && cut < len(b) {
				bodies = append(bodies, b[:cut:cut])
			}
		}
		flip := slices.Clone(b)
		flip[r.IntN(len(flip))] ^= 0x5a
		bodies = append(bodies, flip)
	}
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	for i, b := range bodies {
		_, err := s.PutObject("b", "k", b, "", nil)
		mustOK(t, err)
		ends, _ := df172Stored(t, s, "k", b)
		if got := df172Ends(t, bytes.NewReader(b)); !slices.Equal(got, ends) {
			t.Fatalf("body %d: stored cuts are not the chunker's", i)
		}
	}
	whole := bodies[1]
	_, err := s.PutObject("b", "k", whole, "", nil)
	mustOK(t, err)
	for _, more := range []int{10, 100_000, 7} {
		_, err := s.appendObject(appendRequest{bucket: "b", key: "k", off: int64(len(whole)), size: int64(more)}, bytes.NewReader(crafted.data[:more]))
		mustOK(t, err)
		whole = append(whole[:len(whole):len(whole)], crafted.data[:more]...)
		df172Stored(t, s, "k", whole)
	}
}

type df172Stepper struct {
	r io.Reader
	n int
}

func (s *df172Stepper) Read(p []byte) (int, error) { return s.r.Read(p[:min(len(p), s.n)]) }

// Whatever the bytes and however they arrive, the cuts partition the stream, keep the chunk bounds and do not depend on
// the sizes of reads, for a file and for a part of one.
func FuzzDF172Cuts(f *testing.F) {
	pq := df172Make(7, 1, "dnl", true, false, 60<<10).data
	f.Add(pq[4:min(len(pq), 1<<17)], uint8(7))
	f.Add([]byte("\x15\x00\x15\x02\x15\x02\x00xx"), uint8(1))
	f.Fuzz(func(t *testing.T, body []byte, step uint8) {
		run := func(data []byte, part int, r io.Reader) (ends []int) {
			c := newCDCChunker(r)
			defer c.release()
			c.pq = newPQWalk(ingestOptions{part: part})
			at := 0
			for {
				d, err := c.nextView()
				if err == io.EOF {
					break
				}
				if err != nil || len(d) == 0 || len(d) > cdcMaxChunkSize || !bytes.Equal(d, data[at:at+len(d)]) {
					t.Fatalf("chunk of %d bytes at %d: %v", len(d), at, err)
				}
				at += len(d)
				ends = append(ends, at)
			}
			if at != len(data) {
				t.Fatalf("%d of %d bytes", at, len(data))
			}
			return ends
		}
		for part, data := range [][]byte{append([]byte("PAR1"), body...), body} {
			if whole := run(data, part+1, bytes.NewReader(data)); !slices.Equal(whole, run(data, part+1, &df172Stepper{bytes.NewReader(data), int(step)*31 + 1})) {
				t.Fatal("cuts depend on the sizes of reads")
			}
		}
	})
}

func df172Read(b []byte) func(off, n int64) ([]byte, error) {
	return func(off, n int64) ([]byte, error) {
		if off < 0 || n < 0 || off+n > int64(len(b)) {
			return nil, io.ErrUnexpectedEOF
		}
		return b[off : off+n], nil
	}
}

func df172Join(ranges []ComposeRange, src []byte) (out []byte) {
	for _, r := range ranges {
		if r.Source != nil {
			out = append(out, src[r.Offset:r.Offset+*r.Length]...)
		} else {
			out = append(out, r.Data...)
		}
	}
	return out
}

func df172Fixtures(t testing.TB) (names []string) {
	for _, dir := range []string{"df172", "df113", "p7"} {
		found, _ := filepath.Glob(filepath.Join("testdata", dir, "*.parquet"))
		names = append(names, found...)
	}
	if len(names) < 9 {
		t.Fatal("the Parquet fixtures are missing")
	}
	return names
}

// df172Offsets are the page positions of an offset index.
func df172Offsets(t *testing.T, b []byte, at [2]int64) (out []int64) {
	r := &tcReader{b: b[at[0]:][:at[1]]}
	l, _ := tcGet[*tcList](r.fields(0), 1)
	places, ok := tcStructs(l)
	if r.err != nil || !ok || len(places) == 0 || len(r.b) != 0 {
		t.Fatalf("offset index: %v, %d bytes left", r.err, len(r.b))
	}
	for _, p := range places {
		v, _ := tcGet[int64](p, 1)
		out = append(out, v)
	}
	return out
}

// Each top-level column alone, pairs, all, and single row groups of files of several writers: the parser of the Parquet
// representation, which shares no code with the planner, finds the same columns with the same bytes, and every page is
// where the offset index says.
func TestDF172Columns(t *testing.T) {
	indexed, nested := 0, 0
	for _, name := range df172Fixtures(t) {
		src, err := os.ReadFile(name)
		mustOK(t, err)
		sf, err := repPQOpen(bytes.NewReader(src), int64(len(src)), repPQLimits{})
		mustOK(t, err)
		var tops []string
		for _, c := range sf.Columns {
			if len(c.Path) > 1 {
				nested++
			}
			if !slices.Contains(tops, c.Path[0]) {
				tops = append(tops, c.Path[0])
			}
		}
		type job struct {
			columns []string
			groups  []int
		}
		jobs := []job{{nil, nil}, {nil, []int{len(sf.RowGroups) - 1}}, {[]string{tops[len(tops)-1], tops[0]}, []int{0}}}
		for _, c := range tops {
			jobs = append(jobs, job{[]string{c}, nil})
		}
		for _, j := range jobs {
			ranges, size, err := pqProject(int64(len(src)), df172Read(src), j.columns, j.groups)
			mustOK(t, err)
			out := df172Join(ranges, src)
			if int64(len(out)) != size {
				t.Fatalf("%s %v: %d bytes, planned %d", name, j, len(out), size)
			}
			f, err := repPQOpen(bytes.NewReader(out), size, repPQLimits{})
			if err != nil {
				t.Fatalf("%s %v: %v", name, j, err)
			}
			groups := j.groups
			if groups == nil {
				for i := range sf.RowGroups {
					groups = append(groups, i)
				}
			}
			var cols []int
			for i, c := range sf.Columns {
				if j.columns == nil || slices.Contains(j.columns, c.Path[0]) {
					cols = append(cols, i)
				}
			}
			rows := int64(0)
			if len(f.Columns) != len(cols) || len(f.RowGroups) != len(groups) {
				t.Fatalf("%s %v: %d columns, %d row groups", name, j, len(f.Columns), len(f.RowGroups))
			}
			for g, sg := range groups {
				rows += sf.RowGroups[sg].NumRows
				for i, sc := range cols {
					a, b := &f.RowGroups[g].Chunks[i], &sf.RowGroups[sg].Chunks[sc]
					x, y := f.Columns[i], sf.Columns[sc]
					if !slices.Equal(x.Path, y.Path) || x.Phys != y.Phys || x.MaxDef != y.MaxDef || x.MaxRep != y.MaxRep || x.Logical != y.Logical || a.NumValues != b.NumValues || a.Codec != b.Codec {
						t.Fatalf("%s %v: column %v became %v", name, j, y, x)
					}
					if !bytes.Equal(out[a.Start:a.End], src[b.Start:b.End]) || a.DataOff-a.Start != b.DataOff-b.Start {
						t.Fatalf("%s %v: pages of %v differ", name, j, x.Path)
					}
					if (a.OffIdx[0] < 0) != (b.OffIdx[0] < 0) || (a.ColIdx[0] < 0) != (b.ColIdx[0] < 0) {
						t.Fatalf("%s %v: an index was lost", name, j)
					}
					if b.ColIdx[0] >= 0 && !bytes.Equal(out[a.ColIdx[0]:][:a.ColIdx[1]], src[b.ColIdx[0]:][:b.ColIdx[1]]) {
						t.Fatalf("%s %v: column index differs", name, j)
					}
					if b.OffIdx[0] >= 0 {
						indexed++
						for p, at := range df172Offsets(t, src, b.OffIdx) {
							if df172Offsets(t, out, a.OffIdx)[p]-a.Start != at-b.Start {
								t.Fatalf("%s %v: page %d is not where the offset index says", name, j, p)
							}
						}
					}
				}
			}
			if f.NumRows != rows {
				t.Fatalf("%s %v: %d rows, want %d", name, j, f.NumRows, rows)
			}
		}
	}
	t.Logf("%d chunks with offset indexes, %d nested leaves", indexed, nested)
	if nested == 0 || indexed == 0 {
		t.Fatal("no nested column, or no index")
	}
}

// What is no Parquet file, or asks for what is not there, is refused, and damage is an error.
func TestDF172ColumnsRefused(t *testing.T) {
	src, err := os.ReadFile(df172Fixtures(t)[0])
	mustOK(t, err)
	for name, f := range map[string]func() error{
		"short":   func() error { _, _, err := pqProject(4, df172Read(src), nil, nil); return err },
		"not one": func() error { _, _, err := pqProject(100, df172Read(src), nil, nil); return err },
		"column": func() error {
			_, _, err := pqProject(int64(len(src)), df172Read(src), []string{"none"}, nil)
			return err
		},
		"row group": func() error { _, _, err := pqProject(int64(len(src)), df172Read(src), nil, []int{99}); return err },
	} {
		if err := f(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, s := range []string{"3-1", "x", "1,1", "2,1", "-1", "1-", ",", "0-9999999"} {
		if g, err := parseRowGroups(s); err == nil {
			t.Errorf("row groups %q: %v", s, g)
		}
	}
	if g, err := parseRowGroups("0-2,7"); err != nil || !slices.Equal(g, []int{0, 1, 2, 7}) {
		t.Errorf("%v %v", g, err)
	}
}

// Whatever the footer says, the plan names only bytes of the source, or there is none.
func FuzzDF172Columns(f *testing.F) {
	for _, name := range df172Fixtures(f)[:8] {
		b, err := os.ReadFile(name)
		if err != nil {
			f.Fatal(err)
		}
		n := int(binary.LittleEndian.Uint32(b[len(b)-8:]))
		f.Add(b[len(b)-8-n:len(b)-8], uint16(n), uint8(1))
	}
	b, err := os.ReadFile("testdata/df172/pa_index.parquet")
	if err != nil {
		f.Fatal(err)
	}
	_, arrow, ok := bytes.Cut(b, []byte("ARROW:schema"))
	if i := bytes.Index(arrow, []byte("/////")); !ok || i < 0 {
		f.Fatal("no Arrow schema in the fixture")
	} else {
		arrow = arrow[i:]
	}
	arrow = arrow[:bytes.IndexFunc(arrow, func(r rune) bool { return r < '+' || r > 'z' })]
	if _, ok := pqArrowSchema(arrow, []int{1, 3}, 5); !ok {
		f.Fatal("the fixture's Arrow schema is not understood")
	}
	f.Add(arrow, uint16(0), uint8(0))
	f.Fuzz(func(t *testing.T, foot []byte, pad uint16, group uint8) {
		src := append([]byte("PAR1"), make([]byte, int(pad)*4)...)
		src = append(binary.LittleEndian.AppendUint32(append(src, foot...), uint32(len(foot))), "PAR1"...)
		groups := []int{int(group % 4)}
		if group > 127 {
			groups = nil
		}
		for _, keep := range [][]int{{0}, {1, 3}} {
			if out, ok := pqArrowSchema(foot, keep, 5); ok {
				if again, ok := pqArrowSchema(out, []int{0}, len(keep)); !ok || len(again) != len(out) {
					t.Fatal("a schema that was cut down is none")
				}
			}
		}
		ranges, size, err := pqProject(int64(len(src)), df172Read(src), nil, groups)
		if err != nil {
			return
		}
		for _, r := range ranges {
			if r.Source != nil && (r.Offset < 0 || *r.Length < 0 || r.Offset+*r.Length > int64(len(src))) {
				t.Fatalf("range %d+%d of %d bytes", r.Offset, *r.Length, len(src))
			}
		}
		if got := int64(len(df172Join(ranges, src))); got != size {
			t.Fatalf("%d bytes, planned %d", got, size)
		}
	})
}

// The commands against a server: a view keeps nothing of its source but shares its chunks, align changes no byte, a
// source that changes meanwhile is noticed, and a catalog that cannot be meant is refused before anything is written.
func TestDF172Views(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	cfg := df145Serve(t, s)
	raw := make([]byte, 5<<20)
	df172Fill(rand.New(rand.NewPCG(8, 172)), raw)
	_, err := s.PutObject("b", "a.h5", raw, "application/x-hdf5", map[string]string{"run": "7"})
	mustOK(t, err)
	catalog := `{"version":1,"refs":{".zgroup":"{\"zarr_format\":2}","v/.zarray":{"zarr_format":2},"v/0.0":["s3://b/a.h5",1000,300000],"v/0.1":["s3://b/a.h5",301000,1700],
		"v/1.0":["s3://b/a.h5",900001,700001],"v/1.1":"base64:AAEC","w/0":["s3://b/a.h5"]}}`
	refs, err := datasetCatalog([]byte(catalog))
	mustOK(t, err)
	al, err := datasetAlign(cfg, refs)
	mustOK(t, err)
	df172Stored(t, s, "a.h5", raw)
	_, man, err := s.HeadObject("b", "a.h5")
	mustOK(t, err)
	if al.Objects != 1 || al.Bytes != int64(len(raw)) || man.ContentType != "application/x-hdf5" || len(man.Metadata) != 1 || man.Metadata[0].Value != "7" {
		t.Fatalf("align: %+v %q %v", al, man.ContentType, man.Metadata)
	}
	again, err := datasetAlign(cfg, refs)
	mustOK(t, err)
	if !df172Retired && again.Reused != again.Bytes {
		t.Fatalf("a second align stored %d bytes", again.Bytes-again.Reused)
	}
	res, err := datasetZarr(cfg, refs, "b", "view/", 4)
	mustOK(t, err)
	if want := map[string][]byte{".zgroup": []byte(`{"zarr_format":2}`), "v/.zarray": []byte(`{"zarr_format":2}`), "v/0.0": raw[1000:301000], "v/0.1": raw[301000:302700],
		"v/1.0": raw[900001:1600002], "v/1.1": {0, 1, 2}, "w/0": raw}; res.Objects != len(want) {
		t.Fatalf("%+v", res)
	} else {
		for k, b := range want {
			df172Stored(t, s, "view/"+k, b)
		}
	}
	if literal := int64(17 + 17 + 3); !df172Retired && res.Bytes-res.Reused != literal {
		t.Fatalf("%d new bytes in the view, want %d", res.Bytes-res.Reused, literal)
	}
	mustOK(t, s.DeleteObject("b", "a.h5"))
	df172Stored(t, s, "view/v/1.0", raw[900001:1600002])
	for name, c := range map[string]string{
		"outside": `{"refs":{"a":["s3://b/view/v/1.1",1,3]}}`, "missing": `{"refs":{"a":["s3://b/none",1,3]}}`, "elsewhere": `{"refs":{"a":["https://example.org/x",1,3]}}`,
		"templates": `{"version":1,"templates":{"u":"x"},"refs":{}}`, "negative": `{"refs":{"a":["s3://b/view/w/0",-1,3]}}`, "name": `{"refs":{"../a":"x"}}`, "shape": `{"refs":{"a":["s3://b/view/w/0",1]}}`, "text": `[]`,
	} {
		refs, err := datasetCatalog([]byte(c))
		if err == nil {
			_, err = datasetZarr(cfg, refs, "b", "bad/", 2)
		}
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
		if _, _, err := s.HeadObject("b", "bad/a"); err == nil {
			t.Errorf("%s: something was written", name)
		}
	}
	// Columns, from a file of a real writer; the source changes between the look and the compose.
	pq, err := os.ReadFile(df172Fixtures(t)[0])
	mustOK(t, err)
	_, err = s.PutObject("b", "t.parquet", pq, "", nil)
	mustOK(t, err)
	f, err := repPQOpen(bytes.NewReader(pq), int64(len(pq)), repPQLimits{})
	mustOK(t, err)
	col := f.Columns[0].Path[0]
	_, err = datasetColumns(cfg, [2]string{"b", "t.parquet"}, [2]string{"b", "c.parquet"}, []string{col}, nil, nil)
	mustOK(t, err)
	_, got, err := s.GetObject("b", "c.parquet")
	mustOK(t, err)
	if f, err := repPQOpen(bytes.NewReader(got), int64(len(got)), repPQLimits{}); err != nil || len(f.Columns) != 1 {
		t.Fatalf("%v", err)
	}
	if _, err = datasetColumns(cfg, [2]string{"b", "t.parquet"}, [2]string{"b", "c.parquet"}, []string{col}, nil, map[string]string{"If-None-Match": "*"}); err == nil {
		t.Fatal("an object was replaced against the condition")
	}
	d, err := datasetOpen(cfg, "b", "t.parquet")
	mustOK(t, err)
	_, err = s.PutObject("b", "t.parquet", append(pq[:len(pq):len(pq)], 0), "", nil)
	mustOK(t, err)
	if _, err := d.read(0, 4); err == nil {
		t.Fatal("a range of another version was read")
	}
	if _, err := postCompose(cfg, &ComposeRequest{Version: 2, Bucket: "b", Key: "late", Sources: []ComposeSource{d.compose()}, CutAtRanges: true}, nil); err == nil {
		t.Fatal("another version was composed")
	}
}

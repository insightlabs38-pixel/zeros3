package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"testing"
)

type tocEntry2883 struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Size        int64  `json:"size"`
	Offset      int64  `json:"offset"`
	InnerOffset int64  `json:"innerOffset"`
	ChunkOffset int64  `json:"chunkOffset"`
	ChunkSize   int64  `json:"chunkSize"`
	Digest      string `json:"digest"`
	ChunkDigest string `json:"chunkDigest"`
}
type toc2883 struct {
	Version int            `json:"version"`
	Entries []tocEntry2883 `json:"entries"`
}
type tocRead2883 struct {
	src             io.ReaderAt
	size, requested int64
	calls           int
}

func (r *tocRead2883) span(lo, hi int64) ([]byte, error) {
	if lo < 0 || hi < lo || hi > r.size || hi-lo > 64<<20 {
		return nil, fmt.Errorf("invalid local span")
	}
	b := make([]byte, hi-lo)
	n, e := r.src.ReadAt(b, lo)
	r.requested += int64(n)
	r.calls++
	if e != nil && !(e == io.EOF && n == len(b)) {
		return nil, e
	}
	if n != len(b) {
		return nil, io.ErrUnexpectedEOF
	}
	return b, nil
}
func inflateOne2883(b []byte, limit int64) ([]byte, int, error) {
	rr := bytes.NewReader(b)
	z, e := gzip.NewReader(rr)
	if e != nil {
		return nil, 0, e
	}
	z.Multistream(false)
	p, e := io.ReadAll(io.LimitReader(z, limit+1))
	ce := z.Close()
	if e != nil {
		return nil, 0, e
	}
	if ce != nil {
		return nil, 0, ce
	}
	if int64(len(p)) > limit {
		return nil, 0, fmt.Errorf("bounded gzip span exceeded")
	}
	return p, len(b) - rr.Len(), nil
}
func digest2883(b []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(b)) }
func loadTOC2883(r *tocRead2883, want string) (toc2883, int64, error) {
	var out toc2883
	f, e := r.span(r.size-51, r.size)
	if e != nil {
		return out, 0, e
	}
	if !bytes.Equal(f[:3], []byte{0x1f, 0x8b, 8}) || f[3]&4 == 0 || binary.LittleEndian.Uint16(f[10:12]) != 26 || string(f[12:14]) != "SG" || binary.LittleEndian.Uint16(f[14:16]) != 22 || string(f[32:38]) != "STARGZ" {
		return out, 0, fmt.Errorf("not ordinary eStargz footer")
	}
	off, e := strconv.ParseInt(string(f[16:32]), 16, 64)
	if e != nil || off < 0 || off >= r.size-51 {
		return out, 0, fmt.Errorf("invalid TOC offset")
	}
	p, n, e := inflateOne2883(f, 0)
	if e != nil || n != len(f) || len(p) != 0 {
		return out, 0, fmt.Errorf("invalid empty footer")
	}
	b, e := r.span(off, r.size-51)
	if e != nil {
		return out, 0, e
	}
	p, n, e = inflateOne2883(b, 16<<20)
	if e != nil || n != len(b) {
		return out, 0, fmt.Errorf("invalid TOC member")
	}
	tr := tar.NewReader(bytes.NewReader(p))
	h, e := tr.Next()
	if e != nil || h.Name != "stargz.index.json" || h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > 16<<20 {
		return out, 0, fmt.Errorf("invalid TOC tar entry")
	}
	q, e := io.ReadAll(io.LimitReader(tr, h.Size+1))
	if e != nil || int64(len(q)) != h.Size || digest2883(q) != want {
		return out, 0, fmt.Errorf("TOC commitment mismatch")
	}
	if e = json.Unmarshal(q, &out); e != nil || out.Version != 1 {
		return out, 0, fmt.Errorf("invalid TOC schema")
	}
	return out, off, nil
}
func TestBacklogNativeSelectiveEStargzProof2883(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-estargz2875/layer.tar.gz")
	must(e)
	if digest2883(b) != "sha256:f9fce5140b577800f232be11f8f1b36a39e62d114f7c1cc9b584831f84529838" {
		t.Fatal("external actual layer pin")
	}
	z, e := gzip.NewReader(bytes.NewReader(b))
	must(e)
	p, e := io.ReadAll(io.LimitReader(z, 64<<20))
	must(e)
	must(z.Close())
	if digest2883(p) != "sha256:f36e52b0cf6ebe793537b1fc44b65f0b84fb94ab88b302f15549012cfaca7fcf" {
		t.Fatal("external actual layer DiffID")
	}
	tr := tar.NewReader(bytes.NewReader(p))
	oracle := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		must(e)
		if h.Typeflag == tar.TypeReg {
			d, e := io.ReadAll(tr)
			must(e)
			oracle[h.Name] = d
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("archive"))
	n, e := s.PutObject("archive", "alpine-esgz", b, "application/gzip", nil)
	must(e)
	m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
	must(e)
	rd := s.newManifestReaderAt(m)
	defer rd.close()
	r := &tocRead2883{src: rd, size: int64(len(b))}
	q, tocAt, e := loadTOC2883(r, "sha256:b2faf0099bac8d0eebb0f9df1044a7b5a765fc618bae420af0cb699e353494d7")
	must(e)
	meta := r.requested
	if meta != 8424 || len(q.Entries) != 511 {
		t.Fatal("exact actual metadata", meta, len(q.Entries))
	}
	size := map[string]int64{}
	starts := []int64{tocAt}
	for _, x := range q.Entries {
		if x.Type == "reg" {
			if _, ok := size[x.Name]; ok {
				t.Fatal("duplicate regular TOC")
			}
			size[x.Name] = x.Size
		}
		if x.Type == "reg" && x.Size > 0 || x.Type == "chunk" {
			starts = append(starts, x.Offset)
		}
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i] < starts[j] })
	starts = dedupInt642883(starts)
	type piece struct{ lo, n, start, end int64 }
	files := map[string][]piece{}
	cached := map[int64][]byte{}
	chunks := 0
	for _, x := range q.Entries {
		if x.Type != "reg" && x.Type != "chunk" {
			continue
		}
		sz, ok := size[x.Name]
		if !ok {
			t.Fatal("chunk names missing regular file")
		}
		if sz == 0 {
			continue
		}
		k := sort.Search(len(starts), func(i int) bool { return starts[i] > x.Offset })
		if k == len(starts) || x.Offset < 0 || x.Offset >= starts[k] || starts[k] > tocAt {
			t.Fatal("actual TOC span")
		}
		nn := x.ChunkSize
		if nn == 0 {
			nn = sz - x.ChunkOffset
		}
		if x.ChunkOffset < 0 || x.ChunkOffset >= sz || nn < 1 || nn > sz-x.ChunkOffset || x.InnerOffset < 0 {
			t.Fatal("actual TOC chunk shape")
		}
		data := cached[x.Offset]
		if data == nil {
			raw, e := r.span(x.Offset, starts[k])
			must(e)
			data, _, e = inflateOne2883(raw, 64<<20)
			must(e)
			cached[x.Offset] = data
		}
		if x.InnerOffset > int64(len(data)) || nn > int64(len(data))-x.InnerOffset {
			t.Fatal("actual chunk outside member")
		}
		d := data[x.InnerOffset : x.InnerOffset+nn]
		want := x.ChunkDigest
		if want == "" && x.ChunkOffset == 0 && nn == sz {
			want = x.Digest
		}
		if want == "" || digest2883(d) != want || !bytes.Equal(d, oracle[x.Name][x.ChunkOffset:x.ChunkOffset+nn]) {
			t.Fatal("exact verified file bytes", x.Name)
		}
		files[x.Name] = append(files[x.Name], piece{x.ChunkOffset, nn, x.Offset, starts[k]})
		chunks++
	}
	var names []string
	for name, parts := range files {
		sort.Slice(parts, func(i, j int) bool { return parts[i].lo < parts[j].lo })
		var pos int64
		for _, p := range parts {
			if p.lo != pos {
				t.Fatal("file chunks not exact coverage")
			}
			pos += p.n
		}
		if pos != size[name] || pos != int64(len(oracle[name])) {
			t.Fatal("file exact size")
		}
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) != 83 || chunks != 83 {
		t.Fatal("actual coverage", len(names), chunks)
	}
	sample := map[[2]int64]bool{}
	stride := max(1, len(names)/16)
	for i := 0; i < len(names) && len(sample) < 16; i += stride {
		for _, p := range files[names[i]] {
			sample[[2]int64{p.start, p.end}] = true
		}
	}
	// Actual native read of the same 16 unique selected spans, no whole scan.
	rd2 := s.newManifestReaderAt(m)
	defer rd2.close()
	sampleReader := &tocRead2883{src: rd2, size: int64(len(b))}
	_, _, e = loadTOC2883(sampleReader, "sha256:b2faf0099bac8d0eebb0f9df1044a7b5a765fc618bae420af0cb699e353494d7")
	must(e)
	for span := range sample {
		raw, e := sampleReader.span(span[0], span[1])
		must(e)
		data, _, e := inflateOne2883(raw, 64<<20)
		must(e)
		if !bytes.Equal(data, cached[span[0]]) {
			t.Fatal("native sample differs")
		}
	}
	t.Logf("actual native eStargz verified files=%d chunks=%d metadata=%d all native requested=%d calls=%d selected sample ranges=%d requested=%d calls=%d full=%d", len(names), chunks, meta, r.requested, r.calls, len(sample), sampleReader.requested, sampleReader.calls, len(b))
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func dedupInt642883(a []int64) []int64 {
	out := a[:0]
	for _, x := range a {
		if len(out) == 0 || out[len(out)-1] != x {
			out = append(out, x)
		}
	}
	return out
}

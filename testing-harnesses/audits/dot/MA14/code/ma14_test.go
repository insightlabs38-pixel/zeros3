package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var ma14Tag string
var ma14P listPartsPage
var ma14U listMultipartUploadsPage
var ma14Status int

func ma14Objects() *Store {
	return &Store{buckets: map[string]*bucketEntry{"audit": {}, "other": {}}, uploads: make(map[string]*multipartUpload)}
}

func ma14Parts(num, stride int) (*Store, *multipartUpload) {
	s := ma14Objects()
	u := &multipartUpload{uploadID: "upload", bucket: "audit", key: "object", parts: make(map[int]*multipartPart, num)}
	s.uploads[u.uploadID] = u
	for i := 1; i <= num; i++ {
		n := int(uint(i)*uint(stride)%uint(maxPartNumber) + 1)
		u.parts[n] = &multipartPart{partNumber: n, size: 64}
	}
	return s, u
}

func BenchmarkMA14Parts(b *testing.B) {
	for _, c := range []struct{ n, mark, cap int }{{24, 0, 24}, {128, 3, 9}, {4096, 0, 40}, {4096, 8000, 100}, {10000, 0, 1000}, {10000, 9900, 20}} {
		s, _ := ma14Parts(c.n, 7919)
		b.Run(fmt.Sprintf("%d-%d-%d", c.n, c.mark, c.cap), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma14P, _ = s.ListPartsPage("audit", "object", "upload", c.mark, c.cap)
			}
		})
	}
}

func ma14Uploads(n int) *Store {
	s := ma14Objects()
	for i := range n {
		bucket := "audit"
		if i%11 == 0 {
			bucket = "other"
		}
		key := fmt.Sprintf("prefix/g%04d/name %06d", i/40, i/2)
		if i%29 == 0 {
			key = fmt.Sprintf("prefix/direct%06d", i/2)
		}
		if i%47 == 0 {
			key = fmt.Sprintf("prefix/test::%d::entry é", i%7)
		}
		id := fmt.Sprintf("%08d", i)
		s.uploads[id] = &multipartUpload{bucket: bucket, key: key, uploadID: id}
	}
	return s
}

func BenchmarkMA14Uploads(b *testing.B) {
	for _, c := range []struct {
		name, p, delimiter, marker, id string
		n, cap                         int
	}{
		{"small-flat", "prefix/", "", "", "", 128, 100},
		{"medium-grouped", "prefix/", "/", "", "", 3000, 80},
		{"large-grouped", "prefix/", "/", "", "", 12000, 100},
		{"late-flat", "prefix/", "", "prefix/g0280/name 005610", "00011222", 12000, 100},
		{"late-grouped", "prefix/", "/", "prefix/g0280/name 005610", "00011222", 12000, 100},
		{"zero", "prefix/", "/", "", "", 12000, 0},
	} {
		s := ma14Uploads(c.n)
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma14U, _ = s.ListMultipartUploads("audit", c.p, c.delimiter, c.marker, c.id, c.cap)
			}
		})
	}
}

func ma14Tags(n int) []*multipartPart {
	parts := make([]*multipartPart, n)
	for i := range parts {
		sum := md5.Sum([]byte(strconv.Itoa(i + 1)))
		tag := hex.EncodeToString(sum[:])
		if i%3 == 0 {
			tag = strings.ToUpper(tag)
		}
		parts[i] = &multipartPart{partNumber: i + 1, etag: tag}
	}
	return parts
}

func BenchmarkMA14ETag(b *testing.B) {
	for _, n := range []int{1, 24, 256, 1024, 10000} {
		v := ma14Tags(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma14Tag, _ = multipartETag(v)
			}
		})
	}
}

func ma14Refs(n int) ([]chunkRef, int64) {
	out := make([]chunkRef, n)
	var size int64
	for i := range out {
		h := sha256.Sum256([]byte(strconv.Itoa(i)))
		r := int64(8192 + i%8192)
		out[i] = chunkRef{SHA256: hex.EncodeToString(h[:]), Length: r}
		size += r
	}
	return out, size
}

func ma14PageStore(t testing.TB) *Store {
	t.Helper()
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	s, err := openStoreWithFeatures(t.TempDir(), true, true, false, false, false, storeResearch{binary: true, multipartPages: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func BenchmarkMA14Pages(b *testing.B) {
	for _, n := range []int{128, 1025, 4103, 20000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := ma14PageStore(b)
			refs, size := ma14Refs(n)
			ref, e := s.writeJournalPartPages(refs, size)
			if e != nil {
				b.Fatal(e)
			}
			b.ReportAllocs()
			for b.Loop() {
				ma14Tag, e = s.writeJournalPartPages(refs, size)
				if e != nil {
					b.Fatal(e)
				}
			}
			if ma14Tag != ref {
				b.Fatal("changed page root")
			}
		})
	}
}

func ma14XML(n int) []byte {
	var b strings.Builder
	b.WriteString("<CompleteMultipartUpload>")
	for i := range n {
		fmt.Fprintf(&b, "<Part><PartNumber>%d</PartNumber><ETag>item-%d</ETag></Part>", i+1, i)
	}
	b.WriteString("</CompleteMultipartUpload>")
	return []byte(b.String())
}

func BenchmarkMA14XML(b *testing.B) {
	s := NewServer(ma14Objects(), Credentials{}, "us-east-1")
	r := httptest.NewRequest(http.MethodPost, "/audit/object", nil)
	for _, n := range []int{1, 32, 256, 1000} {
		body := ma14XML(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w := httptest.NewRecorder()
				s.handleCompleteMultipartUpload(w, r, "audit", "object", "absent", body, payloadCheck{})
				ma14Status = w.Code
			}
			if ma14Status != 404 {
				b.Fatal(ma14Status)
			}
		})
	}
}

func TestMA14Parts(t *testing.T) {
	for _, n := range []int{0, 24, 127, 128, 513, 4096, 10000} {
		s, u := ma14Parts(n, 7919)
		want := make([]int, 0, len(u.parts))
		for k := range u.parts {
			want = append(want, k)
		}
		slices.Sort(want)
		for _, mark := range []int{-1, 0, 63, 64, 127, 128, 2500, 8100, 9999, 10000, 10001} {
			for _, limit := range []int{-1, 0, 1, 15, 127, 1000, 11000} {
				p, e := s.ListPartsPage("audit", "object", "upload", mark, limit)
				if e != nil {
					t.Fatal(e)
				}
				g := make([]int, 0)
				for _, w := range want {
					if w > mark && limit > 0 {
						g = append(g, w)
					}
				}
				tr := len(g) > limit && limit > 0
				next := 0
				if tr {
					g = g[:limit]
					next = g[len(g)-1]
				}
				if len(g) != len(p.parts) || p.truncated != tr || p.nextPartNumberMarker != next {
					t.Fatalf("%d %d %d %d %v %d", n, mark, limit, len(p.parts), p.truncated, p.nextPartNumberMarker)
				}
				for i, v := range g {
					if p.parts[i] != u.parts[v] {
						t.Fatal("bad part order", i, v)
					}
				}
			}
		}
	}
}

func TestMA14ETag(t *testing.T) {
	for _, n := range []int{0, 1, 23, 1024, 10000} {
		p := ma14Tags(n)
		var joined []byte
		for _, part := range p {
			b, e := hex.DecodeString(part.etag)
			if e != nil {
				t.Fatal(e)
			}
			joined = append(joined, b...)
		}
		want := fmt.Sprintf("%x-%d", md5.Sum(joined), n)
		got, e := multipartETag(p)
		if got != want || e != nil {
			t.Fatalf("%d: %s/%v != %s", n, got, e, want)
		}
	}
}
func TestMA14Pages(t *testing.T) {
	s := ma14PageStore(t)
	for _, n := range []int{128, 1024, 1025, 3279} {
		refs, size := ma14Refs(n)
		id, err := s.writeJournalPartPages(refs, size)
		if err != nil {
			t.Fatal(err)
		}
		root := binary.LittleEndian.AppendUint32([]byte("ZPTI"), uint32(n))
		for chunk := range slices.Chunk(refs, 1024) {
			raw := binary.LittleEndian.AppendUint32([]byte("ZPTL"), uint32(len(chunk)))
			for _, ref := range chunk {
				b, _ := hex.DecodeString(ref.SHA256)
				raw = append(raw, b...)
				raw = binary.LittleEndian.AppendUint32(raw, uint32(ref.Length))
			}
			sh := sha256.Sum256(raw)
			base := hex.EncodeToString(sh[:])
			got, e := os.ReadFile(filepath.Join(s.root, "journal", "multipart-pages", base))
			if e != nil || !bytes.Equal(got, raw) {
				t.Fatal("leaf mismatch", n, e)
			}
			root = append(root, sh[:]...)
		}
		h := sha256.Sum256(root)
		if id != hex.EncodeToString(h[:]) {
			t.Fatal("root digest mismatch", n)
		}
		got, err := s.multipartPageRefs(id, nil, size)
		if err != nil || !slices.Equal(got, refs) {
			t.Fatal("replay differs", n, err)
		}
	}
}

func TestMA14Uploads(t *testing.T) {
	s := ma14Uploads(740)
	for _, delim := range []string{"", "/", "::", ":", "é"} {
		all, e := s.ListMultipartUploads("audit", "prefix/", delim, "", "", 10000)
		if e != nil {
			t.Fatal(e)
		}
		for _, limit := range []int{1, 4, 17, 111} {
			k, id := "", ""
			var upload []*multipartUpload
			var cp []string
			for page := 0; page < 2000; page++ {
				g, e := s.ListMultipartUploads("audit", "prefix/", delim, k, id, limit)
				if e != nil {
					t.Fatal(e)
				}
				upload = append(upload, g.uploads...)
				cp = append(cp, g.commonPrefixes...)
				if !g.truncated {
					break
				}
				if g.nextKeyMarker < k || g.nextKeyMarker == k && g.nextUploadIDMarker <= id {
					t.Fatal("cursor not advancing", delim, limit, k, id)
				}
				k, id = g.nextKeyMarker, g.nextUploadIDMarker
			}
			if !slices.Equal(upload, all.uploads) || !slices.Equal(cp, all.commonPrefixes) {
				t.Fatal("whole traversal disagrees with single page", delim, limit)
			}
		}
	}
}

func TestMA14XML(t *testing.T) {
	for _, body := range [][]byte{
		ma14XML(1024),
		[]byte("<CompleteMultipartUpload xmlns=\"http://s3.amazonaws.com/doc/2006-03-01/\"><Part><PartNumber> 0001 </PartNumber><ETag>&quot;abc&amp;é&quot;</ETag></Part><Part><PartNumber>2</PartNumber></Part></CompleteMultipartUpload>"),
	} {
		var candidate completeMultipartUploadXML
		if err := xml.Unmarshal(body, &candidate); err != nil {
			t.Fatal(err)
		}
		var plain struct {
			Part []struct {
				PartNumber int
				ETag       string
			}
		}
		if err := xml.Unmarshal(body, &plain); err != nil {
			t.Fatal(err)
		}
		if len(candidate.Part) != len(plain.Part) {
			t.Fatal("lost XML rows")
		}
		for i, p := range plain.Part {
			if q := candidate.Part[i]; q.PartNumber != p.PartNumber || q.ETag != p.ETag {
				t.Fatal("different row", i, q, p)
			}
		}
	}
}

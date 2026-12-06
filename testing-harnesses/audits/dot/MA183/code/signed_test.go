package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func ma183Body(t *testing.T, family string, n int) []byte {
	t.Helper()
	b := make([]byte, n)
	if family == "zero" {
		return b
	}
	input, e := os.ReadFile(filepath.Join(os.Getenv("LR119_CORPUS"), "curl-8.13.0.tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < len(b); i += len(input) {
		copy(b[i:], input)
	}
	return b
}
func ma183Cut(t *testing.T, b []byte, want int) int {
	t.Helper()
	c := newCDCChunker(bytes.NewReader(b))
	defer c.release()
	n := 0
	for n < want {
		view, e := c.nextView()
		if e != nil {
			t.Fatal(e)
		}
		n += len(view)
	}
	return n
}
func ma183Stage(t *testing.T, c *df20Client, key string, b []byte, cuts []int) (string, []byte, string) {
	t.Helper()
	data, _, e := c.do("POST", "/b/"+key+"?uploads", nil)
	if e != nil {
		t.Fatal(e)
	}
	var init initiateMultipartUploadResult
	if e = xml.Unmarshal(data, &init); e != nil {
		t.Fatal(e)
	}
	if init.UploadId == "" {
		t.Fatal("missing upload ID")
	}
	id := url.QueryEscape(init.UploadId)
	var upload []completedPartXML
	var pieces [][]byte
	a := 0
	for i, z := range append(cuts, len(b)) {
		part := b[a:z]
		a = z
		_, h, e := c.do("PUT", fmt.Sprintf("/b/%s?partNumber=%d&uploadId=%s", key, i+1, id), part)
		if e != nil {
			t.Fatal(e)
		}
		upload = append(upload, completedPartXML{PartNumber: i + 1, ETag: h.Get("ETag")})
		pieces = append(pieces, part)
	}
	request, e := xml.Marshal(completeMultipartUploadXML{Part: upload})
	if e != nil {
		t.Fatal(e)
	}
	return "/b/" + key + "?uploadId=" + id, request, manualMultipartETag(pieces)
}
func TestMA183SignedMultipartPanel(t *testing.T) {
	for _, shape := range []string{"real-aligned", "real-shift", "zero-shift"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			c, stop := newDF20Client(t, s, 1)
			defer stop()
			family := "real"
			if shape == "zero-shift" {
				family = "zero"
			}
			b := ma183Body(t, family, 48<<20)
			c1, c2 := ma183Cut(t, b, 16<<20), ma183Cut(t, b, 32<<20)
			if shape != "real-aligned" {
				c1 += 47
				c2 += 123
			}
			if e = c.put("single", b, 0); e != nil {
				t.Fatal(e)
			}
			_, want := repManifestOf(t, s, "b", "single")
			for rep := range 5 {
				key := fmt.Sprintf("complete-%02d", rep)
				endpoint, request, etag := ma183Stage(t, c, key, b, []int{c1, c2})
				at := time.Now()
				res, _, e := c.do("POST", endpoint, request)
				elapsed := time.Since(at).Nanoseconds()
				if e != nil || !bytes.Contains(res, []byte(etag)) {
					t.Fatal("completion changed", e)
				}
				_, got := repManifestOf(t, s, "b", key)
				if got.ObjectSHA256 != want.ObjectSHA256 || !slices.Equal(got.Chunks, want.Chunks) {
					t.Fatal("manifest identity changed")
				}
				if rep == 0 {
					payload, h, e := c.do("GET", "/b/"+key, nil)
					if e != nil || !bytes.Equal(payload, b) || !bytes.Contains([]byte(h.Get("ETag")), []byte(etag)) {
						t.Fatal("signed GET mismatch", e)
					}
				}
				fmt.Printf("MA183SIGNED %s %d %d %d\n", shape, rep, len(got.Chunks), elapsed)
			}
		})
	}
}
func TestMA183CandidateKeepsBoundaryAndSHAWithoutKnownHints(t *testing.T) {
	b := bytes.Repeat([]byte("zero dependency stable upload proof \x00"), 40000)
	a := &ma183ObserveSink{}
	q, e := (&Store{}).ingestPipelinedTo(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))}, a)
	if e != nil {
		t.Fatal(e)
	}
	want := sha256.Sum256(b)
	if q.objSHA256 != want || q.size != int64(len(b)) || !a.flush || a.n != len(b) {
		t.Fatal("ordinary ingest changed")
	}
}

type ma183ObserveSink struct {
	n     int
	flush bool
}

func (s *ma183ObserveSink) Put(_ [32]byte, b []byte) error { s.n += len(b); return nil }
func (s *ma183ObserveSink) Flush() error                   { s.flush = true; return nil }
func (*ma183ObserveSink) Abort()                           {}

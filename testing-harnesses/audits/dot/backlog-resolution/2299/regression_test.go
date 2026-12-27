package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type amrRange2299 struct {
	Level, Box     int
	Field          string
	Offset, Length int64
	SHA            string
}
type amrFile2299 struct {
	Archive, ArchiveSHA, Member string
	Bytes                       int64
	SHA                         string
	Ranges                      []amrRange2299
}

func TestBacklogNativeAMRFieldRanges2299(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2299/catalog.json")
	must(e)
	var cat []amrFile2299
	must(json.Unmarshal(raw, &cat))
	// JSON key is archive_sha, match through a separate exact archive receipt.
	archives := map[string][]byte{}
	members := map[string][]byte{}
	expected := map[string]string{"RT_particles.tar.gz": "69f7a96dbc8fad60defc03f1a2e864de4ffbf5d881d7cac2c8727ae317e0a24f", "castro_sedov_2d_cyl_in_cart_plt00150.tar.gz": "8b73a37a0503dba593af65f8bf16dfcc11ac825d671f11e5a364a2dee63c9047", "nyx_small.tar.gz": "1eefb443c2de6d9c6f4546bb87e1bde89ae98adb97c860a6065ac3177ecf1127"}
	for _, f := range cat {
		if archives[f.Archive] != nil {
			continue
		}
		dir := "/tmp/zs-resume/studies/2297/fixtures"
		if f.Archive == "RT_particles.tar.gz" {
			dir = "/tmp/zs-resume/studies/2294/fixtures"
		}
		b, e := os.ReadFile(filepath.Join(dir, f.Archive))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != expected[f.Archive] {
			t.Fatal("actual producer")
		}
		archives[f.Archive] = b
		gz, e := gzip.NewReader(bytes.NewReader(b))
		must(e)
		tr := tar.NewReader(gz)
		for {
			h, e := tr.Next()
			if e == io.EOF {
				break
			}
			must(e)
			if h.Typeflag == tar.TypeReg && bytes.Contains([]byte(h.Name), []byte("/Cell_D_")) {
				x, e := io.ReadAll(tr)
				must(e)
				members[h.Name] = x
			}
		}
		must(gz.Close())
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("amr"))
	cred := Credentials{AccessKeyID: "LOCAL2299", SecretAccessKey: "NativeAMRLocalRead"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	for i, f := range cat {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			p := members[f.Member]
			if int64(len(p)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(p)) != f.SHA {
				t.Fatal("actual member digest", f.Member)
			}
			oldKey, newKey := fmt.Sprintf("raw-%d", i), fmt.Sprintf("cut-%d", i)
			en, e := s.PutObject("amr", oldKey, p, "application/octet-stream", nil)
			must(e)
			src := ComposeSource{Bucket: "amr", Key: oldKey, Version: en.manifestUUID, ETag: en.etag}
			var ranges []ComposeRange
			var pos int64
			zero := 0
			add := func(n int64) {
				if n > 0 {
					nn := n
					ranges = append(ranges, ComposeRange{Source: &zero, Offset: pos, Length: &nn})
					pos += n
				}
			}
			for _, r := range f.Ranges {
				if r.Offset < pos || r.Offset+r.Length > f.Bytes || r.Length <= 0 {
					t.Fatal("field geometry")
				}
				add(r.Offset - pos)
				add(r.Length)
			}
			add(f.Bytes - pos)
			n := f.Bytes
			res, e := s.Compose(context.Background(), ComposeRequest{Version: 2, Bucket: "amr", Key: newKey, Sources: []ComposeSource{src}, Ranges: ranges, CutAtRanges: true, Size: &n, SHA256: f.SHA})
			must(e)
			if len(res.Sources) != 1 || res.Sources[0].Version != en.manifestUUID || res.Size != f.Bytes {
				t.Fatal("exact source receipt", res)
			}
			var costs [2]int64
			var piecesN [2]int
			var unique [2]int64
			for arm, key := range []string{oldKey, newKey} {
				_, m, e := s.HeadObject("amr", key)
				must(e)
				pieces, e := chunkPieces(m)
				must(e)
				piecesN[arm] = len(pieces)
				seen := map[[32]byte]bool{}
				for _, x := range pieces {
					if !seen[x.SHA] {
						seen[x.SHA] = true
						unique[arm] += x.Len
					}
				}
				_, whole, e := s.GetObject("amr", key)
				must(e)
				if !bytes.Equal(whole, p) {
					t.Fatal("full exact")
				}
				for _, r := range f.Ranges {
					response, b, e := cfg.signAndDo(t.Context(), http.MethodGet, syncObjectPath("amr", key), nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", r.Offset, r.Offset+r.Length-1)})
					must(e)
					if response.StatusCode != 206 || int64(len(b)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA {
						t.Fatal("exact signed field", r.Field)
					}
					var at int64
					for _, x := range pieces {
						end := at + x.Len
						if end > r.Offset && at < r.Offset+r.Length {
							costs[arm] += x.Len
						}
						at = end
					}
				}
			}
			t.Logf("actual %s bytes=%d fields=%d ordinary_chunks=%d aligned_chunks=%d ordinary_unique_logical=%d aligned_unique_logical=%d ordinary_intersect_full_chunk_upper=%d aligned_intersect_full_chunk_upper=%d reused=%d", f.Member, f.Bytes, len(f.Ranges), piecesN[0], piecesN[1], unique[0], unique[1], costs[0], costs[1], res.Reused)
		})
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

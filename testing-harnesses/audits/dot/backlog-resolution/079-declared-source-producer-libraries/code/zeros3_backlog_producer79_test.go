package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type producer79Receipt struct {
	Data, Recipe, SHA256 string
	Bytes                int64
}

func producer79Read(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	_, m, e := s.HeadObject("producer", key)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(want)
	etag := md5.Sum(want)
	if m.TotalLength != int64(len(want)) || m.ObjectSHA256 != hex.EncodeToString(sum[:]) || m.ETag != hex.EncodeToString(etag[:]) {
		t.Fatal("manifest differs")
	}
	pr := rand.New(rand.NewPCG(79, uint64(len(want))))
	ranges := []byteRange{{0, int64(len(want)) - 1}, {0, min(127, int64(len(want))-1)}}
	for i := 0; i < 7; i++ {
		o := pr.Int64N(int64(len(want)))
		n := min(1+pr.Int64N(8192), int64(len(want))-o)
		ranges = append(ranges, byteRange{o, o + n - 1})
	}
	for _, rg := range ranges {
		rd := s.openObjectReader(m, rg)
		var b []byte
		for {
			p, e := rd.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				rd.close()
				t.Fatal(e)
			}
			b = append(b, p...)
		}
		rd.close()
		if !bytes.Equal(b, want[rg.start:rg.end+1]) {
			t.Fatalf("read %s %v differs", key, rg)
		}
	}
}
func TestBacklogProducer79(t *testing.T) {
	root := os.Getenv("ZEROS3_PRODUCER79_ROOT")
	if root == "" {
		t.Fatal("supply generated producer directory")
	}
	files, e := filepath.Glob(filepath.Join(root, "*/receipt.json"))
	if e != nil || len(files) < 28 {
		t.Fatalf("producer receipts %d %v", len(files), e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("producer"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	stored := map[string][]byte{}
	for i, p := range files {
		func() {
			var r producer79Receipt
			raw, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			if e = json.Unmarshal(raw, &r); e != nil {
				t.Fatal(e)
			}
			folder := filepath.Dir(p)
			key := filepath.Base(folder)
			want, e := os.ReadFile(filepath.Join(folder, r.Data))
			if e != nil {
				t.Fatal(e)
			}
			sum := sha256.Sum256(want)
			if hex.EncodeToString(sum[:]) != r.SHA256 || int64(len(want)) != r.Bytes {
				t.Fatal("producer receipt differs")
			}
			raw, e = os.ReadFile(filepath.Join(folder, r.Recipe))
			if e != nil {
				t.Fatal(e)
			}
			var sp SourceSpec
			if e = json.Unmarshal(raw, &sp); e != nil {
				t.Fatal(e)
			}
			rec, e := sp.recipe()
			if e != nil {
				t.Fatalf("%s recipe: %v", key, e)
			}
			got := make([]byte, rec.size)
			if e = rec.read(got, 0, nil); e != nil || !bytes.Equal(want, got) {
				t.Fatalf("%s native bytes differ: %v", key, e)
			}
			req := sourceRequest{Version: srcVersionAPI, Bucket: "producer", Key: key, SHA256: r.SHA256, Source: sp, Adopt: i%2 == 1}
			var before manifestV1
			if req.Adopt {
				if _, e = producer79Put(s, "producer", key, want); e != nil {
					t.Fatal(e)
				}
				_, before, e = s.HeadObject("producer", key)
				if e != nil {
					t.Fatal(e)
				}
			} else {
				req.ContentType = "application/x-npy"
			}
			server := httptest.NewServer(NewServer(s, creds, defaultRegion))
			defer server.Close()
			cfg := syncClientConfig{Endpoint: server.URL, Bucket: "producer", Key: key, Region: defaultRegion, Creds: creds}
			out, e := postSource(cfg, &req)
			if e != nil {
				t.Fatalf("%s declaration: %v", key, e)
			}
			if req.Adopt {
				_, after, e := s.HeadObject("producer", key)
				if e != nil || after.ManifestUUID != before.ManifestUUID {
					t.Fatal("adopt altered version", e)
				}
			}
			producer79Read(t, s, key, want)
			again, e := postSource(cfg, &req)
			if e != nil || again.VersionID != out.VersionID || !again.Unchanged {
				t.Fatalf("idempotent %s %v", key, e)
			}
			stored[key] = want
			t.Logf("name=%s bytes=%d sha=%s stored=%s source_bytes=%d adopt=%v", key, len(want), r.SHA256, out.Stored, out.SourceBytes, req.Adopt)
		}()
	}
	if r, e := s.Verify(true); e != nil || !r.OK() {
		t.Fatalf("deep verify: %v %v", e, r.Issues)
	}
	s.Close()
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for key, want := range stored {
		producer79Read(t, s, key, want)
	}
	if r, e := s.Verify(true); e != nil || !r.OK() {
		t.Fatalf("reopened deep verify: %v %v", e, r.Issues)
	}
}

func producer79Put(s *Store, bucket, key string, body []byte) (*objectEntry, error) {
	defer s.beginOp()()
	if e := s.HeadBucket(bucket); e != nil {
		return nil, e
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(bucket, key, ing, "application/x-npy", nil, putCondition{})
}

package main

import (
	"archive/tar"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type lr118Asset struct {
	name string
	body []byte
	sum  [32]byte
}
type lr118Page struct {
	sum  [32]byte
	data []byte
}

func lr118Release(t *testing.T, root, name string) []lr118Asset {
	t.Helper()
	f, e := os.Open(filepath.Join(root, name))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	var out []lr118Asset
	for {
		hdr, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		_, key, ok := strings.Cut(hdr.Name, "/")
		if !ok || key == "" || hdr.Typeflag != tar.TypeReg || hdr.Size < 0 || hdr.Size > 8<<20 || path.Clean(key) != key || strings.HasPrefix(key, "../") {
			continue
		}
		b, e := io.ReadAll(tr)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, lr118Asset{key, b, sha256.Sum256(b)})
	}
	slices.SortFunc(out, func(a, b lr118Asset) int { return strings.Compare(a.name, b.name) })
	return out
}
func lr118Capture(t *testing.T, s *Store, prev map[string][32]byte, items []lr118Asset, snap string) (map[string][32]byte, []lr118Page) {
	t.Helper()
	next := make(map[string][32]byte, len(items))
	for _, f := range items {
		next[f.name] = f.sum
		if old, ok := prev[f.name]; ok && old == f.sum {
			continue
		}
		ty := mime.TypeByExtension(filepath.Ext(f.name))
		if ty == "" {
			ty = "application/octet-stream"
		}
		if _, e := s.PutObject("release", f.name, f.body, ty, nil); e != nil {
			t.Fatal(e)
		}
	}
	for key := range prev {
		if _, ok := next[key]; !ok {
			if e := s.DeleteObject("release", key); e != nil {
				t.Fatal(e)
			}
		}
	}
	rows, e := s.captureSnapshotEntries("release", "")
	if e != nil {
		t.Fatal(e)
	}
	d := snapshotDescriptorV1{SnapshotID: snap, SnapshotFormatVersion: snapshotFormatVersion, SourceBucket: "release", CreatedAt: time.Unix(118000, 0).UTC(), Entries: rows}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
	if e != nil {
		t.Fatal(e)
	}
	var pages []lr118Page
	var readErr error
	if _, _, e = s.decodeStoredSnapshot(raw, func(k [32]byte) {
		if readErr != nil {
			return
		}
		b, e := readBoundedFile(filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(k[:])), metaPageLimit)
		if e != nil {
			readErr = e
			return
		}
		pages = append(pages, lr118Page{k, b})
	}); e != nil || readErr != nil {
		t.Fatal(e, readErr)
	}
	return next, pages
}
func lr118Dict(pages []lr118Page) []byte {
	var d []byte
	for _, p := range pages {
		if len(p.data) < metaPageHeader || p.data[4] != 0 {
			continue
		}
		amount := min(2048, len(p.data))
		d = append(d, p.data[:amount]...)
		if len(d) >= 32<<10 {
			return d[len(d)-(32<<10):]
		}
	}
	return d
}
func lr118Price(t *testing.T, family string, fresh []lr118Page, dict []byte) {
	t.Helper()
	var rawBytes int
	for _, p := range fresh {
		rawBytes += len(p.data)
	}
	for _, spec := range []struct {
		name  string
		level int
		dict  []byte
	}{{"huffman", flate.HuffmanOnly, nil}, {"speed", flate.BestSpeed, nil}, {"default", flate.DefaultCompression, nil}, {"dict256", flate.DefaultCompression, dict[:min(len(dict), 256)]}, {"dict1024", flate.DefaultCompression, dict[:min(len(dict), 1024)]}, {"dict4096", flate.DefaultCompression, dict[:min(len(dict), 4096)]}, {"older-dict", flate.DefaultCompression, dict}} {
		var out bytes.Buffer
		var w *flate.Writer
		var e error
		if spec.dict == nil {
			w, e = flate.NewWriter(&out, spec.level)
		} else {
			w, e = flate.NewWriterDict(&out, spec.level, spec.dict)
		}
		if e != nil {
			t.Fatal(e)
		}
		bytesOnDisk, kept := 0, 0
		var encodedNanos, decodedNanos int64
		for _, p := range fresh {
			out.Reset()
			w.Reset(&out)
			mark := time.Now()
			if _, e = w.Write(p.data); e != nil {
				t.Fatal(e)
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			encodedNanos += time.Since(mark).Nanoseconds()
			if (out.Len()+8)*100 > 95*len(p.data) {
				bytesOnDisk += len(p.data)
				continue
			}
			bytesOnDisk += out.Len() + 8
			kept++
			mark = time.Now()
			r := flate.NewReaderDict(bytes.NewReader(out.Bytes()), spec.dict)
			got, e := io.ReadAll(io.LimitReader(r, metaPageLimit+1))
			r.Close()
			decodedNanos += time.Since(mark).Nanoseconds()
			if e != nil || !bytes.Equal(got, p.data) || sha256.Sum256(got) != p.sum {
				t.Fatal("codec changed page bytes", e)
			}
		}
		fmt.Printf("LR118CODEC %s %s %d %d %d %d %d %d %d\n", family, spec.name, len(fresh), rawBytes, kept, bytesOnDisk, len(spec.dict), encodedNanos, decodedNanos)
	}
}
func TestLR118ReleaseNativePageCodecs(t *testing.T) {
	root := os.Getenv("LR118_CORPUS")
	if root == "" {
		t.Fatal("set LR118_CORPUS to pinned LR110 artifacts")
	}
	pairs := [][3]string{
		{"jq", "jq-jq-1.7.1.tgz", "jq-jq-1.8.1.tgz"}, {"cmark", "cmark-0.31.0.tgz", "cmark-0.31.1.tgz"},
		{"lz4", "lz4-v1.9.4.tgz", "lz4-v1.10.0.tgz"}, {"litestream", "litestream-v0.3.12.tgz", "litestream-v0.3.13.tgz"},
	}
	if os.Getenv("LR118_CONFIRM") == "1" {
		pairs = [][3]string{{"curl", "curl-8.12.1.tar.gz", "curl-8.13.0.tar.gz"}, {"libarchive", "libarchive-v3.7.8.tgz", "libarchive-v3.8.1.tgz"}}
	}
	for _, pair := range pairs {
		t.Run(pair[0], func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("release"); e != nil {
				t.Fatal(e)
			}
			if e = s.enableSnapshotPages(); e != nil {
				t.Fatal(e)
			}
			key := sha256.Sum256([]byte("LR118 fixed release page boundaries"))
			if e = os.WriteFile(filepath.Join(s.root, "journal", "metadata-page-key"), key[:], 0600); e != nil {
				t.Fatal(e)
			}
			first, older := lr118Capture(t, s, nil, lr118Release(t, root, pair[1]), "06600000-0000-7000-8000-000000000001")
			next, newer := lr118Capture(t, s, first, lr118Release(t, root, pair[2]), "06600000-0000-7000-8000-000000000002")
			seen := map[[32]byte]bool{}
			for _, p := range older {
				seen[p.sum] = true
			}
			fresh := make([]lr118Page, 0, len(newer))
			for _, p := range newer {
				if !seen[p.sum] {
					fresh = append(fresh, p)
				}
			}
			fmt.Printf("LR118RELEASE %s %d %d %d %d %d\n", pair[0], len(first), len(next), len(older), len(newer), len(fresh))
			lr118Price(t, pair[0], fresh, lr118Dict(older))
			lr118GroupPrice(t, pair[0], fresh)
		})
	}
}

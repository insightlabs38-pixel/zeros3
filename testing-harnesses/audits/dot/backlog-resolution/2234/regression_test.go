package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
)

type tocEntry2234 struct {
	Name        string
	Type        string
	Digest      string
	ChunkDigest string
	Size        int64
	Offset      int64
}

func TestBacklogNativeLegacyZstdChunked2234(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/oci-fixtures/"
	zname := "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	m, e := os.ReadFile(root + "e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6.json")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(m)) != "e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6" {
		t.Fatal("manifest")
	}
	doc, e := parseOCIDoc(m, "application/vnd.oci.image.manifest.v1+json")
	must(e)
	if len(doc.Layers) != 1 {
		t.Fatal("layer")
	}
	desc := doc.Layers[0]
	sum, ok := parseOCIDigest(desc.Digest)
	if !ok {
		t.Fatal("digest")
	}
	raw, e := os.ReadFile(root + zname + ".zst")
	must(e)
	if sha256.Sum256(raw) != sum || int64(len(raw)) != desc.Size {
		t.Fatal("offline exact raw")
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	cred := Credentials{AccessKeyID: "LOCAL2234", SecretAccessKey: "ExactLegacyTOC"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	rt, e := s.FileTreeCreate()
	must(e)
	p := ociBlobDir + zname
	ap, e := s.FileTreeApply(rt.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
		if e := fn(1, &FileTreeOp{Op: "mkdir", Path: path.Dir(p), All: true}); e != nil {
			return e
		}
		return fn(2, &FileTreeOp{Op: "put", Path: p, Data: raw})
	})
	must(e)
	c, e := newOCIClient(ociConfig{Peer: peer, Tree: rt.Tree, Dir: t.TempDir(), CacheBytes: 0, Log: io.Discard})
	must(e)
	b, e := c.blob(ctx, ap.Root.Gen, sum, false)
	must(e)
	defer b.close()
	if b.file == nil {
		t.Fatal("raw blob")
	}
	var bytesRead int64
	var calls int
	at := func(a, z int64) ([]byte, error) {
		if a < 0 || z < a || z > desc.Size {
			return nil, fmt.Errorf("range")
		}
		var out bytes.Buffer
		e := c.stream(ctx, b.file, a, z, &out)
		bytesRead += int64(out.Len())
		calls++
		if int64(out.Len()) != z-a {
			return nil, fmt.Errorf("short native range")
		}
		return out.Bytes(), e
	}
	footer, e := at(desc.Size-48, desc.Size)
	must(e)
	if binary.LittleEndian.Uint32(footer) != 0x184d2a50 || binary.LittleEndian.Uint32(footer[4:]) != 40 || string(footer[40:]) != "GnUlInUx" {
		t.Fatal("legacy footer")
	}
	off, n, plain, typ := binary.LittleEndian.Uint64(footer[8:]), binary.LittleEndian.Uint64(footer[16:]), binary.LittleEndian.Uint64(footer[24:]), binary.LittleEndian.Uint64(footer[32:])
	if off < 8 || off > uint64(desc.Size) || n > uint64(desc.Size)-off || off+n != uint64(desc.Size)-48 || typ != 1 || plain > ociMaxManifest || fmt.Sprint(off) != desc.Annotations["io.containers.zstd-chunked.manifest-position"] {
		t.Fatal("footer geometry")
	}
	head, e := at(int64(off-8), int64(off))
	must(e)
	if binary.LittleEndian.Uint32(head) != 0x184d2a50 || uint64(binary.LittleEndian.Uint32(head[4:])) != n {
		t.Fatal("manifest span")
	}
	enc, e := at(int64(off), int64(off+n))
	must(e)
	var toc bytes.Buffer
	lim := repZstdLimits()
	lim.MaxTotalDecoded = int64(plain)
	lim.MaxFrameDecoded = int64(plain)
	_, e = repZSDecodePlain(bytes.NewReader(enc), &toc, lim)
	must(e)
	sha := fmt.Sprintf("sha256:%x", sha256.Sum256(toc.Bytes()))
	if uint64(toc.Len()) != plain || sha != desc.Annotations["io.containers.zstd-chunked.manifest-checksum"] || sha != desc.Annotations["containerd.io/snapshot/stargz/toc.digest"] {
		t.Fatal("manifest anchored toc")
	}
	metadata := bytesRead
	var ix struct {
		Version int
		Entries []tocEntry2234
	}
	must(json.Unmarshal(toc.Bytes(), &ix))
	if ix.Version != 1 {
		t.Fatal("TOC version")
	}
	var regs []tocEntry2234
	var offsets []int64
	seen := map[string]bool{}
	for _, x := range ix.Entries {
		if seen[x.Name] {
			t.Fatal("duplicate TOC path")
		}
		seen[x.Name] = true
		if x.Type == "chunk" {
			t.Fatal("fixture unexpectedly chunked")
		}
		if x.Type == "reg" {
			regs = append(regs, x)
			if x.Size > 0 {
				if x.Offset < 0 || uint64(x.Offset) >= off-8 {
					t.Fatal("bad offset")
				}
				offsets = append(offsets, x.Offset)
			}
		}
	}
	slices.Sort(offsets)
	if len(slices.Compact(slices.Clone(offsets))) != len(offsets) {
		t.Fatal("duplicate nonempty offsets")
	}
	tf, e := os.Open(root + zname + ".tar")
	must(e)
	defer tf.Close()
	tr := tar.NewReader(tf)
	ref := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		must(e)
		if h.Typeflag == tar.TypeReg {
			p, e := io.ReadAll(tr)
			must(e)
			ref[strings.TrimSuffix(h.Name, "/")] = p
		}
	}
	var useful, smallWire int64
	var small int
	var frames int
	for _, x := range regs {
		var data []byte
		start := bytesRead
		if x.Size > 0 {
			i, ok := slices.BinarySearch(offsets, x.Offset)
			if !ok {
				t.Fatal("offset index")
			}
			end := int64(off - 8)
			if i+1 < len(offsets) {
				end = offsets[i+1]
			}
			wire, e := at(x.Offset, end)
			must(e)
			var out bytes.Buffer
			st, e := repZSDecodePlain(bytes.NewReader(wire), &out, repZstdLimits())
			must(e)
			frames += st.frames
			if int64(out.Len()) < x.Size {
				t.Fatal("short selected file")
			}
			data = out.Bytes()[:x.Size]
		}
		h := fmt.Sprintf("sha256:%x", sha256.Sum256(data))
		if h != x.Digest || x.Size > 0 && h != x.ChunkDigest || !bytes.Equal(data, ref[x.Name]) {
			t.Fatal("selected native body", x.Name)
		}
		useful += int64(len(data))
		if x.Size > 0 && x.Size <= 100 {
			small++
			smallWire += bytesRead - start
		}
	}
	if len(regs) != len(ref) {
		t.Fatal("regular coverage")
	}
	t.Logf("actual native signed legacy TOC entries=%d regular=%d metadata=%d all selected logical wire=%d useful=%d frames=%d calls=%d small=%d small logical wire=%d full blob=%d", len(ix.Entries), len(regs), metadata, bytesRead-metadata, useful, frames, calls, small, smallWire, desc.Size)
}

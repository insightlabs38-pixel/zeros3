package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

type plainCount2888 struct {
	*storeRepSource
	n     int64
	calls int
}

func (s *plainCount2888) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	n, e := s.storeRepSource.ReadAt(id, p, off)
	s.n += int64(n)
	s.calls++
	return n, e
}
func decodedGzip2888(b []byte) ([]byte, error) {
	z, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	p, e := io.ReadAll(z)
	ce := z.Close()
	if e != nil {
		return nil, e
	}
	return p, ce
}
func TestBacklogNativeGzipPlainChild2888(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("plainview"))
	for j, path := range []string{"/workspace/scratch/59970b1bf780/zs-estargz2875/layer.tar.gz", "/workspace/scratch/59970b1bf780/zs-bgzf2879/ce-large-seq.bam"} {
		raw, e := os.ReadFile(path)
		must(e)
		node, e := s.PutObject("plainview", fmt.Sprint(j), raw, "application/gzip", nil)
		must(e)
		m, e := s.readVerifiedManifest(node.manifestUUID, node.manifestSHA256)
		must(e)
		root, floor, e := s.repConstructAt(m, nil, nil, 0, true)
		must(e)
		must(s.publishRepRootAt(root, floor))
		src := s.newRepSource(root.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		top, e := env.loadRep(root.Rep)
		must(e)
		if top.Kind != repKindConcat {
			t.Fatal("ordinary graph")
		}
		var pos int64
		have, unsupported := 0, 0
		var baseline, selective, logicalOut int64
		var totalPlain bytes.Buffer
		for k, entry := range top.Members {
			b := raw[pos : pos+entry.Size]
			pos += entry.Size
			p, e := decodedGzip2888(b)
			must(e)
			totalPlain.Write(p)
			if entry.Role != repDerived {
				continue
			}
			if entry.SHA != sha256.Sum256(b) {
				t.Fatal("exact source member reference")
			}
			base := s.newRepSource(root.Descs, nil)
			counter := &plainCount2888{storeRepSource: base}
			ep := &repEnv{Src: counter, Limits: repProdLimits}
			c, e := ep.open(root.Rep)
			must(e)
			gz, e := c.child(k)
			must(e)
			if gz.Rep.Kind != repKindGzip {
				t.Fatal("gzip child")
			}
			gr, e := gzipRecipe(gz.Rep)
			must(e)
			if int64(len(p)) != gz.Rep.Members[gr.nTable].Size {
				t.Fatal("exact decoded child extent")
			}
			ch, e := gz.child(gr.nTable)
			if e != nil {
				unsupported++
				base.close()
				continue
			}
			if ch.Rep.Size != int64(len(p)) {
				t.Fatal("decoded child size")
			}
			// Cold independent read of a 4KiB midpoint, reusing already-built native
			// plaintext graph, not reconstructing compressed bytes and then inflating.
			off := int64(len(p) / 2)
			n := min(int64(len(p))-off, 4096)
			if n == 0 {
				base.close()
				continue
			}
			metadata := counter.n
			run, e := repRangeReader(ch, off, n)
			if e != nil || run == nil {
				unsupported++
				base.close()
				continue
			}
			var out bytes.Buffer
			must(run(&out))
			if !bytes.Equal(out.Bytes(), p[off:off+n]) {
				t.Fatal("native plaintext selected range", j, k)
			}
			have++
			baseline += int64(len(b))
			selective += counter.n
			logicalOut += n
			t.Logf("source=%d member=%d compressed=%d plain=%d native child kind=%d selected=%d graph metadata=%d total logical source=%d calls=%d", j, k, len(b), len(p), ch.Rep.Kind, n, metadata, counter.n, counter.calls)
			base.close()
		}
		src.close()
		if pos != int64(len(raw)) {
			t.Fatal("exact outer compressed extent")
		}
		oracle, e := decodedGzip2888(raw)
		must(e)
		if !bytes.Equal(totalPlain.Bytes(), oracle) {
			t.Fatal("whole decoded grouping")
		}
		if have == 0 {
			t.Fatal("no native plaintext child range coverage")
		}
		t.Logf("source=%d supported derived children=%d unsupported=%d selected output=%d ordinary compressed member bytes=%d native graph logical requested=%d", j, have, unsupported, logicalOut, baseline, selective)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

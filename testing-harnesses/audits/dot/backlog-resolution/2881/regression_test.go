package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeOrdinaryGzipConcat2881(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	type fixture struct {
		name    string
		body    []byte
		members int
	}
	var cases []fixture
	for _, members := range []int{2, 8, 16} {
		var data bytes.Buffer
		for i := 0; i < members; i++ {
			z, e := gzip.NewWriterLevel(&data, []int{gzip.BestSpeed, gzip.DefaultCompression, gzip.BestCompression}[i%3])
			must(e)
			z.Name = fmt.Sprintf("source-%02d.go", i)
			z.ModTime = time.Unix(int64(1000+i), 0)
			if i != members-1 || members == 2 {
				off := i * 97313 % (len(raw) - 768<<10)
				_, e = z.Write(raw[off : off+768<<10])
				must(e)
			}
			must(z.Close())
		}
		cases = append(cases, fixture{fmt.Sprintf("source-%d.gz", members), bytes.Clone(data.Bytes()), members})
	}
	for _, f := range []struct {
		name, path, sha string
		members         int
	}{{"alpine-esgz.tar.gz", "/workspace/scratch/59970b1bf780/zs-estargz2875/layer.tar.gz", "f9fce5140b577800f232be11f8f1b36a39e62d114f7c1cc9b584831f84529838", 94}, {"ce-large-seq.bam", "/workspace/scratch/59970b1bf780/zs-bgzf2879/ce-large-seq.bam", "dccc26fdc051b493d857dabfa4983600712eeb8a7205b56e980dc1599ecafb92", 29}} {
		b, e := os.ReadFile(f.path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != f.sha {
			t.Fatal("pinned external source", f.name)
		}
		cases = append(cases, fixture{f.name, b, f.members})
	}
	for _, f := range cases {
		spans, e := ordinaryGzipMemberSpans(bytes.NewReader(f.body), int64(len(f.body)))
		must(e)
		if len(spans) != f.members {
			t.Fatal("exact member count", f.name, len(spans))
		}
		z, e := gzip.NewReader(bytes.NewReader(f.body))
		must(e)
		plain, e := io.Copy(io.Discard, z)
		must(e)
		must(z.Close())
		entry, e := s.PutObject("fixture", f.name, f.body, "application/gzip", nil)
		must(e)
		m, e := s.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
		must(e)
		at := time.Now()
		r, floor, e := s.repConstructAt(m, nil, nil, 0, true)
		must(e)
		must(s.publishRepRootAt(r, floor))
		src := s.newRepSource(r.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		rep, e := env.loadRep(r.Rep)
		must(e)
		if rep.Kind != repKindConcat || len(rep.Members) > f.members {
			t.Fatal("ordinary exact concatenated root shape", f.name)
		}
		n, digest, e := env.reconstruct(r.Rep, io.Discard)
		must(e)
		src.close()
		if n != int64(len(f.body)) || digest != sha256.Sum256(f.body) {
			t.Fatal("exact native full output")
		}
		derived := 0
		var derivedBytes int64
		for _, member := range rep.Members {
			if member.Role == repDerived {
				derived++
				derivedBytes += member.Size
			}
		}
		if derived == 0 {
			t.Fatal("no structured child", f.name)
		}
		for _, off := range []int64{0, spans[1].off - 1, spans[len(spans)/2].off, int64(len(f.body)) - 4096} {
			if off < 0 {
				off = 0
			}
			end := min(int64(len(f.body))-1, off+4095)
			rr, e := s.repOpenReader(m, byteRange{off, end})
			must(e)
			if rr == nil {
				t.Fatal("ordinary native range fallback", f.name)
			}
			var out bytes.Buffer
			for {
				p, e := rr.next()
				out.Write(p)
				if e == io.EOF {
					break
				}
				must(e)
			}
			rr.close()
			if !bytes.Equal(out.Bytes(), f.body[off:end+1]) {
				t.Fatal("exact compressed member-boundary range", f.name, off)
			}
		}
		cl, e := s.repClosureOf(r)
		must(e)
		var reachable int64
		for _, c := range cl.chunks {
			reachable += c.Length
		}
		t.Logf("actual ordinary native %s members=%d graph members=%d compressed=%d decoded=%d structured=%d children=%d physical closure logical bytes=%d chunks=%d wall=%s", f.name, f.members, len(rep.Members), len(f.body), plain, derivedBytes, derived, reachable, len(cl.chunks), time.Since(at))
	}
	base := cases[0].body
	for i, body := range [][]byte{append(bytes.Clone(base), 1, 2, 3), func() []byte { x := bytes.Clone(base); x[len(x)-8] ^= 1; return x }()} {
		n, e := s.PutObject("fixture", fmt.Sprintf("invalid-%d", i), body, "application/gzip", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		if r, _, e := s.repConstructAt(m, nil, nil, 0, true); e == nil || r != nil {
			t.Fatal("invalid multi-member input represented", i)
		}
	}
	var one bytes.Buffer
	gz := gzip.NewWriter(&one)
	_, e = gz.Write(raw[:1<<20])
	must(e)
	must(gz.Close())
	n, e := s.PutObject("fixture", "single.gz", one.Bytes(), "application/gzip", nil)
	must(e)
	m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
	must(e)
	r, _, e := s.repConstructAt(m, nil, nil, 0, true)
	must(e)
	src := s.newRepSource(r.Descs, nil)
	env := &repEnv{Src: src, Limits: repProdLimits}
	rep, e := env.loadRep(r.Rep)
	must(e)
	src.close()
	if rep.Kind != repKindGzip {
		t.Fatal("single-member encoder changed")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

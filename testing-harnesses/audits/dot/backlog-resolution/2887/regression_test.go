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

func TestBacklogOrdinaryGzipFamilyEconomics2887(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	plain, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	raw, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-bgzf2879/ce-large-seq.bam")
	must(e)
	z, e := gzip.NewReader(bytes.NewReader(raw))
	must(e)
	bam, e := io.ReadAll(z)
	must(e)
	must(z.Close())
	type model struct {
		name string
		data []byte
	}
	for _, f := range []model{{"actual-go-source", plain}, {"actual-BAM-decoded", bam}} {
		s, e := OpenStore(t.TempDir())
		must(e)
		must(s.CreateBucket("family"))
		rawUnion, repUnion := map[string]int64{}, map[string]int64{}
		sum := func(m map[string]int64) int64 {
			var n int64
			for _, x := range m {
				n += x
			}
			return n
		}
		for i, level := range []int{1, 3, 6, 9, 2, 8} {
			var body bytes.Buffer
			var original bytes.Buffer
			for j := 0; j < 4; j++ {
				// Four fixed genuine source ranges; intentional small source-version edits
				// apply only to every second family member, independently of gzip metadata.
				off := j * 256 << 10
				n := 256 << 10
				p := bytes.Clone(f.data[off : off+n])
				if i >= 4 && j == 2 {
					copy(p[1000:1064], f.data[1100000+i:1100064+i])
				}
				original.Write(p)
				w, e := gzip.NewWriterLevel(&body, level)
				must(e)
				w.Name = fmt.Sprintf("member-%d-build-%d", j, i)
				w.ModTime = time.Unix(1700000000+int64(i), 0)
				_, e = w.Write(p)
				must(e)
				must(w.Close())
			}
			b := body.Bytes()
			node, e := s.PutObject("family", fmt.Sprint(i), b, "application/gzip", nil)
			must(e)
			m, e := s.readVerifiedManifest(node.manifestUUID, node.manifestSHA256)
			must(e)
			beforeRaw, beforeRep := sum(rawUnion), sum(repUnion)
			for _, c := range m.Chunks {
				rawUnion[c.SHA256] = c.Length
			}
			at := time.Now()
			r, floor, e := s.repConstructAt(m, nil, nil, 0, true)
			must(e)
			must(s.publishRepRootAt(r, floor))
			cl, e := s.repClosureOf(r)
			must(e)
			for _, c := range cl.chunks {
				repUnion[c.SHA256] = c.Length
			}
			src := s.newRepSource(r.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			var restored bytes.Buffer
			n, h, e := env.reconstruct(r.Rep, &restored)
			must(e)
			src.close()
			if n != int64(len(b)) || h != sha256.Sum256(b) || !bytes.Equal(restored.Bytes(), b) {
				t.Fatal("exact compressed family member")
			}
			z, e := gzip.NewReader(&restored)
			must(e)
			p, e := io.ReadAll(z)
			must(e)
			must(z.Close())
			if !bytes.Equal(p, original.Bytes()) {
				t.Fatal("decoded oracle")
			}
			t.Logf("actual source=%s family=%d gzip level=%d raw unique logical=%d representation unique logical=%d marginal raw=%d representation=%d build wall=%s", f.name, i+1, level, sum(rawUnion), sum(repUnion), sum(rawUnion)-beforeRaw, sum(repUnion)-beforeRep, time.Since(at))
		}
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		must(s.Close())
	}
}

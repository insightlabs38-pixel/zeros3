package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

type gzipMemberSpan2872 struct{ off, n int64 }

func gzipMemberSpans2872(src io.ReaderAt, size int64) ([]gzipMemberSpan2872, error) {
	if size < 1 {
		return nil, errGzipMembers
	}
	limit := min(int64(MaxGzipInflated), size*MaxGzipRatio+4096)
	in := &repCountReader{r: io.NewSectionReader(src, 0, size)}
	br := bufio.NewReaderSize(in, 64<<10)
	var spans []gzipMemberSpan2872
	var plain, at int64
	for at < size {
		if len(spans) >= zipMaxEntries {
			return nil, errRepLimit
		}
		z, e := gzip.NewReader(br)
		if e != nil {
			return nil, e
		}
		z.Multistream(false)
		n, e := io.Copy(io.Discard, io.LimitReader(z, limit-plain+1))
		ce := z.Close()
		if e != nil {
			return nil, e
		}
		if ce != nil {
			return nil, ce
		}
		plain += n
		if plain > limit {
			return nil, errRepLimit
		}
		end := in.n - int64(br.Buffered())
		if end <= at || end > size {
			return nil, errGzipMembers
		}
		spans = append(spans, gzipMemberSpan2872{at, end - at})
		at = end
	}
	if at != size || len(spans) < 2 {
		return nil, errGzipMembers
	}
	return spans, nil
}
func encodeOrdinaryGzipConcat2872(b *repBuilder, src io.ReaderAt, size int64) (*repObject, error) {
	if e := b.budget.inspect(size); e != nil {
		return nil, e
	}
	spans, e := gzipMemberSpans2872(src, size)
	if e != nil {
		return nil, e
	}
	out := &repObject{Kind: repKindConcat, Size: size}
	represented := 0
	for _, sp := range spans {
		if e = b.budget.entries(1); e != nil {
			return nil, e
		}
		m, ok, e := b.tryChild(src, sp.off, sp.n, sp.n)
		if e != nil {
			return nil, e
		}
		if ok {
			out.Members = append(out.Members, m)
			represented++
			continue
		}
		if e = b.budget.inspect(sp.n); e != nil {
			return nil, e
		}
		id, e := b.putStream(io.NewSectionReader(src, sp.off, sp.n), sp.n)
		if e != nil {
			return nil, e
		}
		out.Members = append(out.Members, repMember{Role: repStored, SHA: id, Size: sp.n})
	}
	if represented == 0 {
		return nil, errRepUnsupported
	}
	return out, nil
}
func TestBacklogOrdinaryGzipMemberConcat2872(t *testing.T) {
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
	for _, members := range []int{2, 8, 16} {
		var data, plain bytes.Buffer
		for i := 0; i < members; i++ {
			level := []int{gzip.BestSpeed, gzip.DefaultCompression, gzip.BestCompression}[i%3]
			z, e := gzip.NewWriterLevel(&data, level)
			must(e)
			z.Name = fmt.Sprintf("source-%02d.go", i)
			z.Comment = "native concatenated member proof"
			z.ModTime = time.Unix(int64(1000+i), 0)
			if i == members-1 && members > 2 {
				must(z.Close())
				continue
			}
			off := i * 97313 % (len(raw) - 768<<10)
			p := raw[off : off+768<<10]
			_, e = z.Write(p)
			must(e)
			plain.Write(p)
			must(z.Close())
		}
		body := data.Bytes()
		r, e := gzip.NewReader(bytes.NewReader(body))
		must(e)
		decoded, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		if !bytes.Equal(decoded, plain.Bytes()) {
			t.Fatal("stdlib exact members")
		}
		spans, e := gzipMemberSpans2872(bytes.NewReader(body), int64(len(body)))
		must(e)
		if len(spans) != members {
			t.Fatal("exact member count", members, len(spans))
		}
		bad := bytes.Clone(body)
		bad[len(bad)-8] ^= 1
		if _, e = gzipMemberSpans2872(bytes.NewReader(bad), int64(len(bad))); e == nil {
			t.Fatal("CRC control")
		}
		trailing := append(bytes.Clone(body), 1, 2, 3)
		if _, e = gzipMemberSpans2872(bytes.NewReader(trailing), int64(len(trailing))); e == nil {
			t.Fatal("trailing input not refused")
		}
		key := fmt.Sprintf("multi-%d.gz", members)
		n, e := s.PutObject("fixture", key, body, "application/gzip", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		if _, _, e = s.repConstructAt(m, nil, nil, 0, true); e == nil {
			t.Fatal("ordinary baseline now supports this fixture; revisit instead")
		}
		s.repEnsure()
		b := s.newRepBuilder(m.TotalLength, s.repDescLookup, nil)
		b.depth = 1
		b.seek = true
		s.rep.catMu.RLock()
		b.cat = s.rep.cat
		at := time.Now()
		rep, e := encodeOrdinaryGzipConcat2872(b, bytes.NewReader(body), int64(len(body)))
		s.rep.catMu.RUnlock()
		must(e)
		id, e := b.finishRep(rep)
		must(e)
		must(b.flush())
		sum := sha256.Sum256(body)
		must(b.proof(id, int64(len(body)), sum))
		reach, e := b.env.reachable(id)
		must(e)
		root := &repRoot{ManifestUUID: m.ManifestUUID, ObjSHA: sum, ObjSize: int64(len(body)), Rep: id, Descs: map[[32]byte]*repDesc{}}
		for _, oid := range reach.Order {
			if d := b.src.desc(oid); d != nil {
				root.Descs[oid] = d
			}
		}
		floor, e := repFloorOf(b.env, reach)
		must(e)
		must(s.publishRepRootAt(root, floor))
		b.close()
		structured := 0
		for _, member := range rep.Members {
			if member.Role == repDerived {
				structured++
			}
		}
		for _, off := range []int64{0, int64(len(body)) / 2, int64(len(body)) - 4096} {
			end := min(int64(len(body))-1, off+4095)
			rr, e := s.repOpenReader(m, byteRange{off, end})
			must(e)
			if rr == nil {
				t.Fatal("ordinary native range fallback")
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
			if !bytes.Equal(out.Bytes(), body[off:end+1]) {
				t.Fatal("exact native range")
			}
		}
		t.Logf("actual ordinary gzip members=%d stored bytes=%d decoded=%d derived children=%d descriptors=%d components=%d native exact proof wall=%s", members, len(body), len(decoded), structured, len(root.Descs), len(reach.Order), time.Since(at))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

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
func TestBacklogActualBGZFGzipConcat2880(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-bgzf2879/ce-large-seq.bam")
	must(e)
	if len(body) != 345315 || fmt.Sprintf("%x", sha256.Sum256(body)) != "dccc26fdc051b493d857dabfa4983600712eeb8a7205b56e980dc1599ecafb92" {
		t.Fatal("public external BGZF identity")
	}
	spans, e := gzipMemberSpans2872(bytes.NewReader(body), int64(len(body)))
	must(e)
	if len(spans) != 29 {
		t.Fatal("independent external actual member count", len(spans))
	}
	z, e := gzip.NewReader(bytes.NewReader(body))
	must(e)
	h := sha256.New()
	n, e := io.Copy(h, z)
	must(e)
	must(z.Close())
	if n != 1744687 || fmt.Sprintf("%x", h.Sum(nil)) != "caf745422c2f39557586d264a395120a658ac34e8b650eae74bdf77e0a09486d" {
		t.Fatal("actual public producer plaintext digest")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("archive"))
	entry, e := s.PutObject("archive", "ce-large-seq.bam", body, "application/gzip", nil)
	must(e)
	m, e := s.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
	must(e)
	if _, _, e = s.repConstructAt(m, nil, nil, 0, true); e == nil {
		t.Fatal("ordinary baseline unexpectedly supports external BGZF")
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
	root := &repRoot{ManifestUUID: m.ManifestUUID, ObjSHA: sum, ObjSize: m.TotalLength, Rep: id, Descs: map[[32]byte]*repDesc{}}
	for _, oid := range reach.Order {
		if d := b.src.desc(oid); d != nil {
			root.Descs[oid] = d
		}
	}
	floor, e := repFloorOf(b.env, reach)
	must(e)
	must(s.publishRepRootAt(root, floor))
	b.close()
	derived := 0
	var structured int64
	for _, x := range rep.Members {
		if x.Role == repDerived {
			derived++
			structured += x.Size
		}
	}
	for _, off := range []int64{0, spans[3].off, spans[10].off - 16, spans[14].off, spans[27].off - 32, int64(len(body)) - 4096} {
		end := min(int64(len(body))-1, off+4095)
		rr, e := s.repOpenReader(m, byteRange{off, end})
		must(e)
		if rr == nil {
			t.Fatal("ordinary native representation fallback")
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
			t.Fatal("exact native compressed selected range", off)
		}
	}
	t.Logf("actual external BGZF members=%d derived=%d structured compressed=%d/%d descriptors=%d components=%d proof wall=%s", len(spans), derived, structured, len(body), len(root.Descs), len(reach.Order), time.Since(at))
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

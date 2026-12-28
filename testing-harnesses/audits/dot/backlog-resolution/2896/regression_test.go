package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type cramSpan2896 struct {
	off, n, plain int64
	sha           string
}

func TestBacklogNativeCRAMExactGzipChild2896(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	in, e := os.Open("/tmp/zs-resume/studies/2894/out/gzip-spans.tsv")
	must(e)
	defer in.Close()
	spans := map[string][]cramSpan2896{}
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) != 5 {
			t.Fatal(f)
		}
		n := func(x string) int64 { v, e := strconv.ParseInt(x, 10, 64); must(e); return v }
		spans[f[0]] = append(spans[f[0]], cramSpan2896{n(f[1]), n(f[2]), n(f[3]), f[4]})
	}
	must(sc.Err())
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("cram"))
	for _, name := range []string{"largeaux-java.cram", "range.cram", "quickcheck30.cram", "mpileup1.cram"} {
		body, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cram2894", name))
		must(e)
		if string(body[:4]) != "CRAM" {
			t.Fatal(name)
		}
		entry, e := s.PutObject("cram", name, body, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
		must(e)
		s.repEnsure()
		b := s.newRepBuilder(m.TotalLength, s.repDescLookup, nil)
		b.depth = 1
		b.seek = true
		must(b.budget.inspect(int64(len(body))))
		at := time.Now()
		rep := &repObject{Kind: repKindConcat, Size: int64(len(body))}
		var last, structured int64
		derived := 0
		appendRaw := func(end int64) {
			if end <= last {
				return
			}
			n := end - last
			must(b.budget.inspect(n))
			id, e := b.putStream(io.NewSectionReader(bytes.NewReader(body), last, n), n)
			must(e)
			rep.Members = append(rep.Members, repMember{Role: repStored, SHA: id, Size: n})
			last = end
		}
		s.rep.catMu.RLock()
		b.cat = s.rep.cat
		for _, x := range spans[name] {
			if x.off < last || x.n < 1 || x.off+x.n > int64(len(body)) {
				t.Fatal("external verified offset geometry")
			}
			d := body[x.off : x.off+x.n]
			if fmt.Sprintf("%x", sha256.Sum256(d)) != x.sha {
				t.Fatal("external exact payload")
			}
			z, e := gzip.NewReader(bytes.NewReader(d))
			must(e)
			nn, e := io.Copy(io.Discard, z)
			must(e)
			must(z.Close())
			if nn != x.plain {
				t.Fatal("external decoded extent")
			}
			must(b.budget.entries(1))
			child, ok, e := b.tryChild(bytes.NewReader(body), x.off, x.n, x.n)
			must(e)
			if !ok {
				continue
			}
			appendRaw(x.off)
			rep.Members = append(rep.Members, child)
			last = x.off + x.n
			structured += x.n
			derived++
		}
		if derived == 0 {
			s.rep.catMu.RUnlock()
			b.close()
			t.Logf("actual source=%s no qualifying gzip children; raw object only", name)
			continue
		}
		appendRaw(int64(len(body)))
		s.rep.catMu.RUnlock()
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
		cl, e := s.repClosureOf(root)
		must(e)
		var reachable int64
		for _, c := range cl.chunks {
			reachable += c.Length
		}
		for _, x := range spans[name] {
			off := max(0, x.off-9)
			end := min(int64(len(body))-1, off+4095)
			r, e := s.repOpenReader(m, byteRange{off, end})
			must(e)
			if r == nil {
				t.Fatal("native range not available", name, off)
			}
			var out bytes.Buffer
			for {
				p, e := r.next()
				out.Write(p)
				if e == io.EOF {
					break
				}
				must(e)
			}
			r.close()
			if !bytes.Equal(out.Bytes(), body[off:end+1]) {
				t.Fatal("exact compressed outer range", name, off)
			}
		}
		t.Logf("actual CRAM=%s gzip payloads=%d derived=%d structured=%d/%d closure unique logical=%d native components=%d build=%s", name, len(spans[name]), derived, structured, len(body), reachable, len(reach.Order), time.Since(at))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

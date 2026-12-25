package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"testing"
	"time"
)

type boundedCanon1060 struct {
	n, limit int64
	h        hash.Hash
	w        io.Writer
}

func (c *boundedCanon1060) Write(p []byte) (int, error) {
	if int64(len(p)) > c.limit-c.n {
		return 0, fmt.Errorf("declared local decoded bound")
	}
	n, e := c.w.Write(p)
	c.n += int64(n)
	c.h.Write(p[:n])
	return n, e
}

type ingestReply1060 struct {
	res ingestResult
	err error
}

func TestBacklogCanonPipe1060(t *testing.T) {
	source := "/tmp/zs-oci1055-corpus/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	raw, e := os.ReadFile(source + ".zst")
	if e != nil {
		t.Fatal(e)
	}
	plain, e := os.ReadFile(source + ".tar")
	if e != nil {
		t.Fatal(e)
	}
	orig, body := sha256.Sum256(raw), sha256.Sum256(plain)
	if fmt.Sprintf("%x", orig) != "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff" || fmt.Sprintf("%x", body) != "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4" {
		t.Fatal("fixture identity")
	}
	cancelled := errors.New("intentional isolated proof cancellation")
	for _, mode := range []string{"complete", "cancel-before-proof"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			reserve, e := s.space.admit(dir, int64(len(plain)))
			if e != nil {
				t.Fatal("ordinary payload admission", e)
			}
			defer reserve.release()
			end := s.beginOp()
			defer func() {
				if end != nil {
					end()
				}
			}()
			pr, pw := io.Pipe()
			ch := make(chan ingestReply1060, 1)
			go func() {
				ing, e := s.ingestStream(reserve.wrap(pr), true, ingestOptions{size: int64(len(plain)), expected: &xdBaseRef{SHA: body, Size: int64(len(plain))}})
				pr.CloseWithError(e)
				ch <- ingestReply1060{ing, e}
			}()
			decoded := &boundedCanon1060{limit: int64(len(plain)), h: sha256.New(), w: pw}
			var units bytes.Buffer
			start := time.Now()
			rr, e := repZSParse(bytes.NewReader(raw), decoded, &units, repZSOptions{repZSLimits: repZstdLimits()})
			if e != nil {
				pw.CloseWithError(e)
				<-ch
				t.Fatal("native streaming source", e)
			}
			if decoded.n != int64(len(plain)) || [32]byte(decoded.h.Sum(nil)) != body {
				pw.CloseWithError(errAuthMismatch)
				<-ch
				t.Fatal("native decoded DiffID")
			}
			if _, _, e = s.HeadObject("b", "body"); !errors.Is(e, errNoSuchKey) {
				pw.CloseWithError(errAuthMismatch)
				<-ch
				t.Fatal("unpublished before proof")
			}
			if mode == "cancel-before-proof" {
				pw.CloseWithError(cancelled)
				reply := <-ch
				if reply.err == nil || !errors.Is(reply.err, cancelled) {
					t.Fatal("cancel ingest", reply.err)
				}
				if _, _, e = s.HeadObject("b", "body"); !errors.Is(e, errNoSuchKey) {
					t.Fatal("cancelled root present")
				}
				end()
				end = nil
				s.Close()
				s = nil
				if _, e = gcCollect(dir, true); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if _, _, e = s.HeadObject("b", "body"); !errors.Is(e, errNoSuchKey) {
					t.Fatal("cancelled root present after reopen")
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatalf("cancelled deep %+v %v", v, e)
				}
				t.Logf("canonpipe1060 cancelled after %d decoded bytes, root absent before/after native GC, exact deep", decoded.n)
				return
			}
			oracle, e := os.Open(source + ".tar")
			if e != nil {
				pw.CloseWithError(e)
				<-ch
				t.Fatal(e)
			}
			defer oracle.Close()
			hh := sha256.New()
			n, e := repZSReplay(hh, rr.Raw, bytes.NewReader(units.Bytes()), oracle, repZstdLimits())
			if e != nil || n != int64(len(raw)) || [32]byte(hh.Sum(nil)) != orig {
				pw.CloseWithError(errAuthMismatch)
				<-ch
				t.Fatal("whole original proof", e)
			}
			pw.Close()
			reply := <-ch
			if reply.err != nil {
				t.Fatal(reply.err)
			}
			if reply.res.objSHA256 != body || reply.res.size != int64(len(plain)) {
				t.Fatal("native ingest identity")
			}
			if _, _, e = s.HeadObject("b", "body"); !errors.Is(e, errNoSuchKey) {
				t.Fatal("root before commit")
			}
			if _, e = s.commitIngested("b", "body", reply.res, "application/x-tar", nil, putCondition{}); e != nil {
				t.Fatal(e)
			}
			end()
			end = nil
			s.Close()
			s = nil
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			_, got, e := s.GetObject("b", "body")
			if e != nil || !bytes.Equal(got, plain) {
				t.Fatal("published body exact", e)
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatalf("deep %+v %v", v, e)
			}
			t.Logf("canonpipe1060 complete native original proof then staged expected-body commit bytes=%d chunks=%d ns=%d", len(plain), len(reply.res.chunks), time.Since(start))
		})
	}
}

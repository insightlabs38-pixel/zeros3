package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func source645(t *testing.T, v string, n int) [][]byte {
	f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_645_TS"), v+".tgz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	r := tar.NewReader(g)
	var out [][]byte
	for len(out) < n {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		for remaining := h.Size; remaining > 0 && len(out) < n; {
			size := min(remaining, int64(4096))
			b := make([]byte, size)
			if _, e = io.ReadFull(r, b); e != nil {
				t.Fatal(e)
			}
			remaining -= size
			if size >= 1024 {
				out = append(out, b)
			}
		}
	}
	if len(out) != n {
		t.Fatal("actual source input", v, len(out))
	}
	return out
}

type hist645row struct {
	Key          string    `json:"key"`
	Version      string    `json:"version,omitempty"`
	ManifestUUID string    `json:"manifest_uuid"`
	ManifestSHA  [32]byte  `json:"manifest_sha"`
	Size         int64     `json:"size"`
	ETag         string    `json:"etag"`
	ContentType  string    `json:"content_type"`
	ArchivedAt   time.Time `json:"archived_at,omitempty"`
	Reason       string    `json:"reason,omitempty"`
	Seq          uint64    `json:"seq"`
	Current      bool      `json:"current,omitempty"`
}

func hrow645(key string, r *historyVersionEntry) hist645row {
	return hist645row{Key: key, Version: r.versionID, ManifestUUID: r.manifestUUID, ManifestSHA: r.manifestSHA256, Size: r.size, ETag: r.etag, ContentType: r.contentType, ArchivedAt: r.archivedAt, Reason: r.reason, Seq: r.seq}
}
func orow645(key string, r *objectEntry) hist645row {
	return hist645row{Key: key, ManifestUUID: r.manifestUUID, ManifestSHA: r.manifestSHA256, Size: r.size, ETag: r.etag, ContentType: r.contentType, Seq: r.seq, Current: true}
}
func canonical645(rows []hist645row) ([]byte, error) {
	slices.SortFunc(rows, func(a, b hist645row) int {
		if n := strings.Compare(a.Key, b.Key); n != 0 {
			return n
		}
		if a.Current != b.Current {
			if a.Current {
				return 1
			}
			return -1
		}
		if a.Seq < b.Seq {
			return -1
		}
		if a.Seq > b.Seq {
			return 1
		}
		return strings.Compare(a.Version, b.Version)
	})
	return json.Marshal(rows)
}
func TestBacklogArchiveHistoryCut645(t *testing.T) {
	const keys = 512
	src := [][][]byte{source645(t, "3.9.10", keys), source645(t, "4.0.8", keys), source645(t, "4.3.2", keys), source645(t, "4.3.3", keys)}
	original := map[[32]byte][]byte{}
	for _, bodies := range src {
		for _, b := range bodies {
			original[sha256.Sum256(b)] = b
		}
	}
	key := func(i int) string { return fmt.Sprintf("scope/%05d", i) }
	for _, persisted := range []bool{false, true} {
		t.Run(fmt.Sprintf("persisted=%t", persisted), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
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
			put := func(k string, body []byte) error {
				done := s.beginOp()
				defer done()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				return e
			}
			for r := 0; r < 2; r++ {
				for i, b := range src[r] {
					if e = put(key(i), b); e != nil {
						t.Fatal(e)
					}
				}
			}
			for i := 0; i < keys; i += 7 {
				if e = s.DeleteObject("b", key(i)); e != nil {
					t.Fatal(e)
				}
			}
			for i := 0; i < 16; i++ {
				if e = put(fmt.Sprintf("other/%05d", i), src[0][i]); e != nil {
					t.Fatal(e)
				}
			}
			if persisted {
				if e = s.nsConsolidate(true); e != nil {
					t.Fatal("ordinary native checkpoint generation", e)
				}
			}
			// Overlay after persisted checkpoint and history-only members remain in the cut.
			for i := 3; i < keys; i += 11 {
				if e = put(key(i), src[2][i]); e != nil {
					t.Fatal(e)
				}
			}
			lo := nsKey("b", "scope/")
			// Take both immutable native view snapshots under one journal/namespace cut.
			// The per-key oracle below deliberately stays inside test locks; not proposed production work.
			var mem0, mem1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&mem0)
			s.commitMu.Lock()
			s.mu.Lock()
			begin := time.Now()
			ov, releaseO, e := s.nsObjectView(lo)
			if e != nil {
				s.mu.Unlock()
				s.commitMu.Unlock()
				t.Fatal(e)
			}
			hv, releaseH, e := s.nsHistoryView(lo)
			if e != nil {
				releaseO()
				s.mu.Unlock()
				s.commitMu.Unlock()
				t.Fatal(e)
			}
			cutOff, cutSeq := s.journal.writeOffset, s.journal.nextSeq-1
			gen := s.ns.gen != nil
			captureWall := time.Since(begin)
			runtime.ReadMemStats(&mem1)
			var oracle []hist645row
			var oracleCurrent, oracleHistory, historyOnly int
			for i := 0; i < keys; i++ {
				k := key(i)
				rows, e := s.histFind("b", k)
				if e != nil {
					s.mu.Unlock()
					s.commitMu.Unlock()
					releaseO()
					releaseH()
					t.Fatal(e)
				}
				cur, e := s.objFind("b", k)
				if e != nil {
					s.mu.Unlock()
					s.commitMu.Unlock()
					releaseO()
					releaseH()
					t.Fatal(e)
				}
				for _, r := range rows {
					oracle = append(oracle, hrow645(k, r))
					oracleHistory++
				}
				if cur != nil {
					oracle = append(oracle, orow645(k, cur))
					oracleCurrent++
				} else if len(rows) > 0 {
					historyOnly++
				}
			}
			s.mu.Unlock()
			s.commitMu.Unlock()
			want, e := canonical645(oracle)
			if e != nil {
				releaseO()
				releaseH()
				t.Fatal(e)
			}
			// Actual writes and checkpoint replacement happen before enumeration. More
			// ordinary writes run concurrently while using the exact retained view objects.
			first := make(chan error, 1)
			more := make(chan struct{})
			var wg sync.WaitGroup
			var writerErr error
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < keys/4; i++ {
					if e := put(key(i), src[3][i]); e != nil {
						first <- e
						return
					}
				}
				if e := s.nsConsolidate(true); e != nil {
					first <- e
					return
				}
				first <- nil
				<-more
				for i := keys / 4; i < keys; i += 3 {
					if i%2 == 0 {
						writerErr = s.DeleteObject("b", key(i))
					} else {
						writerErr = put(key(i), src[3][i])
					}
					if writerErr != nil {
						return
					}
				}
			}()
			if e = <-first; e != nil {
				close(more)
				wg.Wait()
				releaseO()
				releaseH()
				t.Fatal("ordinary post-cut write/checkpoint", e)
			}
			close(more)
			var captured []hist645row
			readView := time.Now()
			func() {
				defer releaseO()
				defer releaseH()
				for ov.next() && bytes.HasPrefix(ov.key, []byte(lo)) {
					v, e := ov.value()
					if e != nil {
						t.Error(e)
						return
					}
					captured = append(captured, orow645(string(ov.key[len("b")+1:]), v))
				}
				if ov.err != nil {
					t.Error(ov.err)
					return
				}
				for hv.next() && bytes.HasPrefix(hv.key, []byte(lo)) {
					v, e := hv.value()
					if e != nil {
						t.Error(e)
						return
					}
					for _, r := range v {
						captured = append(captured, hrow645(string(hv.key[len("b")+1:]), r))
					}
				}
				if hv.err != nil {
					t.Error(hv.err)
				}
			}()
			viewWall := time.Since(readView)
			wg.Wait()
			if writerErr != nil {
				t.Fatal("ordinary concurrent writer", writerErr)
			}
			got, e := canonical645(captured)
			if e != nil || !bytes.Equal(want, got) {
				t.Fatalf("exact same-cut version and current metadata rows %d/%d: %v", len(oracle), len(captured), e)
			}
			afterOff, afterSeq := s.journalEnd()
			if afterOff <= cutOff || afterSeq <= cutSeq {
				t.Fatal("no durable journal advancement")
			}
			// Healthy history retention (no prune or GC in this reference): every
			// captured original manifest/body is recoverable by its exact reference,
			// even where subsequent writes replaced the visible current root.
			for _, r := range captured {
				if !strings.HasPrefix(r.Key, "scope/") {
					t.Fatal("scope membership")
				}
				_, m, e := s.readBundleManifest(bundleManifestRef{r.ManifestUUID, r.ManifestSHA})
				if e != nil || m.TotalLength != r.Size {
					t.Fatal("exact captured manifest", e)
				}
				rr := s.newAuthObjAt(m)
				body := make([]byte, m.TotalLength)
				n, e := rr.ReadAt(body, 0)
				rr.close()
				if e != nil || int64(n) != m.TotalLength {
					t.Fatal("exact captured body", e, n)
				}
				old, ok := original[sha256.Sum256(body)]
				if !ok || !bytes.Equal(body, old) {
					t.Fatal("original source identity")
				}
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("healthy source deep", e, vr.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s = nil
			reopened, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			defer reopened.Close()
			vr, e = reopened.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("healthy reopen deep", e, vr.Issues)
			}
			t.Logf("coherent_history_cut persisted_requested=%t generation_at_cut=%t rows=%d current=%d history=%d history_only_keys=%d exact_descriptor_sha=%x capture_wall=%s capture_alloc=%d outside_lock_view_wall=%s cut_seq=%d later_seq=%d cut_bytes=%d later_bytes=%d", persisted, gen, len(captured), oracleCurrent, oracleHistory, historyOnly, sha256.Sum256(got), captureWall, mem1.TotalAlloc-mem0.TotalAlloc, viewWall, cutSeq, afterSeq, cutOff, afterOff)
		})
	}
}

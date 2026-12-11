package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

func ma1280CheckRemoteStub(path string, body *remoteBody, want packIndexIdentity, original []packEntry) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	pf := &packFile{File: f, body: body}
	defer pf.Close()
	got, err := readPackIndexIdentity(pf, body.side.Size)
	if err != nil || got != want {
		return fmt.Errorf("remote: stub of %s does not read as its pack (%v)", body.side.ID, err)
	}
	var seen uint64
	_, err = scanPackLayout(pf, body.side.Size, nil, nil, func(i uint64, e *packEntry) error {
		if i >= uint64(len(original)) || *e != original[i] {
			return fmt.Errorf("remote: staged row %d differs from validated original", i)
		}
		seen++
		return nil
	})
	if err != nil {
		return err
	}
	if seen != uint64(len(original)) {
		return fmt.Errorf("remote: staged inventory size differs")
	}
	if n := body.side.ReadIndexBytes; n > 0 {
		ri := make([]byte, n)
		if _, err := f.ReadAt(ri, packHeaderSize); err != nil {
			return err
		}
		if sum := sha256.Sum256(ri); hex.EncodeToString(sum[:]) != body.side.ReadIndexSHA256 {
			return fmt.Errorf("remote: stub of %s does not hold its read index", body.side.ID)
		}
		if _, err := parseRemoteReadIndex(ri); err != nil {
			return err
		}
	}
	if len(original) > 0 {
		e := original[0]
		buf := make([]byte, e.recHdr()+int64(e.stored))
		if _, err := pf.ReadAt(buf, int64(e.off)-e.recHdr()); err != nil {
			return err
		}
		if _, err := decodePackPayload(e.codec, buf[e.recHdr():], e.logical, e.sha, nil); err != nil && e.codec != packCodecDict && e.codec != packCodecPreset {
			return fmt.Errorf("remote: first record of %s does not verify through the object: %w", body.side.ID, err)
		}
	}
	return nil
}

func TestMA1280StubInventory(t *testing.T) {
	g1CDCSpecific(t, "layout")
	prior := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = prior })
	for _, n := range []int{48, 704, 2304} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			var mirror []byte
			for i := range n {
				data := genRandomBytes(128000+int64(i), 4608)
				_, e = s.PutObject("b", fmt.Sprint(i), data, "application/octet-stream", nil)
				mustOK(t, e)
				if i == 0 {
					mirror = data
				}
			}
			s.sealSegments()
			mustOK(t, s.Close())
			compacted, e := compactStore(root, compactOptions{Tier: tierCold, TargetBytes: 16 << 20, MinBytes: 1, PackSmall: true})
			mustOK(t, e)
			t.Logf("physical compact fixture: %+v", compacted)
			backend := newDF22Remote(t)
			df22Init(t, root, backend, fmt.Sprintf("ma1280-%d", n))
			s, e = OpenStore(root)
			mustOK(t, e)
			defer func() { s.Close(); closeRemoteStore(root) }()
			type work struct {
				info packInfo
				orig []packEntry
				id   packIndexIdentity
				body *remoteBody
			}
			var jobs []work
			var rows int
			for _, p := range s.packSnap().packs {
				if p.tier != tierCold {
					continue
				}
				f, e := os.Open(p.path)
				mustOK(t, e)
				id, e := readPackIndexIdentity(f, p.size)
				mustOK(t, e)
				orig, _, e := readPackLayout(f, p.size)
				mustOK(t, e)
				mustOK(t, f.Close())
				rows += len(orig)
				jobs = append(jobs, work{p, orig, id, nil})
			}
			if rows < n || len(jobs) < 1 {
				t.Fatal("size not exercised", n, rows, len(jobs))
			}
			off := DefaultRemoteOffloadOptions()
			off.Apply = true
			off.BundleBelow = 0
			q, e := s.remoteOffload(off)
			mustOK(t, e)
			if q.Packs != len(jobs) || q.VerifyBytes != q.ObjectBytes {
				t.Fatal(q)
			}
			for i := range jobs {
				job := &jobs[i]
				side, e := readRemoteSidecar(remoteSidecarPath(job.info.path))
				mustOK(t, e)
				job.body = &remoteBody{root: root, side: side}
				mustOK(t, checkRemoteStub(job.info.path, job.body, job.id))
			}
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					start := time.Now()
					for j := range 10 {
						for _, job := range jobs {
							var e error
							if mode == 0 {
								e = checkRemoteStub(job.info.path, job.body, job.id)
							} else {
								e = ma1280CheckRemoteStub(job.info.path, job.body, job.id, job.orig)
							}
							if e != nil {
								t.Fatal("staged proof changed", mode, j, e)
							}
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					t.Logf("rows=%d packs=%d pair=%d mode=%d repeats=10 wall=%d alloc=%d mallocs=%d", rows, len(jobs), pair, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			front, signer := newTestServerAndSignerFor(t, s)
			server := httptest.NewServer(front)
			defer server.Close()
			resp := doSignedRequest(t, server.Client(), server.URL, signer, "GET", "/b/0", nil, map[string]string{"Range": "bytes=0-4095"})
			data, e := io.ReadAll(resp.Body)
			resp.Body.Close()
			mustOK(t, e)
			if resp.StatusCode != 206 || !bytes.Equal(data, mirror[:4096]) {
				t.Fatal("signed sample changed")
			}
		})
	}
}

package main

import (
	"bytes"
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestMA3238ActualLooseExpiryReclaim(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	t.Setenv("ZEROS3_PUBLICATION", "split")
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	now := time.Now().UTC()
	aged := now.Add(-time.Hour)
	group := map[[32]byte][]byte{}
	keep := map[[32]byte][]byte{}
	ids := []string{}
	bodies := [][]byte{}
	for i := 0; i < 16; i++ {
		payload := b4Body(2200+i, 70<<10)
		bodies = append(bodies, payload)
		pieces, e := chunkData(bytes.NewReader(payload))
		mustOK(t, e)
		batch := s.newCASBatch()
		for _, p := range pieces {
			k, e := batch.Add(p.data)
			mustOK(t, e)
			group[k] = p.data
			if i < 2 {
				keep[k] = p.data
			}
		}
		mustOK(t, batch.Flush())
		batch.Abort()
		id, e := s.createMultipartUpload("b", "pending", "application/octet-stream", nil, now.Add(-96*time.Hour))
		mustOK(t, e)
		ids = append(ids, id)
		_, e = s.UploadPart("b", "pending", id, 1, payload)
		mustOK(t, e)
	}
	fresh, e := s.createMultipartUpload("b", "pending", "application/octet-stream", nil, now)
	mustOK(t, e)
	_, e = s.UploadPart("b", "pending", fresh, 1, bodies[0])
	mustOK(t, e)
	_, e = s.PutObject("b", "live", bodies[1], "application/octet-stream", nil)
	mustOK(t, e)
	var blocksBefore, strictDeadBytes int64
	for sha, raw := range group {
		if _, packed := s.packLookup(sha); packed {
			t.Fatal("fixture unexpectedly packed a measured chunk")
		}
		path := s.chunkPath(sha)
		st, e := os.Stat(path)
		mustOK(t, e)
		if st.Size() != int64(len(raw)) {
			t.Fatal("fixture lengths differ")
		}
		blocksBefore += 512 * st.Sys().(*syscall.Stat_t).Blocks
		if _, ok := keep[sha]; !ok {
			strictDeadBytes += st.Size()
		}
		mustOK(t, os.Chtimes(path, aged, aged))
	}
	opt := b4Opts()
	opt.MultipartExpiry = &multipartExpiryRule{Bucket: "b", Prefix: "pending", Days: 1}
	r, e := s.maintainOnline(t.Context(), opt)
	mustOK(t, e)
	if r.ExpiredUploads != 16 || !r.LiveSetOK || r.ChunksDeleted != len(group)-len(keep) || r.BytesReclaimed < strictDeadBytes {
		t.Fatalf("expiry/GC witnesses: %+v", r)
	}
	mustOK(t, s.Close())
	s = nil
	s = b4OpenMaint(t, dir)
	for _, id := range ids {
		_, e := s.ListPartsPage("b", "pending", id, 0, 1)
		if !errors.Is(e, errNoSuchUpload) {
			t.Fatal("expired upload visible after reopen", e)
		}
	}
	var remain int64
	for sha, want := range group {
		got, e := s.casRead(sha)
		path := s.chunkPath(sha)
		if _, live := keep[sha]; live {
			if e != nil || !bytes.Equal(got, want) {
				t.Fatal("shared chunk lost", e)
			}
			fi, e := os.Stat(path)
			mustOK(t, e)
			remain += 512 * fi.Sys().(*syscall.Stat_t).Blocks
		} else {
			if e == nil {
				t.Fatal("expired exclusive part bytes retained")
			}
			if _, j := os.Stat(path); !os.IsNotExist(j) {
				t.Fatal("expired loose path still present", j)
			}
		}
	}
	if p, e := s.ListPartsPage("b", "pending", fresh, 0, 10); e != nil || len(p.parts) != 1 {
		t.Fatal("younger multipart lost", e)
	}
	if _, body, e := s.GetObject("b", "live"); e != nil || !bytes.Equal(body, bodies[1]) {
		t.Fatal("ordinary object lost", e)
	}
	t.Logf("MA3238 exact physical-before=%d physical-after=%d chunks_deleted=%d live_chunks=%d reclaimed_report=%d",
		blocksBefore, remain, r.ChunksDeleted, len(keep), r.BytesReclaimed)
}

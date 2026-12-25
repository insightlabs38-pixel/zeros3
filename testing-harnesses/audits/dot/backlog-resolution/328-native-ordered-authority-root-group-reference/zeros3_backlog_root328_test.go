package main

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func x328panel(t *testing.T, base, label string, items []x326item, width int) {
	dir, e := os.MkdirTemp(base, "ordered-root328-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if !s.txnOn() {
		t.Fatal("native transaction units disabled")
	}
	done := s.beginOp()
	defer func() {
		if done != nil {
			done()
		}
	}()
	sink := s.newComponentSink()
	defer sink.Abort()
	for _, it := range items {
		for i, p := range it.parts {
			if e = sink.add(it.rec.Pieces[i].SHA, p); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = sink.Flush(); e != nil {
		t.Fatal(e)
	}
	for _, it := range items {
		var buf bytes.Buffer
		if _, _, e = s.authProveWithOutput(t.Context(), it.rec, nil, 0, &buf); e != nil || !bytes.Equal(buf.Bytes(), it.body) {
			t.Fatal("actual native verified body", e)
		}
		if e = s.authPublish(it.rec); e != nil {
			t.Fatal(e)
		}
	}
	const keys = 16
	expected := map[int]int{}
	hist := map[int][]int{}
	requests := make([]*rootCommitReq, 0, len(items))
	var intended []bool
	for i, it := range items {
		k := i % keys
		cur, exists := expected[k]
		conditional := i >= keys && i%3 == 0
		allow := !conditional || !exists
		intended = append(intended, allow)
		if allow {
			if exists {
				hist[k] = append(hist[k], cur)
			}
			expected[k] = i
		}
		refs := make([]chunkRef, len(it.rec.Pieces))
		for j, p := range it.rec.Pieces {
			refs[j] = chunkRef{SHA256: hex.EncodeToString(p.SHA[:]), Length: p.Len}
		}
		etag := md5.Sum(it.body)
		man := buildManifestV1FromRefs(refs, it.rec.Size, it.rec.SHA, hex.EncodeToString(etag[:]), "application/octet-stream", nil)
		id, sha, recs, ok, e := s.prepareDeferred(man, nil)
		if e != nil || !ok {
			t.Fatal("native deferred manifest", e, ok)
		}
		req := &rootCommitReq{bucket: "b", key: fmt.Sprintf("key/%03d", k), manUUID: id, manSHA: sha, man: man, seg: recs}
		if conditional {
			req.check = func(cur *objectEntry, exists bool) error {
				if exists {
					return errPreconditionFailed
				}
				return nil
			}
		}
		requests = append(requests, req)
	}
	beforeB, beforeM, beforeR := s.segs.nBatches.Load(), s.segs.nMembers.Load(), s.segs.nRecords.Load()
	at, cpu := time.Now(), x326CPU()
	for i := 0; i < len(requests); i += width {
		s.submitRootCommits(requests[i:min(i+width, len(requests))])
	}
	elapsed, spent := time.Since(at), x326CPU()-cpu
	groups, members, records := s.segs.nBatches.Load()-beforeB, s.segs.nMembers.Load()-beforeM, s.segs.nRecords.Load()-beforeR
	var first uint64
	committed, rejected := 0, 0
	for i, r := range requests {
		if !intended[i] {
			if !errors.Is(r.err, errPreconditionFailed) || r.applied || r.entry != nil {
				t.Fatal("exact per-entry expected refusal", i, r.err)
			}
			rejected++
			continue
		}
		if r.err != nil || !r.applied || r.entry == nil {
			t.Fatal("expected success", i, r.err)
		}
		if committed == 0 {
			first = r.entry.seq
		}
		if r.entry.seq != first+uint64(committed) {
			t.Fatal("exact ordered journal sequence", i, r.entry.seq, first, committed)
		}
		committed++
	}
	done()
	done = nil
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for k, i := range expected {
		key := fmt.Sprintf("key/%03d", k)
		h, cur, e := s.ListVersions("b", key)
		if e != nil || cur == nil || len(h) != len(hist[k]) {
			t.Fatal("native history", k, e, len(h), len(hist[k]))
		}
		ent, m, e := s.headServed("b", key)
		if e != nil {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(got, items[i].body) {
			t.Fatal("current exact", k, e)
		}
		for j, arch := range h {
			m, _, e := s.readManifestSHA(arch.manifestUUID, arch.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			want := items[hist[k][j]]
			if m.ObjectSHA256 != hex.EncodeToString(want.rec.SHA[:]) {
				t.Fatal("prior order", k, j)
			}
			b, e := s.manifestBytes(m)
			if e != nil || !bytes.Equal(b, want.body) {
				t.Fatal("historical exact", k, j, e)
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
	t.Logf("mount=%s items=%d width=%d committed=%d rejected=%d first_seq=%d root_group_batches=%d group_members=%d segment_records=%d root_wall=%s root_cpu=%s", label, len(items), width, committed, rejected, first, groups, members, records, elapsed, spent)
}
func TestBacklogRoot328(t *testing.T) {
	// Uses the existing native ordered queue on already verified local pin
	// bodies, no changes to the remote import protocol or its retry behavior.
	raw, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_251_ROOT") + "/ingest84/corpus/real-cldr-crd-concat")
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []struct {
		base, label string
		size        int
	}{{os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "workspace-ext4", 4096}, {os.TempDir(), "tmpfs-64k", 65536}} {
		t.Run(x.label, func(t *testing.T) {
			var items []x326item
			seen := map[[32]byte]bool{}
			for i := 0; len(items) < 64; i++ {
				o := i * 7919 % (len(raw) - x.size)
				item := x326Item(t, raw[o:o+x.size])
				if !seen[item.rec.SHA] {
					seen[item.rec.SHA] = true
					items = append(items, item)
				}
			}
			for _, ws := range [][]int{{1, 8, 32}, {32, 1, 8}, {8, 32, 1}} {
				for _, w := range ws {
					x328panel(t, x.base, x.label, items, w)
				}
			}
		})
	}
}

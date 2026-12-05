//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"syscall"
	"testing"
	"time"
)

type lr24File struct {
	Name, SHA256 string
	Epoch        int
}
type lr24Object struct {
	key     string
	body    []byte
	expires bool
}

func lr24Measure(t *testing.T, l *repLab, epoch int, phase string) {
	t.Helper()
	var alloc, regular, payloadBlocks int64
	e := filepath.Walk(l.dir, func(p string, f os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if f.Mode().IsRegular() {
			n := f.Sys().(*syscall.Stat_t).Blocks * 512
			alloc += n
			regular++
			if filepath.Ext(p) == ".pack" || filepath.Ext(p) == ".seg" {
				payloadBlocks += n
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	x, e := l.s.computeStats(statsScope{})
	if e != nil {
		t.Fatal(e)
	}
	var packs []int64
	for _, p := range l.packIDs() {
		if !p.open {
			packs = append(packs, p.size)
		}
	}
	sort.Slice(packs, func(i, j int) bool { return packs[i] < packs[j] })
	t.Logf("LR24STAGE epoch=%d phase=%s allocB=%d packAllocB=%d statB=%d files=%d sealed=%d packedB=%d liveB=%d deadB=%d mixed=%d fullyDead=%d openB=%d sizes=%v", epoch, phase, alloc, payloadBlocks, x.ActualStoreFileBytes, regular, x.PackCount, x.PackFileBytes, x.PackedLiveBytes, x.PackedDeadBytes, x.PacksPartiallyDead, x.PacksFullyDead, x.OpenSegmentBytes, packs)
}

func lr24Read(t *testing.T, l *repLab, ent snapshotEntryV1, old []byte) {
	t.Helper()
	sum, e := decodeHexSHA256(ent.ManifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	m, e := l.s.readVerifiedManifest(ent.ManifestUUID, sum)
	if e != nil {
		t.Fatal(e)
	}
	rd := l.s.newManifestReader(m, byteRange{0, int64(len(old)) - 1})
	var all []byte
	for {
		b, e := rd.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		all = append(all, b...)
	}
	if !bytes.Equal(old, all) {
		t.Fatal("snapshot-only chunk replay changed")
	}
}

func lr24Signed(t *testing.T, l *repLab, gone string) {
	t.Helper()
	srv, signer := newTestServerAndSignerFor(t, l.s)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	n := 0
	for key, want := range l.want {
		for _, part := range []bool{false, true} {
			hdr := map[string]string{}
			expect := 200
			sub := want
			if part {
				hdr["Range"] = "bytes=13-1036"
				expect = 206
				sub = want[13:1037]
			}
			r := doSignedRequest(t, ts.Client(), ts.URL, signer, "GET", "/b/"+key, nil, hdr)
			b, e := io.ReadAll(r.Body)
			r.Body.Close()
			if e != nil || r.StatusCode != expect || !bytes.Equal(b, sub) || r.Header.Get("Content-Length") != strconv.Itoa(len(sub)) {
				t.Fatalf("signed %s partial=%t status=%d expect=%d: %v", key, part, r.StatusCode, expect, e)
			}
			n++
		}
	}
	r := doSignedRequest(t, ts.Client(), ts.URL, signer, "GET", "/b/"+gone, nil, nil)
	r.Body.Close()
	if r.StatusCode != 404 {
		t.Fatalf("expired key status=%d", r.StatusCode)
	}
	t.Logf("LR24IDENTITY signed=%d snapshotAndExpired=ok", n)
}

// Archive fragments are actual source release bytes, not valid independent
// archives. Insertion order is the only change in the clustered control.
func TestLR24SegmentRetention(t *testing.T) {
	dir := os.Getenv("LR24_CORPUS")
	if dir == "" {
		t.Skip("set LR24_CORPUS")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var files []lr24File
	if e = json.Unmarshal(raw, &files); e != nil {
		t.Fatal(e)
	}
	const partSize = 384 << 10
	keepEvery := 8
	if os.Getenv("LR24_KEEP_EVERY") == "2" {
		keepEvery = 2
	}
	var batches [3][]lr24Object
	for _, f := range files {
		if f.Epoch < 0 || f.Epoch >= len(batches) {
			t.Fatalf("invalid epoch: %d", f.Epoch)
		}
		b, e := os.ReadFile(filepath.Join(dir, f.Name))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
			t.Fatalf("bad fixture %s", f.Name)
		}
		for i, off := 0, 0; off < len(b); i, off = i+1, off+partSize {
			x := b[off:min(off+partSize, len(b))]
			if len(x) < 1037 {
				t.Fatalf("short fixture part: %s %d", f.Name, len(x))
			}
			batch := &batches[f.Epoch]
			*batch = append(*batch, lr24Object{fmt.Sprintf("e%d-%s-%03d", f.Epoch, f.Name, i), x, len(*batch)%keepEvery != 1})
		}
	}
	budget, e := strconv.ParseInt(os.Getenv("LR24_BUDGET_MIB"), 10, 64)
	if e != nil || budget < 1 || budget > 128 {
		t.Fatalf("invalid budget %d %v", budget, e)
	}
	clustered := os.Getenv("LR24_ORDER") == "clustered"
	natural := os.Getenv("LR24_SEAL") == "natural"
	if len(batches[0]) == 0 {
		t.Fatal("missing epoch zero")
	}
	batches[0][0].key = "anchor/first"
	t.Logf("LR24CONFIG targetB=%d budgetMiB=%d clustered=%t natural=%t keepEvery=%d", segTargetBytes, budget, clustered, natural, keepEvery)
	l := newRepLab(t, repModeOff)
	var pin snapshotEntryV1
	var snapID string
	old := batches[0][0].body
	for epoch, batch := range batches {
		if len(batch) < 9 {
			t.Fatal("insufficient input")
		}
		if clustered {
			sort.SliceStable(batch, func(i, j int) bool { return !batch[i].expires && batch[j].expires })
		}
		for _, obj := range batch {
			l.put(obj.key, obj.body)
		}
		if epoch == 0 {
			ent, e := l.s.captureSnapshotEntries("b", "anchor")
			if e != nil || len(ent) != 1 {
				t.Fatalf("capture len=%d %v", len(ent), e)
			}
			pin = ent[0]
			snapID = newUUIDv7()
			if e = l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ent}); e != nil {
				t.Fatal(e)
			}
		}
		if !natural {
			l.s.sealSegments()
		}
		lr24Measure(t, l, epoch, "after-ingest")
		var gone []string
		for _, o := range batch {
			if o.expires {
				if e = l.s.DeleteObject("b", o.key); e != nil {
					t.Fatal(e)
				}
				delete(l.want, o.key)
				gone = append(gone, o.key)
			}
		}
		l.close()
		zero := 0
		for _, key := range gone {
			if _, e = pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: key, KeepLast: &zero}, true); e != nil {
				t.Fatal(e)
			}
		}
		l.s, e = openStoreWith(l.dir, true, nsCheckpointDefault(), true)
		if e != nil {
			t.Fatal(e)
		}
		l.s.setRepMode(repModeOff)
		lr24Measure(t, l, epoch, "before-maint")
		if os.Getenv("LR24_ALIGN") == "1" {
			lr24DeadAligned(t, l, epoch)
		}

		for pass := 0; pass < 2; pass++ {
			opt := defaultMaintOptions()
			opt.MaxRewriteBytes = budget << 20
			opt.Wait = 3 * time.Second
			r, e := l.s.maintainOnline(context.Background(), opt)
			if e != nil || !r.LiveSetOK || len(r.Issues) != 0 || len(r.Quarantined) != 0 || r.Canceled || r.Deferred != "" || r.RewriteSourceBytes > opt.MaxRewriteBytes {
				t.Fatalf("native maintenance: %+v %v", r, e)
			}
			t.Logf("LR24PASS epoch=%d pass=%d candidate=%d deferred=%d sourceB=%d deferredB=%d writtenB=%d retired=%d reclaimedB=%d pending=%d", epoch, pass, r.CandidatePacks, r.PacksDeferred, r.RewriteSourceBytes, r.DeferredSourceBytes, r.BytesWritten, r.PacksRetired, r.PackBytesReclaimed, r.PendingPacks)
		}
		l.offline(func() {})
		lr24Measure(t, l, epoch, "reopen")
		desc, e := l.s.readSnapshot(snapID)
		if e != nil || len(desc.Entries) != 1 || desc.Entries[0].ManifestUUID != pin.ManifestUUID || desc.Entries[0].ManifestSHA256 != pin.ManifestSHA256 {
			t.Fatalf("snapshot descriptor changed %+v %v", desc, e)
		}
		lr24Read(t, l, pin, old)
		lr24Signed(t, l, gone[0])
	}
}

// Measure aligned ranges, without punching holes or changing the store. Pack
// checksums cover the payload; retaining a damaged immutable pack is NOT a
// viable patch. This models geometry for a future format that supports discard.
func lr24DeadAligned(t *testing.T, l *repLab, epoch int) {
	t.Helper()
	rr, e := l.s.computeReachability(false)
	if e != nil || !rr.OK() {
		t.Fatalf("reachability %v: healthy=%t", e, rr.OK())
	}
	live := rr.liveSet()
	var fs syscall.Statfs_t
	if e = syscall.Statfs(l.dir, &fs); e != nil {
		t.Fatal(e)
	}
	block := uint64(fs.Bsize)
	if block == 0 {
		t.Fatal("no fs block size")
	}
	st := l.s.packSnap()
	var payload, aligned, whole int64
	var ranges, mixed int
	for _, u := range packUsagesForState(st, live) {
		p := st.packs[u.idx]
		if p.open {
			continue
		}
		if u.fullyDead() {
			whole += p.size
			continue
		}
		if !u.partiallyDead() {
			continue
		}
		mixed++
		_, ents, e := loadPackFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range ents {
			if live.has(r.sha) || r.codec == packCodecDict || r.codec == packCodecNativeDict {
				continue
			}
			payload += int64(r.stored)
			first := (r.off + block - 1) / block
			end := (r.off + uint64(r.stored)) / block
			if end > first {
				aligned += int64((end - first) * block)
				ranges++
			}
		}
	}
	t.Logf("LR24ALIGN epoch=%d blockB=%d mixedPacks=%d deadPayloadB=%d alignedPayloadB=%d separateRanges=%d fullyDeadPackB=%d", epoch, block, mixed, payload, aligned, ranges, whole)
}

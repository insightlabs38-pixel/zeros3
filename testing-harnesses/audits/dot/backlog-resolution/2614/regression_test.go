package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNaturalBundleEncoderProvenance2614(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "source"))
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	sources := []string{"/tmp/zs-base235/zeros3.go", filepath.Join(runtime.GOROOT(), "bin", "go"), filepath.Join(runtime.GOROOT(), "lib", "time", "zoneinfo.zip")}
	for i, p := range sources {
		b, e := os.ReadFile(p)
		must(e)
		if i < 2 {
			b = b[:min(len(b), 4<<20)]
		}
		t.Logf("genuine source %s %d sha=%x", filepath.Base(p), len(b), sha256.Sum256(b))
		_, e = s.PutObject("fixture", fmt.Sprintf("body/%d", i), b, "", nil)
		must(e)
	}
	snap, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	plan, e := s.planBundleSnapshot(snap.SnapshotID)
	must(e)
	if len(plan.plan) < 32 {
		t.Fatal("insufficient native CDC plan", len(plan.plan))
	}
	batch := make([]compactCandidate, len(plan.plan))
	type coded struct {
		payload []byte
		codec   byte
	}
	canonical := make(map[[32]byte]coded, len(batch))
	comp := newCompressor(true)
	handles := &packHandles{scratch: true}
	defer handles.close()
	for i, d := range plan.plan {
		batch[i] = compactCandidate{sum: d.sha, size: int64(d.length)}
		c, e := s.codeBundleChunk(d, comp, handles, nil)
		must(e)
		canonical[d.sha] = coded{bytes.Clone(c.payload), c.codec}
	}
	for _, arm := range []struct {
		name            string
		tier            tier
		compress, dense bool
	}{{"raw-hot", tierHot, false, false}, {"ordinary-hot", tierHot, true, false}, {"ordinary-warm", tierWarm, true, false}, {"ordinary-cold-local", tierCold, true, false}, {"explicit-dense-cold", tierCold, true, true}} {
		t.Run(arm.name, func(t *testing.T) {
			dst, e := OpenStore(filepath.Join(dir, arm.name))
			must(e)
			old := nativeColdLocal
			nativeColdLocal = arm.dense
			defer func() { nativeColdLocal = old }()
			path, entries, e := dst.stagePack(arm.tier, batch, s.casRead, func(_ compactCandidate, e error) error { return e }, newCompressor(arm.compress))
			must(e)
			info, e := dst.publishPack(arm.tier, path, entries)
			must(e)
			must(dst.Close())
			dst, e = OpenStore(dst.root)
			must(e)
			defer dst.Close()
			type stats struct{ n, equal, stored, canonical, logical int64 }
			counts := map[byte]stats{}
			st := dst.packSnap()
			h := &packHandles{scratch: true}
			defer h.close()
			total, matched, matchedBytes := 0, 0, int64(0)
			for _, d := range plan.plan {
				loc, ok := st.lookup(d.sha)
				if !ok {
					t.Fatal("missing plan data")
				}
				raw, payload, e := st.readPackedRecordP(d.sha, loc, h, nil, false)
				must(e)
				if sha256.Sum256(raw) != d.sha || len(raw) != int(d.length) {
					t.Fatal("native proof")
				}
				exact := canonical[d.sha]
				x := counts[loc.codec]
				x.n++
				x.stored += int64(len(payload))
				x.canonical += int64(len(exact.payload))
				x.logical += int64(len(raw))
				if exact.codec == loc.codec && bytes.Equal(payload, exact.payload) {
					x.equal++
					matched++
					matchedBytes += int64(len(payload))
				}
				counts[loc.codec] = x
				total++
			}
			t.Logf("arm=%s actual sealed pack=%s native plan records=%d physical pack entries=%d exact=%d matched stored bytes=%d potential bitmap bytes=%d", arm.name, info.id, total, len(entries), matched, matchedBytes, (len(entries)+7)/8)
			for i := 0; i < 256; i++ {
				if x, ok := counts[byte(i)]; ok {
					t.Logf("arm=%s codec=%d records=%d exact=%d source stored=%d canonical bytes=%d logical=%d", arm.name, i, x.n, x.equal, x.stored, x.canonical, x.logical)
				}
			}
		})
	}
}

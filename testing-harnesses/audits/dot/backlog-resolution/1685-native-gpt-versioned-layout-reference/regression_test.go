package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeGPTGeneration1685(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "store"))
	ok(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	a := bytes.Clone(src[:4<<20])
	b := bytes.Clone(src[4<<20 : 6<<20])
	a2 := bytes.Clone(a)
	copy(a2[1<<20:(1<<20)+4096], src[6<<20:(6<<20)+4096])
	typ := "0fc63daf-8483-4772-8e79-3d69d8477de4"
	ok(s.CreateBucket("reference"))
	put := func(k string, body []byte) *ComposeSource {
		x, e := s.PutObject("reference", k, body, "", nil)
		ok(e)
		return &ComposeSource{Bucket: "reference", Key: k, ETag: x.etag}
	}
	p0, p1, p2 := put("old-part", a), put("stable-part", b), put("new-part", a2)
	const size int64 = 24 << 20
	const disk = "12d41e02-380b-4d0c-a196-87fea7d03408"
	const id0 = "7b819b62-8984-4ceb-a047-93e2f7d77108"
	const id1 = "fa07ba52-8976-4d4f-80e2-67d913fa5008"
	plan := imageGPTPlan{Version: 1, Size: size, Sector: 512, DiskGUID: disk, Partitions: []imageGPTPartition{
		{Start: 1 << 20, Length: int64(len(a)), Type: typ, GUID: id0, Name: "system", Source: p0},
		{Start: 12 << 20, Length: int64(len(b)), Type: typ, GUID: id1, Name: "data", Source: p1},
	}}
	expected := func(p imageGPTPlan, first []byte) []byte {
		_, req, e := imageGPTMake(p)
		ok(e)
		out := make([]byte, size)
		copy(out, req.Ranges[0].Data)
		copy(out[size-int64(len(req.Ranges[len(req.Ranges)-1].Data)):], req.Ranges[len(req.Ranges)-1].Data)
		copy(out[p.Partitions[0].Start:], first)
		copy(out[p.Partitions[1].Start:], b)
		return out
	}
	wantOld := expected(plan, a)
	oldHash := sha256.Sum256(wantOld)
	plan.SHA256 = hex.EncodeToString(oldHash[:])
	old, e := s.ImageComposeGPT(context.Background(), plan)
	ok(e)
	next := plan
	next.Partitions = append([]imageGPTPartition(nil), plan.Partitions...)
	next.Partitions[0].Source = p2
	next.Partitions[1].Start = 16 << 20
	wantNew := expected(next, a2)
	newHash := sha256.Sum256(wantNew)
	next.SHA256 = hex.EncodeToString(newHash[:])
	_, req, e := imageGPTMake(next)
	ok(e)
	req.Into.Volume, req.Into.Expect = old.Volume, old.Generation
	start := time.Now()
	now, e := s.Compose(context.Background(), req)
	ok(e)
	if now.Volume != old.Volume || now.Generation != old.Generation+1 {
		t.Fatal("native atomic new generation")
	}
	if _, e = s.Compose(context.Background(), req); e == nil {
		t.Fatal("stale expected generation accepted")
	}
	roots, e := s.VolumeGenerations(now.Volume)
	ok(e)
	if len(roots) != 2 {
		t.Fatal("unexpected generation after stale attempt", roots)
	}
	changes, _, e := s.VolumeChanges(now.Volume, old.Generation, now.Generation, 0, 0)
	ok(e)
	var changed int64
	for _, x := range changes {
		changed += x.Len
	}
	t.Logf("gpt1685 changed_ranges=%d changed_bytes=%d native_generation_ms=%.3f reused=%d copied=%d", len(changes), changed, float64(time.Since(start).Microseconds())/1000, now.Reused, now.Copied)
	for _, k := range []string{"old-part", "new-part", "stable-part"} {
		ok(s.DeleteObject("reference", k))
	}
	keep := 0
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "reference", KeepLast: &keep})
	ok(e)
	ok(s.ApplyHistoryPrune(&pr))
	rr, e := s.reachabilityScan(false, nil)
	ok(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	co := defaultCompactOptions()
	co.PackSmall = true
	_, e = s.compactLive(rr.liveSet(), co)
	ok(e)
	for _, x := range []struct {
		gen  uint64
		want []byte
		path string
	}{{old.Generation, wantOld, "old.raw"}, {now.Generation, wantNew, "new.raw"}} {
		f := filepath.Join(dir, x.path)
		_, e = imgRestore(imgLocal{s}, now.Volume, f, ImageRestore{Gen: x.gen, Format: "raw"})
		ok(e)
		got, e := os.ReadFile(f)
		ok(e)
		if !bytes.Equal(got, x.want) {
			t.Fatal("native raw after source retirement", x.gen)
		}
		tool := os.Getenv("ZEROS3_1685_SFDISK")
		if tool != "" {
			cmd := exec.Command(tool, "--verify", f)
			out, e := cmd.CombinedOutput()
			if e != nil {
				t.Fatalf("sfdisk %s %v", out, e)
			}
			t.Logf("gpt1685 sfdisk %s", out)
		}
	}
	q := filepath.Join(dir, "next-over-old.qcow2")
	res, e := imgRestore(imgLocal{s}, now.Volume, q, ImageRestore{Gen: now.Generation, Format: "qcow2", Base: old.Generation, Backing: filepath.Join(dir, "old.raw")})
	ok(e)
	states, done, e := imgOpenStates(q, "qcow2", true, true)
	ok(e)
	defer done()
	st := states[len(states)-1]
	if st.size != size {
		t.Fatal("virtual backing chain size")
	}
	got := make([]byte, size)
	for off := 0; off < len(got); off += 1 << 20 {
		end := min(len(got), off+(1<<20))
		ok(st.fill(got[off:end], int64(off)))
	}
	if !bytes.Equal(got, wantNew) {
		t.Fatal("incremental native image exact")
	}
	info, e := os.Stat(q)
	ok(e)
	t.Logf("gpt1685 qcow_host=%d result=%+v", info.Size(), res)
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}

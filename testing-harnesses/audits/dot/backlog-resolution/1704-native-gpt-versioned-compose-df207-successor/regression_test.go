package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

type partition1671 struct {
	first, last   uint64
	typ, id, name string
}

func guid1671(id string) ([16]byte, error) {
	var out [16]byte
	if !validSnapshotID(id) {
		return out, fmt.Errorf("GUID encoding")
	}
	b, e := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if e != nil {
		return out, e
	}
	copy(out[:], b)
	out[0], out[3] = out[3], out[0]
	out[1], out[2] = out[2], out[1]
	out[4], out[5] = out[5], out[4]
	out[6], out[7] = out[7], out[6]
	return out, nil
}
func gpt1671(sector, total uint64, disk string, parts []partition1671) (head, tail []byte, err error) {
	if sector != 512 && sector != 4096 || len(parts) > 128 {
		return nil, nil, fmt.Errorf("GPT geometry")
	}
	es := uint64(128*128) / sector
	if total < 2*es+4 {
		return nil, nil, fmt.Errorf("GPT disk too small")
	}
	first, last := 2+es, total-es-2
	diskID, e := guid1671(disk)
	if e != nil || diskID == ([16]byte{}) {
		return nil, nil, fmt.Errorf("disk GUID")
	}
	entries := make([]byte, 128*128)
	seen := map[[16]byte]bool{}
	var previous uint64
	for i, p := range parts {
		typ, e := guid1671(p.typ)
		if e != nil || typ == ([16]byte{}) {
			return nil, nil, fmt.Errorf("type GUID")
		}
		id, e := guid1671(p.id)
		if e != nil || id == ([16]byte{}) || seen[id] || id == diskID {
			return nil, nil, fmt.Errorf("partition GUID")
		}
		seen[id] = true
		if p.first < first || p.last < p.first || p.last > last || i > 0 && p.first <= previous {
			return nil, nil, fmt.Errorf("partition interval")
		}
		previous = p.last
		name := utf16.Encode([]rune(p.name))
		if len(name) > 36 || strings.ContainsRune(p.name, 0) {
			return nil, nil, fmt.Errorf("partition name")
		}
		o := entries[i*128 : (i+1)*128]
		copy(o[:16], typ[:])
		copy(o[16:32], id[:])
		binary.LittleEndian.PutUint64(o[32:], p.first)
		binary.LittleEndian.PutUint64(o[40:], p.last)
		for j, c := range name {
			binary.LittleEndian.PutUint16(o[56+j*2:], c)
		}
	}
	header := func(self, other, array uint64) []byte {
		b := make([]byte, sector)
		copy(b, "EFI PART")
		binary.LittleEndian.PutUint32(b[8:], 0x10000)
		binary.LittleEndian.PutUint32(b[12:], 92)
		binary.LittleEndian.PutUint64(b[24:], self)
		binary.LittleEndian.PutUint64(b[32:], other)
		binary.LittleEndian.PutUint64(b[40:], first)
		binary.LittleEndian.PutUint64(b[48:], last)
		copy(b[56:72], diskID[:])
		binary.LittleEndian.PutUint64(b[72:], array)
		binary.LittleEndian.PutUint32(b[80:], 128)
		binary.LittleEndian.PutUint32(b[84:], 128)
		binary.LittleEndian.PutUint32(b[88:], crc32.ChecksumIEEE(entries))
		binary.LittleEndian.PutUint32(b[16:], crc32.ChecksumIEEE(b[:92]))
		return b
	}
	mbr := make([]byte, sector)
	mbr[446+1], mbr[446+2], mbr[446+3] = 0, 2, 0
	mbr[446+4] = 0xee
	mbr[446+5], mbr[446+6], mbr[446+7] = 0xff, 0xff, 0xff
	binary.LittleEndian.PutUint32(mbr[454:], 1)
	binary.LittleEndian.PutUint32(mbr[458:], uint32(min(total-1, uint64(0xffffffff))))
	mbr[510], mbr[511] = 0x55, 0xaa
	head = append(mbr, header(1, total-1, 2)...)
	head = append(head, entries...)
	tail = append(bytes.Clone(entries), header(total-1, 1, total-es-1)...)
	return
}

func TestBacklogNativeGPTCommand1678(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	a := bytes.Clone(source[:8<<20])
	clear(a[3<<20 : 4<<20])
	b := bytes.Clone(source[6<<20 : 8<<20])
	sa, sb := sha256.Sum256(a), sha256.Sum256(b)
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	va, e := s.VolumeImport(bytes.NewReader(a), int64(len(a)), VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	ok(s.CreateBucket("reference"))
	ent, e := s.PutObject("reference", "partition", b, "application/octet-stream", nil)
	ok(e)
	diskSize := int64(24 << 20)
	type image struct {
		vol    string
		gen    uint64
		sector uint64
		want   string
	}
	var imgs []image
	for i, sector := range []uint64{512, 4096} {
		disk := fmt.Sprintf("12d41e02-380b-4d0c-a196-87fea7d0340%d", i)
		typ := "0fc63daf-8483-4772-8e79-3d69d8477de4"
		parts := []partition1671{{(1 << 20) / sector, (9<<20)/sector - 1, typ, fmt.Sprintf("7b819b62-8984-4ceb-a047-93e2f7d7710%d", i), "source-volume"},
			{(12 << 20) / sector, (14<<20)/sector - 1, typ, fmt.Sprintf("fa07ba52-8976-4d4f-80e2-67d913fa500%d", i), "object-資料"}}
		head, tail, e := gpt1671(sector, uint64(diskSize)/sector, disk, parts)
		ok(e)
		bad := slices1671(parts)
		bad[1].first = bad[0].last
		if _, _, e = gpt1671(sector, uint64(diskSize)/sector, disk, bad); e == nil {
			t.Fatal("overlap accepted")
		}
		bad = slices1671(parts)
		bad[1].id = bad[0].id
		if _, _, e = gpt1671(sector, uint64(diskSize)/sector, disk, bad); e == nil {
			t.Fatal("duplicate GUID accepted")
		}
		// Large logical LBA metadata only: protective MBR must saturate at 2^32-1.
		huge, _, e := gpt1671(sector, 1<<34, disk, parts)
		ok(e)
		if binary.LittleEndian.Uint32(huge[458:]) != 0xffffffff {
			t.Fatal("protective MBR overflow")
		}
		plan := imageGPTPlan{Version: 1, Size: diskSize, Sector: int64(sector), DiskGUID: disk, Partitions: []imageGPTPartition{
			{Start: 1 << 20, Length: 8 << 20, Type: typ, GUID: parts[0].id, Name: parts[0].name, Source: &ComposeSource{Volume: va.Volume, Generation: va.Gen, Commitment: hex.EncodeToString(va.commit[:])}},
			{Start: 12 << 20, Length: 2 << 20, Type: typ, GUID: parts[1].id, Name: parts[1].name, Source: &ComposeSource{Bucket: "reference", Key: "partition", ETag: ent.etag}},
		}}
		_, check, e := imageGPTMake(plan)
		ok(e)
		if !bytes.Equal(check.Ranges[0].Data, head) || !bytes.Equal(check.Ranges[len(check.Ranges)-1].Data, tail) {
			t.Fatal("native metadata differs from independently qualified reference")
		}

		// Expected complete SHA computed from a stream of exact source bytes and
		// opaque partition metadata; no preconstructed raw input image.
		h := sha256.New()
		zero := make([]byte, 64<<10)
		zeros := func(n int64) {
			for n > 0 {
				k := min(n, int64(len(zero)))
				h.Write(zero[:k])
				n -= k
			}
		}
		h.Write(head)
		zeros(1<<20 - int64(len(head)))
		h.Write(a)
		zeros(3 << 20)
		h.Write(b)
		zeros(diskSize - (14 << 20) - int64(len(tail)))
		h.Write(tail)
		plan.SHA256 = hex.EncodeToString(h.Sum(nil))
		start := time.Now()
		res, e := s.ImageComposeGPT(context.Background(), plan)
		ok(e)
		if res.ComposeIntoResult == nil || res.Size != diskSize || res.Reused == 0 {
			t.Fatalf("native composed volume %+v", res)
		}
		t.Logf("gpt1678 sector=%d total=%d metadata=%d reused=%d copied=%d elapsed_ms=%.3f SHA=%s", sector, diskSize, len(head)+len(tail), res.Reused, res.Copied, float64(time.Since(start).Microseconds())/1000, plan.SHA256)
		imgs = append(imgs, image{res.Volume, res.Generation, sector, plan.SHA256})
	}
	// Native command dispatcher on an actual offline store. Let the native
	// implementation allocate GUIDs; do not infer an expected complete SHA
	// until the generated identities are returned.
	cliPlan := imageGPTPlan{Version: 1, Size: diskSize, Sector: 512, Partitions: []imageGPTPartition{
		{Start: 1 << 20, Length: 8 << 20, Type: "0fc63daf-8483-4772-8e79-3d69d8477de4", Name: "volume", Source: &ComposeSource{Volume: va.Volume, Generation: va.Gen, Commitment: hex.EncodeToString(va.commit[:])}},
		{Start: 12 << 20, Length: 2 << 20, Type: "0fc63daf-8483-4772-8e79-3d69d8477de4", Name: "reserved"},
	}}
	p, e := json.Marshal(cliPlan)
	ok(e)
	planFile := filepath.Join(dir, "plan.json")
	ok(os.WriteFile(planFile, p, 0600))
	ok(s.Close())
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeGPTCLI1678$", "--", "gpt", "-store", root, planFile)
	cmd.Env = append(os.Environ(), "ZS_GPT_CLI_TEST=1")
	out, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatalf("native CLI %s %v", out, e)
	}
	var cr imageGPTResult
	ok(json.Unmarshal(out, &cr))
	if cr.Volume == "" || cr.Layout.DiskGUID == "" || cr.Layout.Partitions[0].GUID == cr.Layout.Partitions[1].GUID || cr.Layout.Partitions[1].GUID == "" {
		t.Fatal("native generated layout identity")
	}
	s, e = OpenStore(root)
	ok(e)
	// Sources are independent roots, not dependencies that must stay live.
	ok(s.VolumeDelete(va.Volume))
	ok(s.DeleteObject("reference", "partition"))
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
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	defer s.Close()
	for _, img := range imgs {
		rd, e := s.VolumeOpenReader(img.vol, img.gen)
		ok(e)
		p := filepath.Join(dir, fmt.Sprintf("image-%d.raw", img.sector))
		f, e := os.Create(p)
		ok(e)
		h := sha256.New()
		n, e := io.Copy(io.MultiWriter(f, h), io.NewSectionReader(rd, 0, diskSize))
		ok(e)
		ok(f.Close())
		ok(rd.Close())
		if n != diskSize || hex.EncodeToString(h.Sum(nil)) != img.want {
			t.Fatal("native full image proof after source retirement")
		}
		cmd := exec.Command("python3", "/tmp/zs-resume/studies/1678/verify.py", p, fmt.Sprint(img.sector), hex.EncodeToString(sa[:]), hex.EncodeToString(sb[:]), img.want)
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatalf("independent GPT parse: %s %v", out, e)
		}
		t.Logf("gpt1678 independent %s", out)
		if tool := os.Getenv("ZEROS3_1678_SFDISK"); tool != "" {
			args := []string{"--verify", "--sector-size", fmt.Sprint(img.sector), p}
			cmd = exec.Command(tool, args...)
			out, e = cmd.CombinedOutput()
			if e != nil {
				t.Fatalf("sfdisk verify: %s %v", out, e)
			}
			t.Logf("gpt1678 sfdisk %s", out)
		}
	}
	rd, e := s.VolumeOpenReader(cr.Volume, cr.Generation)
	ok(e)
	reserved := make([]byte, 64<<10)
	_, e = rd.ReadAt(reserved, 12<<20)
	ok(e)
	if !bytes.Equal(reserved, make([]byte, len(reserved))) {
		t.Fatal("native reserved blank partition")
	}
	ok(rd.Close())
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
func slices1671(s []partition1671) []partition1671 { return append([]partition1671(nil), s...) }

func TestBacklogNativeGPTCLI1678(t *testing.T) {
	if os.Getenv("ZS_GPT_CLI_TEST") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runImage(os.Args[i+1:])
			os.Exit(0)
		}
	}
	t.Fatal("missing cli args")
}
func TestBacklogNativeGPTGeometry1678(t *testing.T) {
	typ := "0fc63daf-8483-4772-8e79-3d69d8477de4"
	plan := imageGPTPlan{Version: 1, Size: 32 << 20, Sector: 4096}
	for i := 0; i < 129; i++ {
		plan.Partitions = append(plan.Partitions, imageGPTPartition{Start: 1<<20 + int64(i)*4096, Length: 4096, Type: typ, Name: "reserved"})
	}
	layout, req, e := imageGPTMake(plan)
	if e != nil {
		t.Fatal(e)
	}
	h := req.Ranges[0].Data
	if binary.LittleEndian.Uint32(h[4096+80:]) != 256 || len(layout.Partitions) != 129 {
		t.Fatal("larger standard GPT entry array")
	}
	bad := plan
	bad.Partitions = append([]imageGPTPartition(nil), plan.Partitions...)
	bad.Partitions[1].Start = bad.Partitions[0].Start
	if _, _, e = imageGPTMake(bad); e == nil {
		t.Fatal("overlap accepted")
	}
	bad = plan
	bad.Partitions = append([]imageGPTPartition(nil), plan.Partitions...)
	bad.Partitions[0].SourceOffset = 4096
	if _, _, e = imageGPTMake(bad); e == nil {
		t.Fatal("source offset without source")
	}
	bad = plan
	bad.Partitions = append([]imageGPTPartition(nil), plan.Partitions...)
	bad.Partitions[0].Name = strings.Repeat("資料", 20)
	if _, _, e = imageGPTMake(bad); e == nil {
		t.Fatal("GPT name overflow")
	}
}

func TestBacklogNativeGPTGeneration1704(t *testing.T) {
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
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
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
	next.Volume, next.Expect = old.Volume, old.Generation
	next.Partitions[0].Attributes = "0x8000000000000001"
	wantNew = expected(next, a2)
	newHash = sha256.Sum256(wantNew)
	next.SHA256 = hex.EncodeToString(newHash[:])
	start := time.Now()
	now, e := s.ImageComposeGPT(context.Background(), next)
	ok(e)
	if now.Volume != old.Volume || now.Generation != old.Generation+1 {
		t.Fatal("native atomic new generation")
	}
	if _, e = s.ImageComposeGPT(context.Background(), next); e == nil {
		t.Fatal("stale expected generation accepted")
	}
	bad := next
	bad.Expect = 0
	if _, e = s.ImageComposeGPT(context.Background(), bad); e == nil {
		t.Fatal("missing expect")
	}
	bad = next
	bad.Expect = now.Generation
	bad.Size += 512
	bad.SHA256 = ""
	if _, e = s.ImageComposeGPT(context.Background(), bad); e == nil {
		t.Fatal("size-changing update")
	}
	_, layoutReq, e := imageGPTMake(next)
	ok(e)
	if binary.LittleEndian.Uint64(layoutReq.Ranges[0].Data[2*512+48:]) != 0x8000000000000001 {
		t.Fatal("attributes")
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
	t.Logf("gpt1704 changed_ranges=%d changed_bytes=%d native_generation_ms=%.3f reused=%d copied=%d", len(changes), changed, float64(time.Since(start).Microseconds())/1000, now.Reused, now.Copied)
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
			t.Logf("gpt1704 sfdisk %s", out)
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
	t.Logf("gpt1704 qcow_host=%d result=%+v", info.Size(), res)
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}

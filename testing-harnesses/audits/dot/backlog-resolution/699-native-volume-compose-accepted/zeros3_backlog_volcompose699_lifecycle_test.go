package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogVolumeComposeLifecycle699(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	g := VolumeGeometry{Block: 4096, Fanout: 64}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_699_ROOT"), "fused684-study/qkv.safetensors"))
	if e != nil {
		t.Fatal(e)
	}
	a := raw[:512<<10]
	b := raw[1<<20 : 3<<19]
	put := func(k string, p []byte) *objectEntry {
		done := s.beginOp()
		defer done()
		in, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), overlapFlush: true})
		if e != nil {
			t.Fatal(e)
		}
		v, e := s.commitIngested("b", k, in, "application/octet-stream", nil, putCondition{})
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	old := put("obj", a)
	entries, e := s.captureSnapshotEntries("b", "")
	if e != nil || len(entries) != 1 {
		t.Fatal("snapshot", e)
	}
	id := newUUIDv7()
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	put("obj", b)
	volume, e := s.VolumeImport(bytes.NewReader(b), int64(len(b)), g)
	if e != nil {
		t.Fatal(e)
	}
	ft, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	defer ft.Close()
	for _, file := range []struct {
		name string
		data []byte
	}{{"large", a[4096:300000]}, {"tiny", []byte("inline ordinary file")}} {
		f, e := ft.OpenFile(file.name, os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if n, e := f.WriteAt(file.data, 0); e != nil || n != len(file.data) {
			t.Fatal(e, n)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	tr, e := ft.Commit()
	if e != nil {
		t.Fatal(e)
	}
	vs, ts := volume.Commitment(), tr.Commitment()
	sources := []ComposeSource{
		{Bucket: "b", Key: "obj", Version: old.manifestUUID, ETag: old.etag},
		{Snapshot: id, Key: "obj"},
		{Bucket: "b", Key: "obj"},
		{Volume: volume.Volume, Generation: volume.Gen, Commitment: hex.EncodeToString(vs[:])},
		{Tree: tr.Tree, Generation: tr.Gen, Commitment: hex.EncodeToString(ts[:]), Path: "large"},
		{Tree: tr.Tree, Generation: tr.Gen, Path: "tiny"},
	}
	data := [][]byte{a, a, b, b, a[4096:300000], []byte("inline ordinary file")}
	var ranges []ComposeRange
	var want []byte
	for i, p := range data {
		j := i
		off := 0
		if i < 5 {
			off = 13 + i*31
		}
		n := int64(len(p) - off)
		if i < 5 {
			n -= 217
		}
		ranges = append(ranges, ComposeRange{Source: &j, Offset: int64(off), Length: &n})
		want = append(want, p[off:off+int(n)]...)
	}
	ranges = append(ranges, ComposeRange{Zeros: 8193}, ComposeRange{Data: []byte("literal-tail")})
	want = append(want, make([]byte, 8193)...)
	want = append(want, []byte("literal-tail")...)
	sum := sha256.Sum256(want)
	size := int64(len(want))
	req := VolumeComposeRequest{Version: 1, Sources: sources, Ranges: ranges, Size: &size, SHA256: hex.EncodeToString(sum[:])}
	read := func(r *VolumeRoot, w []byte) {
		t.Helper()
		v, e := s.VolumeOpenReader(r.Volume, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer v.Close()
		got := make([]byte, len(w))
		n, e := v.ReadAt(got, 0)
		if e != nil && e != io.EOF || n != len(w) || !bytes.Equal(got, w) {
			t.Fatal("exact native output", n, e)
		}
	}
	for _, geo := range []VolumeGeometry{g, {Block: 65536, Fanout: 64}} {
		res, e := s.VolumeCompose(t.Context(), req, geo)
		if e != nil || res.Root == nil || res.SHA256 != req.SHA256 || res.Copied+res.Mapped != size || len(res.Sources) != len(sources) {
			t.Fatal("native history/snapshot/tree", res, e)
		}
		if res.Sources[0].Version != old.manifestUUID || res.Sources[1].Version != old.manifestUUID || res.Sources[3].Generation != volume.Gen {
			t.Fatal("resolved immutable source identities", res.Sources)
		}
		read(res.Root, want)
		t.Logf("native mixed source geometry=%d mapped=%d copied=%d", geo.Block, res.Mapped, res.Copied)
	}
	heads, e := s.volumeHeads()
	if e != nil {
		t.Fatal(e)
	}
	count := len(heads)
	bad := req
	bad.SHA256 = fmt.Sprintf("%064x", 1)
	if got, e := s.VolumeCompose(t.Context(), bad, g); !errors.Is(e, errComposeSum) || got.Root != nil {
		t.Fatal("expected digest refusal", got, e)
	}
	bad = req
	z := size + 1
	bad.Size = &z
	if got, e := s.VolumeCompose(t.Context(), bad, g); !errors.Is(e, errComposeSum) || got.Root != nil {
		t.Fatal("expected size refusal", got, e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, e := s.VolumeCompose(ctx, req, g); !errors.Is(e, context.Canceled) || got.Root != nil {
		t.Fatal("cancel", got, e)
	}
	heads, e = s.volumeHeads()
	if e != nil || len(heads) != count {
		t.Fatal("failed request published a volume", len(heads), count, e)
	}
	only := VolumeComposeRequest{Version: 1, Ranges: []ComposeRange{{Zeros: 1 << 20}, {Data: []byte("end")}}}
	got, e := s.VolumeCompose(t.Context(), only, g)
	if e != nil || got.Mapped != 1<<20 || got.Copied != 3 {
		t.Fatal("zero/literal recipe", got, e)
	}
	read(got.Root, append(make([]byte, 1<<20), []byte("end")...))
	payload, e := json.Marshal(req)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "recipe.json")
	if e = os.WriteFile(path, payload, 0600); e != nil {
		t.Fatal(e)
	}
	heads, e = s.volumeHeads()
	if e != nil {
		t.Fatal(e)
	}
	oldheads := map[string]bool{}
	for _, r := range heads {
		oldheads[r.Volume] = true
	}
	if e = s.volumeCommand("compose", path, volArgs{geo: g}); e != nil {
		t.Fatal("CLI local recipe", e)
	}
	heads, e = s.volumeHeads()
	if e != nil || len(heads) != len(oldheads)+1 {
		t.Fatal("CLI new volume", e, len(heads))
	}
	for _, r := range heads {
		if !oldheads[r.Volume] {
			read(r, want)
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}

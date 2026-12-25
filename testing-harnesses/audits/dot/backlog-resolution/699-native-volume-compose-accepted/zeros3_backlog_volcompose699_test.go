package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func compose681Size(t *testing.T, path string) (logical, allocated int64) {
	t.Helper()
	e := filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if i.Mode().IsRegular() {
			logical += i.Size()
			if x, ok := i.Sys().(*syscall.Stat_t); ok {
				allocated += x.Blocks * 512
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}
func compose681CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func compose681Direct(s *Store, ctx context.Context, req ComposeRequest, g VolumeGeometry) (*VolumeRoot, error) {
	// Local reference reusing the exact native source resolver and pins. Tar sources
	// deliberately absent from this experiment; no new production API or auth.
	defer s.beginOp()()
	held := &composeHeld{s, map[string]*SnapshotView{}, map[string]*VolumeReader{}, map[string]*FileTreeReader{}}
	defer held.close()
	in := make([]*composeInput, len(req.Sources))
	for i := range in {
		p, _, e := held.open(&req.Sources[i])
		if e != nil {
			return nil, e
		}
		in[i] = p
	}
	pieces, total, e := composePlan(req.Ranges, in)
	if e != nil {
		return nil, e
	}
	rd := &composeReader{ctx: ctx, pieces: pieces}
	defer rd.close()
	return s.VolumeImport(rd, total, g)
}
func TestBacklogNativeVolumeCompose699(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_699_ROOT")
	a, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(a) < 4<<20 {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join("/tmp/zs-qwen572", "base-subset.safetensors"))
	if e != nil || len(b) < 8<<20 {
		t.Fatal(e)
	}
	b = b[:8<<20]
	for _, unaligned := range []bool{false, true} {
		for round := 0; round < 3; round++ {
			for j := 0; j < 3; j++ {
				arm := (round + j) % 3
				func() {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(a), true, ingestOptions{size: int64(len(a)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", "original", ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					geo := VolumeGeometry{Block: 4096, Fanout: 64}
					base, e := s.VolumeImport(bytes.NewReader(b), int64(len(b)), geo)
					if e != nil {
						t.Fatal(e)
					}
					idx0, idx1 := 0, 1
					n0, n1, n2 := int64(2<<20), int64(3<<20), int64(1<<20)
					off0, off1, off2 := int64(0), int64(1<<20), int64(3<<20)
					literal := bytes.Repeat([]byte{71}, 4096)
					if unaligned {
						off0 = 17
						off1 += 29
						off2 += 101
						literal = literal[:37]
					}
					want := append([]byte{}, a[off0:off0+n0]...)
					want = append(want, b[off1:off1+n1]...)
					want = append(want, make([]byte, 128<<10)...)
					want = append(want, literal...)
					want = append(want, a[off2:off2+n2]...)
					wantSHA := sha256.Sum256(want)
					commit := base.Commitment()
					req := ComposeRequest{Version: 1, Bucket: "b", Key: "intermediate", Sources: []ComposeSource{{Bucket: "b", Key: "original"}, {Volume: base.Volume, Generation: base.Gen, Commitment: hex.EncodeToString(commit[:])}}, Ranges: []ComposeRange{{Source: &idx0, Offset: off0, Length: &n0}, {Source: &idx1, Offset: off1, Length: &n1}, {Zeros: 128 << 10}, {Data: literal}, {Source: &idx0, Offset: off2, Length: &n2}}, SHA256: hex.EncodeToString(wantSHA[:])}
					logical0, alloc0 := compose681Size(t, dir)
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at, ct := time.Now(), compose681CPU()
					var out *VolumeRoot
					if arm == 0 {
						res, e := s.Compose(t.Context(), req)
						if e != nil || res.SHA256 != req.SHA256 {
							t.Fatal("native intermediate exact", e, res)
						}
						out, e = s.VolumeImportObject("b", "intermediate", geo)
						if e != nil {
							t.Fatal(e)
						}
					} else if arm == 1 {
						out, e = compose681Direct(s, t.Context(), req, geo)
						if e != nil {
							t.Fatal(e)
						}
					} else {
						vc, e := s.VolumeCompose(t.Context(), VolumeComposeRequest{Version: req.Version, Sources: req.Sources, Ranges: req.Ranges, Size: req.Size, SHA256: req.SHA256}, geo)
						if e != nil || vc.Root == nil || vc.SHA256 != req.SHA256 || vc.Mapped+vc.Copied != int64(len(want)) {
							t.Fatal("native compose result", vc, e)
						}
						out = vc.Root
						if vc.Mapped < int64(len(want))*9/10 {
							t.Fatal("native expected extent reuse", vc.Mapped, vc.Copied)
						}
						t.Logf("compose699 mapped=%d literal_or_edges=%d", vc.Mapped, vc.Copied)
					}
					wall, cpu := time.Since(at), compose681CPU()-ct
					runtime.ReadMemStats(&m1)
					logical1, alloc1 := compose681Size(t, dir)
					r, e := s.VolumeOpenReader(out.Volume, out.Gen)
					if e != nil {
						t.Fatal(e)
					}
					got := make([]byte, len(want))
					n, e := r.ReadAt(got, 0)
					if e != nil && e != io.EOF || n != len(want) || !bytes.Equal(got, want) {
						t.Fatal("complete exact resulting volume", arm, n, e)
					}
					for q := 0; q < 24; q++ {
						off := int64((q * 91343) % (len(want) - 4096))
						p := make([]byte, 4096)
						if n, e = r.ReadAt(p, off); e != nil || n != len(p) || !bytes.Equal(p, want[off:off+4096]) {
							t.Fatal("exact selected volume", off, n, e)
						}
					}
					r.Close()
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal("native source/result deep", e, v.Issues)
					}
					t.Logf("compose_to_volume unaligned=%t round=%d arm=%d result_bytes=%d allocated_delta=%d logical_file_delta=%d cpu=%s wall=%s allocated_memory=%d tree_data=%d tree_zero=%d overlay_rows=%d", unaligned, round, arm, len(want), alloc1-alloc0, logical1-logical0, cpu, wall, m1.TotalAlloc-m0.TotalAlloc, out.Data, out.Zero, out.Rows)
				}()
			}
		}
	}
}

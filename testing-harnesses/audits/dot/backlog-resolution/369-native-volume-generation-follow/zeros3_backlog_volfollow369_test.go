package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type follow369Result struct {
	r *VolumeReader
	e error
}

func follow369Start(s *Store, ctx context.Context, vol string, after uint64) <-chan follow369Result {
	c := make(chan follow369Result, 1)
	go func() { r, e := s.VolumeWaitReader(ctx, vol, after); c <- follow369Result{r, e} }()
	return c
}
func follow369Get(t *testing.T, c <-chan follow369Result) follow369Result {
	t.Helper()
	select {
	case r := <-c:
		return r
	case <-time.After(10 * time.Second):
		t.Fatal("follower stuck")
		return follow369Result{}
	}
}
func follow369Wait(t *testing.T, s *Store, id string, count int) *volumeWaiters {
	t.Helper()
	end := time.Now().Add(10 * time.Second)
	for time.Now().Before(end) {
		s.vols.mu.Lock()
		w := s.vols.follow[id]
		n := 0
		if w != nil {
			n = w.n
		}
		s.vols.mu.Unlock()
		if n == count {
			return w
		}
		runtime.Gosched()
	}
	t.Fatal("registration did not reach", count)
	return nil
}
func TestBacklogVolumeFollow369(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	data, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	body := bytes.Clone(data[1<<20 : 2<<20])
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v, e := s.VolumeImport(bytes.NewReader(body), int64(len(body)), VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	v2, e := s.VolumeCreate(4096, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	first, e := s.VolumeWaitReader(ctx, v.Volume, 0)
	if e != nil || first.Root().Gen != v.Gen {
		t.Fatal(e)
	}
	first.Close()
	var cs []<-chan follow369Result
	for range 32 {
		cs = append(cs, follow369Start(s, ctx, v.Volume, v.Gen))
	}
	signal := follow369Wait(t, s, v.Volume, 32)
	// A distinct native writer must not wake this volume's followers.
	other, e := s.VolumeOpenWriter(v2.Volume, v2.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = other.WriteAt([]byte{7}, 0); e != nil {
		t.Fatal(e)
	}
	if _, e = other.Commit(); e != nil {
		t.Fatal(e)
	}
	other.Close()
	select {
	case <-signal.ready:
		t.Fatal("unrelated publication woke followers")
	default:
	}
	// Context cancellation removes only the canceled subscription.
	cc, stop := context.WithCancel(ctx)
	c := follow369Start(s, cc, v.Volume, v.Gen)
	follow369Wait(t, s, v.Volume, 33)
	stop()
	if r := follow369Get(t, c); !errors.Is(r.e, context.Canceled) || r.r != nil {
		t.Fatal(r.e)
	}
	follow369Wait(t, s, v.Volume, 32)
	patch := data[4<<20 : 4<<20+4096]
	copy(body[65536:], patch)
	if _, e = w.WriteAt(patch, 65536); e != nil {
		t.Fatal(e)
	}
	newer, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	var readers []*VolumeReader
	for _, c = range cs {
		a := follow369Get(t, c)
		if a.e != nil || a.r == nil || a.r.Root().Gen != newer.Gen || a.r.Root().commit != newer.commit {
			t.Fatal(a.e)
		}
		got := make([]byte, len(body))
		n, e := a.r.ReadAt(got, 0)
		if e != nil || n != len(got) || !bytes.Equal(got, body) {
			t.Fatal("bytes", n, e)
		}
		readers = append(readers, a.r)
	}
	follow369Wait(t, s, v.Volume, 0)
	// A no-op commit does not publish; cancel the idle follower.
	cc, stop = context.WithCancel(ctx)
	c = follow369Start(s, cc, v.Volume, newer.Gen)
	signal = follow369Wait(t, s, v.Volume, 1)
	if rr, e := w.Commit(); e != nil || rr.Gen != newer.Gen {
		t.Fatal(e)
	}
	select {
	case <-signal.ready:
		t.Fatal("no-op woke follower")
	default:
	}
	stop()
	if r := follow369Get(t, c); !errors.Is(r.e, context.Canceled) {
		t.Fatal(r.e)
	}
	follow369Wait(t, s, v.Volume, 0)
	if _, e = w.WriteAt([]byte{91}, 0); e != nil {
		t.Fatal(e)
	}
	last, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = s.VolumeDeleteGeneration(v.Volume, newer.Gen); !errors.Is(e, errVolumeBusy) {
		t.Fatal("unprotected pin", e)
	}
	for _, r := range readers {
		r.Close()
	}
	if e = s.VolumeDeleteGeneration(v.Volume, newer.Gen); e != nil {
		t.Fatal(e)
	}
	got, e := s.VolumeWaitReader(ctx, v.Volume, v.Gen)
	if e != nil || got.Root().Gen != last.Gen {
		t.Fatal("latest", e)
	}
	got.Close()
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	c = follow369Start(s, ctx, v.Volume, last.Gen)
	follow369Wait(t, s, v.Volume, 1)
	if e = s.VolumeDelete(v.Volume); e != nil {
		t.Fatal(e)
	}
	if r := follow369Get(t, c); !errors.Is(r.e, errNoSuchVolume) || r.r != nil {
		t.Fatal("delete", r.e)
	}
	follow369Wait(t, s, v.Volume, 0)
	rr, e := s.Verify(true)
	if e != nil || !rr.OK() {
		t.Fatal(e, rr.Issues)
	}
}
func TestBacklogVolumeFollow369Close(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	v, e := s.VolumeCreate(4096, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	c := follow369Start(s, ctx, v.Volume, v.Gen)
	follow369Wait(t, s, v.Volume, 1)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if r := follow369Get(t, c); !errors.Is(r.e, errStoreClosed) {
		t.Fatal("close", r.e)
	}
	if r, e := s.VolumeWaitReader(ctx, v.Volume, 0); r != nil || !errors.Is(e, errStoreClosed) {
		t.Fatal("after close", e)
	}
}

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeRootGenerationWait1706(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	closed := false
	defer func() {
		if !closed {
			s.Close()
		}
	}()
	a, e := s.VolumeCreate(8<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	b, e := s.VolumeCreate(8<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	tree, e := s.FileTreeCreate()
	ok(e)
	source, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	write := func(v *VolumeRoot, off int64, body []byte) *VolumeRoot {
		w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
		ok(e)
		n, e := w.WriteAt(body, off)
		ok(e)
		if n != len(body) {
			t.Fatal("write")
		}
		next, e := w.Commit()
		ok(e)
		ok(w.Close())
		return next
	}
	pending := func(k *rootKind, id string, n int) {
		until := time.Now().Add(3 * time.Second)
		for {
			s.vols.notices.mu.Lock()
			slot := s.vols.notices.waiting[rootGenerationKey{k, id}]
			refs := 0
			if slot != nil {
				refs = slot.refs
			}
			s.vols.notices.mu.Unlock()
			if refs == n {
				return
			}
			if time.Now().After(until) {
				t.Fatalf("waiters %d want %d", refs, n)
			}
			runtime.Gosched()
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	type answer struct {
		r *VolumeRoot
		e error
	}
	got := make(chan answer, 16)
	for range 16 {
		go func() { r, e := s.WaitVolumeGeneration(ctx, a.Volume, a.Gen+1); got <- answer{r, e} }()
	}
	pending(volumeKind, a.Volume, 16)
	// An unrelated volume's publication must not wake this typed-ID slot.
	s.vols.notices.mu.Lock()
	ch := s.vols.notices.waiting[rootGenerationKey{volumeKind, a.Volume}].changed
	s.vols.notices.mu.Unlock()
	b = write(b, 0, source[:4096])
	select {
	case <-ch:
		t.Fatal("unrelated publication signaled")
	default:
	}
	start := time.Now()
	a = write(a, 0, source[4096:8192])
	for range 16 {
		select {
		case q := <-got:
			ok(q.e)
			if q.r.Gen != a.Gen || q.r.Commitment() != a.Commitment() {
				t.Fatal("direct exact head")
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	pending(volumeKind, a.Volume, 0)
	t.Logf("wait1706 direct16 elapsed_ns=%d", time.Since(start).Nanoseconds())
	immediate, e := s.WaitVolumeGeneration(ctx, a.Volume, a.Gen)
	ok(e)
	if immediate.Commitment() != a.Commitment() {
		t.Fatal("immediate head")
	}
	// Actual multi-root transaction; root visibility wake occurs after
	// namespace changes and both typed roots have been installed.
	av := make(chan answer, 1)
	type ta struct {
		r *FileTreeRoot
		e error
	}
	tv := make(chan ta, 1)
	go func() { r, e := s.WaitVolumeGeneration(ctx, a.Volume, a.Gen+1); av <- answer{r, e} }()
	go func() { r, e := s.WaitFileTreeGeneration(ctx, tree.Tree, tree.Gen+1); tv <- ta{r, e} }()
	pending(volumeKind, a.Volume, 1)
	pending(fileTreeKind, tree.Tree, 1)
	req := TransactionRequest{Version: 2, Roots: []TransactionRoot{{Volume: a.Volume, Expect: a.Gen, Write: []TransactionWrite{{Offset: 4096, Ranges: []RootRange{{Data: source[8192:12288]}}}}}, {Tree: tree.Tree, Expect: tree.Gen, From: &TransactionFrom{ID: tree.Tree, Generation: tree.Gen}}}}
	_, e = s.Transact(ctx, req)
	ok(e)
	var ar answer
	var tr ta
	select {
	case ar = <-av:
		ok(ar.e)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case tr = <-tv:
		ok(tr.e)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if ar.r.Gen != a.Gen+1 || tr.r.Gen != tree.Gen+1 {
		t.Fatal("atomic transaction heads")
	}
	a = ar.r
	tree = tr.r
	rd, e := s.VolumeOpenReader(a.Volume, a.Gen)
	ok(e)
	out := make([]byte, 4096)
	_, e = rd.ReadAt(out, 4096)
	ok(e)
	rd.Close()
	if !bytes.Equal(out, source[8192:12288]) {
		t.Fatal("actual transaction body")
	}
	// Canceled wait has no retained slot.
	cctx, cancelOne := context.WithCancel(ctx)
	one := make(chan answer, 1)
	go func() { r, e := s.WaitVolumeGeneration(cctx, b.Volume, b.Gen+1); one <- answer{r, e} }()
	pending(volumeKind, b.Volume, 1)
	cancelOne()
	if r := <-one; !errors.Is(r.e, context.Canceled) {
		t.Fatal("cancellation", r.e)
	}
	pending(volumeKind, b.Volume, 0)
	// Native removal wakes waiting readers with the exact not-found result.
	go func() { r, e := s.WaitVolumeGeneration(ctx, b.Volume, b.Gen+1); one <- answer{r, e} }()
	pending(volumeKind, b.Volume, 1)
	ok(s.VolumeDelete(b.Volume))
	if q := <-one; !errors.Is(q.e, errNoSuchVolume) {
		t.Fatal("delete wake", q.e)
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	go func() { r, e := s.WaitVolumeGeneration(ctx, a.Volume, a.Gen+1); one <- answer{r, e} }()
	pending(volumeKind, a.Volume, 1)
	ok(s.Close())
	closed = true
	if q := <-one; !errors.Is(q.e, errStoreClosed) {
		t.Fatal("close wake", q.e)
	}
	s.vols.notices.mu.Lock()
	defer s.vols.notices.mu.Unlock()
	if len(s.vols.notices.waiting) != 0 {
		t.Fatal("retained wait slots", fmt.Sprint(s.vols.notices.waiting))
	}
}

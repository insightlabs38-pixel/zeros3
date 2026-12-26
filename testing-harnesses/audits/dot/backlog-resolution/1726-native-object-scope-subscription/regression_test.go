package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestBacklogNativeObjectScopeSubscription1726(t *testing.T) {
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
	for _, b := range []string{"fixture", "other", "empty"} {
		ok(s.CreateBucket(b))
	}
	watch := func(b, p string) *ObjectScopeSubscription {
		t.Helper()
		w, e := s.SubscribeObjectScope(b, p)
		ok(e)
		return w
	}
	put := func(b, k string) { t.Helper(); _, e := s.PutObject(b, k, []byte(k), "", nil); ok(e) }
	pending := func(w *ObjectScopeSubscription) {
		t.Helper()
		select {
		case <-w.slot.done:
			t.Fatal("unrelated signal", w.key)
		default:
		}
	}
	wait := func(w *ObjectScopeSubscription, want error) {
		t.Helper()
		ctx, c := context.WithTimeout(t.Context(), 2*time.Second)
		defer c()
		if e := w.Wait(ctx); !errors.Is(e, want) {
			t.Fatal("wait", e, want)
		}
	}
	var group []*ObjectScopeSubscription
	for range 16 {
		group = append(group, watch("fixture", "dir"))
	}
	all := watch("fixture", "")
	nested := watch("fixture", "dir/sub")
	other := watch("other", "dir")
	s.mu.Lock()
	if len(s.objectScopeNotices) != 4 || group[0].slot.refs != 16 {
		t.Fatal("shared slots")
	}
	s.mu.Unlock()
	put("fixture", "directory/file")
	for _, w := range group {
		pending(w)
	}
	pending(nested)
	pending(other)
	wait(all, nil)
	put("other", "dir/file")
	wait(other, nil)
	for _, w := range group {
		pending(w)
	}
	// Independent cancellation releases only one reference.
	ctx, c := context.WithCancel(t.Context())
	c()
	if e = group[0].Wait(ctx); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	s.mu.Lock()
	if group[1].slot.refs != 15 {
		t.Fatal("shared cancellation")
	}
	s.mu.Unlock()
	ch := make(chan error, 15)
	for _, w := range group[1:] {
		go func(w *ObjectScopeSubscription) {
			ctx, c := context.WithTimeout(t.Context(), 2*time.Second)
			defer c()
			ch <- w.Wait(ctx)
		}(w)
	}
	put("fixture", "dir/sub/a")
	for range 15 {
		ok(<-ch)
	}
	wait(nested, nil)
	// Re-register before reading baseline. One native transaction publishes
	// both object roots; re-read after the wake sees the entire object decision.
	w := watch("fixture", "dir")
	before, e := s.ListObjectsV2("fixture", "dir/", "", "", 100)
	ok(e)
	if len(before.contents) != 1 {
		t.Fatal("baseline")
	}
	tx := make(chan error, 1)
	go func() {
		_, e := s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://fixture/dir/a", Base64: []byte("first")}, {Put: "s3://fixture/dir/b", Base64: []byte("second")}}})
		tx <- e
	}()
	wait(w, nil)
	for k, want := range map[string]string{"a": "first", "b": "second"} {
		_, body, e := s.GetObject("fixture", "dir/"+k)
		ok(e)
		if string(body) != want {
			t.Fatal("torn transaction", k)
		}
	}
	ok(<-tx)
	// Ordinary deletion signals; idempotent deletion of absent key does not.
	w = watch("fixture", "dir")
	ok(s.DeleteObject("fixture", "dir/absent"))
	pending(w)
	ok(s.DeleteObject("fixture", "dir/a"))
	wait(w, nil)
	// A closed independent handle releases without touching another.
	w = watch("fixture", "dir")
	w2 := watch("fixture", "dir")
	w.Close()
	if e = w.Wait(t.Context()); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	pending(w2)
	put("fixture", "dir/b")
	wait(w2, nil)
	// Active prefix on deleted bucket returns terminal error rather than a
	// false new bucket identity; the new bucket can be subscribed separately.
	w = watch("empty", "nested")
	ok(s.DeleteBucket("empty"))
	wait(w, errNoSuchBucket)
	ok(s.CreateBucket("empty"))
	w = watch("empty", "nested")
	put("empty", "nested/f")
	wait(w, nil)
	for i := range 64 {
		w = watch("fixture", fmt.Sprintf("cancel-%d", i))
		w.Close()
	}
	s.mu.Lock()
	if len(s.objectScopeNotices) != 0 {
		t.Fatal("retained entries")
	}
	s.mu.Unlock()
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	w = watch("fixture", "dir")
	ok(s.Close())
	closed = true
	wait(w, errStoreClosed)
	if _, e = s.SubscribeObjectScope("fixture", "dir"); !errors.Is(e, errStoreClosed) {
		t.Fatal("subscribe closed", e)
	}
	t.Log("scope1726 nested directory boundary, shared16, local cancellation, atomic two-object transaction, delete/recreate and shutdown, no retained slots, deep")
}

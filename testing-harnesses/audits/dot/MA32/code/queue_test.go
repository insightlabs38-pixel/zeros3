package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func ma32Wait(t *testing.T, ch <-chan struct{}, name string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(6 * time.Second):
		t.Fatalf("test worker did not reach %s", name)
	}
}

func TestMA32QueueStopCountsPendingAndRunningSeparately(t *testing.T) {
	l := newRepLab(t, repModePrefer)
	l.s.enableRepDeferred(1, 4)
	q := l.s.rep.q.Load()
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	before := testHook
	testHook = func(p string) {
		if p == hookRepDeferredStarted {
			close(started)
			<-release
		}
	}
	defer func() { unblock(); l.s.repQueueStop(2 * time.Second); q.wg.Wait(); testHook = before }()
	raw := ma32Tar(t)
	l.put("inflight", raw)
	ma32Wait(t, started, "the active-job handoff")
	l.put("pending", repTestMerkleSnapshot(1, repTestKeys(700, 72), nil))
	info := l.s.repDeferredStats()
	if info.Running != 1 || info.Pending != 1 || info.QueuedBytes <= int64(len(raw)) {
		t.Fatalf("invalid test precondition: %+v", info)
	}
	if ended := l.s.repQueueStop(10 * time.Millisecond); ended {
		t.Fatal("blocked running job unexpectedly ended")
	}
	info = l.s.repDeferredStats()
	active := info.Running == 1 && info.Pending == 0 && info.QueuedBytes == int64(len(raw))
	unblock()
	q.wg.Wait()
	got := l.s.repDeferredStats()
	if !active || got.QueuedBytes != 0 || got.Running != 0 || got.Pending != 0 {
		t.Fatalf("shutdown did not preserve debt until completion: during=%+v after=%+v", info, got)
	}
	t.Logf("MA32QUEUE shutdown active_bytes=%d final_bytes=%d", info.QueuedBytes, got.QueuedBytes)
}

func TestMA32LateCloneIsStillScheduled(t *testing.T) {
	l := newRepLab(t, repModePrefer)
	l.s.enableRepDeferred(1, 4)
	entered, begin := make(chan struct{}), make(chan struct{})
	firstClone, resume := make(chan struct{}), make(chan struct{})
	var beginOnce, resumeOnce sync.Once
	unlockBegin := func() { beginOnce.Do(func() { close(begin) }) }
	unlockClone := func() { resumeOnce.Do(func() { close(resume) }) }
	var starts, published atomic.Int64
	before := testHook
	testHook = func(p string) {
		if p == hookRepDeferredStarted && starts.Add(1) == 1 {
			close(entered)
			<-begin
		}
		if p == hookRepRootPublished && published.Add(1) == 2 {
			close(firstClone)
			<-resume
		}
	}
	defer func() { unlockBegin(); unlockClone(); l.s.repQuiesce(); testHook = before }()
	raw := ma32Tar(t)
	l.put("primary", raw)
	ma32Wait(t, entered, "the first admitted build")
	l.put("coalesced", raw)
	unlockBegin()
	ma32Wait(t, firstClone, "the first waiter clone")
	l.put("late", raw)
	unlockClone()
	l.s.repQuiesce()
	for _, key := range []string{"primary", "coalesced", "late"} {
		e, _ := l.manifest(key)
		if !repHasRoot(l.s, e.manifestUUID) {
			t.Fatalf("optional root for acknowledged %s is missing", key)
		}
	}
	l.exact("late waiter and original representations remain exact")
	q0 := l.s.repDeferredStats()
	t.Logf("MA32QUEUE late acknowledged roots=3 built=%d cloned=%d", q0.Built, q0.Cloned)
}

func TestMA32OptionalWaiterBudget(t *testing.T) {
	l := newRepLab(t, repModePrefer)
	l.s.enableRepDeferred(1, 2)
	entered, begin := make(chan struct{}), make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(begin) }) }
	var starts atomic.Int64
	before := testHook
	testHook = func(p string) {
		if p == hookRepDeferredStarted && starts.Add(1) == 1 {
			close(entered)
			<-begin
		}
	}
	defer func() { release(); l.s.repQuiesce(); testHook = before }()
	raw := ma32Tar(t)
	l.put("primary", raw)
	ma32Wait(t, entered, "the primary worker")
	for i := range 3 {
		l.put(fmt.Sprintf("copy%d", i), raw)
	}
	pre := l.s.repDeferredStats()
	release()
	l.s.repQuiesce()
	if pre.Coalesced != 2 || pre.Dropped != 1 || pre.Running != 1 {
		t.Fatalf("unexpected optional waiter limit: %+v", pre)
	}
	for i := range 3 {
		e, _ := l.manifest(fmt.Sprintf("copy%d", i))
		if got := repHasRoot(l.s, e.manifestUUID); got != (i < 2) {
			t.Fatalf("optional result %d: %v", i, got)
		}
	}
	l.exact("every ordinary PUT remains exact even if optional work hits its limit")
	t.Logf("MA32QUEUE bounded optional accepted=%d skipped=%d", pre.Coalesced, pre.Dropped)
}

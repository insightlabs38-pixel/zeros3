package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestMA2742TimedPackRegistryLock(t *testing.T) {
	fixture := os.Getenv("MA2742_FIXTURE")
	if fixture == "" {
		t.Skip("native matrix only")
	}
	w, e := strconv.Atoi(os.Getenv("MA2742_WORKERS"))
	mustOK(t, e)
	if w != 1 && w != 4 {
		t.Fatal("wrong concurrency", w)
	}
	dir := filepath.Join(t.TempDir(), "store")
	mustOK(t, exec.Command("cp", "-a", fixture, dir).Run())
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	n := len(s.packSnap().packs)
	if n != 8192 {
		t.Fatal("starting registry changed", n)
	}
	const count = 576
	runtime.GC()
	ma2742Row.Store(0)
	ma2742NBuild.Store(0)
	ma2742MaxBuild.Store(0)
	var wg sync.WaitGroup
	active := make(chan struct{})
	for j := 0; j < w; j++ {
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			<-active
			for i := j; i < count; i += w {
				k := ma2740Publish(t, s, n+i)
				if i%12 == 0 && ma2740Publish(t, s, n+i) != k {
					t.Error("duplicated identity changed", i)
				}
			}
		}(j)
	}
	ma2742Track.Store(true)
	cpu0, start := df72CPU(), time.Now()
	close(active)
	wg.Wait()
	elapsed, cpu := time.Since(start), df72CPU()-cpu0
	ma2742Track.Store(false)
	m := ma2742Row.Load()
	if m != count+count/12 || m > int64(len(ma2742Rows)) {
		t.Fatal("lock instrumentation missed publications", m)
	}
	wait, held := make([]int64, m), make([]int64, m)
	for i, r := range ma2742Rows[:m] {
		wait[i], held[i] = r.wait, r.held
	}
	slices.Sort(wait)
	slices.Sort(held)
	q := func(v []int64, p int) int64 { return v[(len(v)-1)*p/100] }
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	if len(re.packSnap().packs) != n+count {
		t.Fatal("wrong final pack count")
	}
	h := sha256.New()
	ids := make([]string, 0, n+count)
	for _, p := range re.packSnap().packs {
		ids = append(ids, p.tier.String()+"/"+p.id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		io.WriteString(h, id)
		io.WriteString(h, "\n")
	}
	for i := 0; i < count; i++ {
		seed := n + i
		b := b4Body(seed, 128+seed%17)
		id := sha256.Sum256(b)
		got, e := re.casRead(id)
		if e != nil || !bytes.Equal(got, b) {
			t.Fatal("published payload changed", i, e)
		}
	}
	t.Logf("MA2742 workers=%d arm=%s pair=%s calls=%d elapsed_ns=%d cpu_ns=%d wait_p95_ns=%d wait_p99_ns=%d held_p95_ns=%d held_p99_ns=%d held_max_ns=%d builds=%d build_max_ns=%d sha256=%x",
		w, os.Getenv("MA2742_ARM"), os.Getenv("MA2742_PAIR"), m, elapsed.Nanoseconds(), cpu.Nanoseconds(),
		q(wait, 95), q(wait, 99), q(held, 95), q(held, 99), q(held, 100), ma2742NBuild.Load(), ma2742MaxBuild.Load(), h.Sum(nil))
}

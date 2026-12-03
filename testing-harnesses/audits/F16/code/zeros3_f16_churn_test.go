//go:build f16ot && f16cost

package main

// F16 churn and concurrency: the same synthetic small-object workload on the engine and on OT-1.
// Phases: ingest N objects with W concurrent writers; churn (overwrite every even key with new content,
// delete every key = 1 mod 4); maintenance keeping history; prune history and reclaim; verify.
// Env: F16_SYS engine|ot, F16_STORE, F16_OUT, F16_N (default 20000), F16_WRITERS (default 1),
// F16_SIZE (default 1000), F16_OT_CODEC/F16_OT_VBLOCK/F16_OT_DICT/F16_OT_KEEPLOG as for TestF16OTCost.

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

type f16Sys interface {
	put(k string, b []byte) error
	del(k string) error
	get(k string) ([]byte, error)
	maint(prune bool) error
	close() error
	fsyncs() int64
}

type f16EngineSys struct {
	t   *testing.T
	dir string
	s   *Store
}

func (e *f16EngineSys) put(k string, b []byte) error {
	_, err := e.s.PutObject("b", k, b, "application/octet-stream", nil)
	return err
}
func (e *f16EngineSys) del(k string) error { return e.s.DeleteObject("b", k) }
func (e *f16EngineSys) get(k string) ([]byte, error) {
	_, b, err := e.s.GetObject("b", k)
	return b, err
}
func (e *f16EngineSys) maint(prune bool) error {
	if err := e.s.Close(); err != nil {
		return err
	}
	if prune {
		if _, err := pruneHistoryStore(e.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true); err != nil {
			return err
		}
	}
	if _, err := gcCollect(e.dir, true); err != nil {
		return err
	}
	if _, err := repackStore(e.dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}); err != nil {
		return err
	}
	if _, err := compactStore(e.dir, authCompactOpts()); err != nil {
		return err
	}
	if _, err := gcCollect(e.dir, true); err != nil {
		return err
	}
	e.s = f16Open(e.t, e.dir, "v1", false)
	return nil
}
func (e *f16EngineSys) close() error  { return e.s.Close() }
func (e *f16EngineSys) fsyncs() int64 { return -1 }

type f16OTSys struct{ s *otStore }

func (o *f16OTSys) put(k string, b []byte) error {
	_, err := o.s.Put("b", k, b, "application/octet-stream", nil)
	return err
}
func (o *f16OTSys) del(k string) error { return o.s.Delete("b", k) }
func (o *f16OTSys) get(k string) ([]byte, error) {
	_, b, err := o.s.Get("b", k)
	return b, err
}
func (o *f16OTSys) maint(prune bool) error {
	ret := otRetention{}
	if prune {
		ret = otRetention{KeepVersions: 1, DropDeleted: true}
	}
	_, err := o.s.Compact(ret)
	return err
}
func (o *f16OTSys) close() error  { return o.s.Close() }
func (o *f16OTSys) fsyncs() int64 { return o.s.Fsyncs }

func TestF16Churn(t *testing.T) {
	dir, out, sys := os.Getenv("F16_STORE"), os.Getenv("F16_OUT"), os.Getenv("F16_SYS")
	if dir == "" || out == "" || sys == "" {
		t.Skip("set F16_STORE, F16_OUT, F16_SYS")
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	n, writers, size := otEnvInt("F16_N", 20000), otEnvInt("F16_WRITERS", 1), otEnvInt("F16_SIZE", 1000)
	os.RemoveAll(dir)
	rec := map[string]any{"sys": sys, "n": n, "writers": writers, "size": size, "go": runtime.Version()}
	var s f16Sys
	switch sys {
	case "engine":
		st := f16Open(t, dir, "v1", true)
		if err := st.CreateBucket("b"); err != nil {
			t.Fatal(err)
		}
		s = &f16EngineSys{t: t, dir: dir, s: st}
	case "ot":
		opt := otDefaults()
		switch os.Getenv("F16_OT_CODEC") {
		case "raw":
			opt.Codec = otCodecRaw
		case "lzrc":
			opt.Codec = otCodecLZRC
		}
		opt.ValueBlock = otEnvInt("F16_OT_VBLOCK", opt.ValueBlock)
		opt.Dict = os.Getenv("F16_OT_DICT") == "1"
		opt.KeepLog = os.Getenv("F16_OT_KEEPLOG") == "1" // retain body-free mutation history (as the engine journal)
		rec["ot"] = map[string]any{"codec": os.Getenv("F16_OT_CODEC"), "vblock": opt.ValueBlock, "dict": opt.Dict, "keeplog": opt.KeepLog}
		st, err := otOpen(dir, opt)
		if err != nil {
			t.Fatal(err)
		}
		st.CreateBucket("b")
		s = &f16OTSys{s: st}
	}
	v1 := f16Synth(n, size, 16)
	v2 := f16Synth(n, size, 17) // same keys, new content
	want := map[string][]byte{}
	phase := func(name string, f func() error) {
		runtime.GC()
		w0, c0, t0, s0 := f16ProcIO("write_bytes"), f16CPU(), time.Now(), s.fsyncs()
		if err := f(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		app, alloc, files := otAlloc(dir)
		rec[name] = map[string]any{"wall_s": time.Since(t0).Seconds(), "cpu_s": f16CPU() - c0,
			"write_bytes": f16ProcIO("write_bytes") - w0, "fsyncs": s.fsyncs() - s0, "apparent": app, "alloc": alloc, "files": files}
	}
	parallel := func(idx []int, op func(i int) error) error {
		var wg sync.WaitGroup
		errs := make(chan error, writers)
		for w := range writers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := w; j < len(idx); j += writers {
					if err := op(idx[j]); err != nil {
						errs <- err
						return
					}
				}
			}()
		}
		wg.Wait()
		close(errs)
		return <-errs
	}
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	phase("ingest", func() error {
		for _, p := range v1 {
			want[p.key] = p.data
		}
		return parallel(all, func(i int) error { return s.put(v1[i].key, v1[i].data) })
	})
	var over, dels []int
	for i := range n {
		switch {
		case i%2 == 0:
			over = append(over, i)
			want[v2[i].key] = v2[i].data
		case i%4 == 1:
			dels = append(dels, i)
			delete(want, v1[i].key)
		}
	}
	phase("churn", func() error {
		if err := parallel(over, func(i int) error { return s.put(v2[i].key, v2[i].data) }); err != nil {
			return err
		}
		return parallel(dels, func(i int) error { return s.del(v1[i].key) })
	})
	phase("maint_keep_history", func() error { return s.maint(false) })
	phase("maint_prune", func() error { return s.maint(true) })
	var live int64
	for _, p := range v1 {
		b, err := s.get(p.key)
		w, ok := want[p.key]
		switch {
		case !ok && err == nil:
			t.Fatalf("%s: deleted key readable", p.key)
		case ok && (err != nil || !bytes.Equal(b, w)):
			t.Fatalf("%s: wrong content after churn: %v", p.key, err)
		case !ok && !errors.Is(err, errOTNotFound) && sys == "ot":
			t.Fatalf("%s: %v", p.key, err)
		}
		live += int64(len(w))
	}
	rec["live_keys"], rec["live_logical"] = len(want), live
	if err := s.close(); err != nil {
		t.Fatal(err)
	}
	j, _ := json.Marshal(rec)
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(append(j, '\n'))
	f.Close()
	t.Logf("%s", j)
}

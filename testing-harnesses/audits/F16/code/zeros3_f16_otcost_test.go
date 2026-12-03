//go:build f16ot && f16cost

package main

// Cost run for the OT-1 prototype on the same inputs, order and read workload as TestF16Cost.
// Env: F16_CORPUS, F16_FAMILY, F16_STORE, F16_OUT as for TestF16Cost, plus
//   F16_OT_CODEC raw|flate|lzrc (default flate), F16_OT_VBLOCK value block bytes (default 65536;
//   1 = one block per object), F16_OT_INLINE inline threshold (default 65536), F16_OT_MBLOCK meta
//   block bytes (default 8192), F16_OT_VCACHE value block cache bytes (default 0),
//   F16_OT_KEEP versions kept by compaction (default 0 = all), F16_OT_LABEL free text.

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func otEnvInt(k string, d int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return d
}

func otAlloc(dir string) (apparent, alloc int64, files int) {
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		var st syscall.Stat_t
		if syscall.Stat(p, &st) == nil {
			apparent += st.Size
			alloc += st.Blocks * 512
			files++
		}
		return nil
	})
	return
}

func TestF16OTCost(t *testing.T) {
	dir, out := os.Getenv("F16_STORE"), os.Getenv("F16_OUT")
	if dir == "" || out == "" {
		t.Skip("set F16_STORE, F16_OUT")
	}
	opt := otDefaults()
	switch os.Getenv("F16_OT_CODEC") {
	case "raw":
		opt.Codec = otCodecRaw
	case "lzrc":
		opt.Codec = otCodecLZRC
	}
	opt.ValueBlock = otEnvInt("F16_OT_VBLOCK", opt.ValueBlock)
	opt.InlineMax = otEnvInt("F16_OT_INLINE", opt.InlineMax)
	opt.MetaBlock = otEnvInt("F16_OT_MBLOCK", opt.MetaBlock)
	vcache := int64(otEnvInt("F16_OT_VCACHE", 0))
	keep := otEnvInt("F16_OT_KEEP", 0)
	opt.KeepLog = os.Getenv("F16_OT_KEEPLOG") == "1"
	opt.Dict = os.Getenv("F16_OT_DICT") == "1"
	puts := f16Inputs(t)
	os.RemoveAll(dir)
	rec := map[string]any{"family": os.Getenv("F16_FAMILY"), "lane": "ot1", "label": os.Getenv("F16_OT_LABEL"),
		"codec": os.Getenv("F16_OT_CODEC"), "vblock": opt.ValueBlock, "inline": opt.InlineMax, "mblock": opt.MetaBlock,
		"vcache": vcache, "keep": keep, "keeplog": opt.KeepLog, "dict": opt.Dict, "go": runtime.Version()}

	s, err := otOpen(dir, opt)
	if err != nil {
		t.Fatal(err)
	}
	s.CreateBucket("b")
	var logical int64
	keys := map[string]bool{}
	sums := map[string][32]byte{}
	w0, c0, t0 := f16ProcIO("write_bytes"), f16CPU(), time.Now()
	var putLat []time.Duration
	for _, p := range puts {
		data := p.bytes(t)
		logical += int64(len(data))
		keys[p.key] = true
		sums[p.key] = sha256.Sum256(data)
		ts := time.Now()
		if _, err := s.Put("b", p.key, data, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		putLat = append(putLat, time.Since(ts))
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	rec["objects"], rec["keys"], rec["logical"] = len(puts), len(keys), logical
	rec["put_wall_s"], rec["put_cpu_s"], rec["put_write_bytes"] = time.Since(t0).Seconds(), f16CPU()-c0, f16ProcIO("write_bytes")-w0
	rec["put_p50_us"], rec["put_p99_us"] = f16Pct(putLat, 0.5), f16Pct(putLat, 0.99)
	rec["put_fsyncs"], rec["flushes"] = s.Fsyncs, s.Flushes
	stage := func(name string) {
		app, alloc, files := otAlloc(dir)
		rec[name] = map[string]any{"apparent": app, "alloc": alloc, "files": files, "breakdown": s.Breakdown(), "runstats": s.lastRunStats}
	}
	stage("after_put")

	w0, c0, t0 = f16ProcIO("write_bytes"), f16CPU(), time.Now()
	f0 := s.Fsyncs
	rep, err := s.Compact(otRetention{KeepVersions: keep})
	if err != nil {
		t.Fatal(err)
	}
	rec["maint_wall_s"], rec["maint_cpu_s"], rec["maint_write_bytes"] = time.Since(t0).Seconds(), f16CPU()-c0, f16ProcIO("write_bytes")-w0
	rec["maint_fsyncs"], rec["compact"] = s.Fsyncs-f0, rep
	stage("after_maint")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	ks := make([]string, 0, len(keys))
	for k := range keys {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	st := map[string]any{}
	runtime.GC()
	hb := f16Heap()
	t1 := time.Now()
	s, err = otOpen(dir, opt)
	if err != nil {
		t.Fatal(err)
	}
	s.valCache = newOTCache(vcache)
	st["open_s"] = time.Since(t1).Seconds()
	runtime.GC()
	st["open_heap_delta"] = int64(f16Heap()) - int64(hb)
	var head, get, neg []time.Duration
	r0 := f16ProcIO("rchar")
	for _, k := range ks {
		ts := time.Now()
		if _, _, err := s.Head("b", k); err != nil {
			t.Fatal(err)
		}
		head = append(head, time.Since(ts))
	}
	for i := 0; i < 2000 && i < len(ks)*4; i++ {
		k := fmt.Sprintf("%s.absent%d", ks[i%len(ks)], i)
		ts := time.Now()
		if _, _, err := s.Head("b", k); err == nil {
			t.Fatal("absent key found")
		}
		neg = append(neg, time.Since(ts))
	}
	r1 := f16ProcIO("rchar")
	var getBytes int64
	c1 := f16CPU()
	for _, k := range ks {
		ts := time.Now()
		_, data, err := s.Get("b", k)
		if err != nil {
			t.Fatal(err)
		}
		get = append(get, time.Since(ts))
		if sha256.Sum256(data) != sums[k] {
			t.Fatalf("%s: content mismatch", k)
		}
		getBytes += int64(len(data))
	}
	st["get_cpu_s"], st["get_read_bytes"] = f16CPU()-c1, f16ProcIO("rchar")-r1
	st["head_read_bytes"] = r1 - r0
	t2 := time.Now()
	listed, after := 0, ""
	for {
		pg, trunc, err := s.List("b", "", after, 1000)
		if err != nil {
			t.Fatal(err)
		}
		listed += len(pg)
		if !trunc {
			break
		}
		after = pg[len(pg)-1]
	}
	if listed != len(ks) {
		t.Fatalf("listed %d of %d", listed, len(ks))
	}
	st["list_s"], st["listed"] = time.Since(t2).Seconds(), listed
	st["head_p50_us"], st["head_p99_us"] = f16Pct(head, 0.5), f16Pct(head, 0.99)
	st["neg_p50_us"], st["neg_p99_us"] = f16Pct(neg, 0.5), f16Pct(neg, 0.99)
	st["get_p50_us"], st["get_p99_us"], st["get_bytes"] = f16Pct(get, 0.5), f16Pct(get, 0.99), getBytes
	t3 := time.Now()
	rows, objs, err := s.Verify()
	if err != nil {
		t.Fatal(err)
	}
	st["verify_s"], st["verify_rows"], st["verify_objects"] = time.Since(t3).Seconds(), rows, objs
	st["warm_heap"] = f16Heap()
	s.Close()
	rec["read_after_maint"] = st
	j, _ := json.Marshal(rec)
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(append(j, '\n'))
	f.Close()
	t.Logf("%s", j)
}

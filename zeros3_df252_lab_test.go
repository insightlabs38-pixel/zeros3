//go:build df252lab

package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df252Read reads a file of u32 n, u32 dim, rows of float32.
func df252Read(t testing.TB, path string) [][]float32 {
	b, err := os.ReadFile(path)
	mustOKTB(t, err)
	n, d := int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[4:]))
	out := make([][]float32, n)
	b = b[8:]
	for i := range out {
		v := make([]float32, d)
		for j := range v {
			v[j] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*(i*d+j):]))
		}
		out[i] = v
	}
	return out
}

func df252Metric(name string) string {
	if strings.HasPrefix(name, "glove") || strings.HasPrefix(name, "nyt") {
		return "cosine"
	}
	return "l2sq"
}

// TestDF252Dump builds the incumbent's graph in memory and writes it for code/proto: u32 n, per vertex u32 row; u32 entries..; per vertex u32 count, links.
func TestDF252Dump(t *testing.T) {
	in, set := os.Getenv("DF252_IN"), os.Getenv("DF252_SET")
	base := df252Read(t, in+"/"+set+".base")
	p := must2(VectorIndexDef{Source: newUUIDv7(), Format: "typed", Schema: strings.Repeat("0", 64), Metric: df252Metric(set), Dim: len(base[0]),
		Field: IndexField{ID: 2, Path: "v", Type: fmt.Sprintf("vector(float32,%d)", len(base[0]))}}.plan())
	g := &annGraph{p: p, private: true}
	rows := make([]annNew, len(base))
	annPar(len(base), func(i int) error {
		rows[i] = annNew{string(binary.BigEndian.AppendUint32(nil, uint32(i))), p.code(base[i])}
		return nil
	})
	t0 := time.Now()
	entries := must2(g.annPlace(rows))
	mustOK(t, g.add(rows))
	mustOK(t, g.link(entries))
	t.Logf("%s: %d rows, built in %v, bits %d", set, len(base), time.Since(t0), g.st.Bits)
	f := must2(os.Create(in + "/" + set + ".graph"))
	w := bufio.NewWriterSize(f, 1<<20)
	put := func(x uint32) { w.Write(binary.LittleEndian.AppendUint32(nil, x)) }
	put(uint32(len(rows)))
	for v := range uint32(len(rows)) {
		k, _ := g.key(v, &annIO{})
		put(binary.BigEndian.Uint32([]byte(k)))
	}
	put(uint32(len(g.entries)))
	for _, e := range g.entries {
		put(e)
	}
	for v := range uint32(len(rows)) {
		k, l, twins, _ := g.linksOf(v, &annIO{})
		if k == annTwin {
			l = nil
		}
		put(uint32(len(l) + len(twins)))
		for _, x := range l {
			put(x)
		}
		for _, x := range twins {
			put(x)
		}
	}
	mustOK(t, w.Flush())
	mustOK(t, f.Close())
}

// TestDF252Make makes a store with a corpus as vector(float32,D) and both indexes over it: DF252_DIR/SET.
func TestDF252Make(t *testing.T) {
	in, set, dir := os.Getenv("DF252_IN"), os.Getenv("DF252_SET"), os.Getenv("DF252_DIR")
	segMinSealBytes = 1
	base := df252Read(t, in+"/"+set+".base")
	s := must2(OpenStore(dir + "/" + set))
	rows := df249Model{}
	for i, v := range base {
		rows[int64(i)] = v
	}
	id := df252Source(t, s, rows, fmt.Sprintf("vector(float32,%d)", len(base[0])))
	rows, base = nil, nil
	out := map[string]string{"source": id}
	for _, layout := range strings.Split(os.Getenv("DF252_LAYOUTS"), ",") {
		layout, copies, _ := strings.Cut(layout, "/")
		def := VectorIndexDef{Source: id, Field: IndexField{Path: "v"}, Metric: df252Metric(set), Layout: strings.TrimSuffix(layout, "graph")}
		fmt.Sscan(copies, &def.Copies)
		t0 := time.Now()
		x := must2(s.AnnCreate(def, AnnRefreshOptions{}))
		took := time.Since(t0)
		r := must2(s.RecordsRootAt(x.ID, 0))
		out[layout+copies] = x.ID
		fmt.Printf("%s %s%s: built in %.1f s, %d steps, chunks %.1f MB, nodes %.1f MB, values %.1f MB, cells %d, entries %d, bits %d\n", set, layout, copies, took.Seconds(), x.Steps,
			float64(x.Bytes)/1e6, float64(x.NodeBytes)/1e6, float64(r.ValueBytes)/1e6, x.State.Cells, x.State.Entered, x.State.Bits)
	}
	src := must2(s.RecordsRootAt(id, 0))
	fmt.Printf("%s: %d rows, source values %.1f MB\n", set, src.Rows, float64(src.ValueBytes)/1e6)
	b, _ := json.Marshal(out)
	mustOK(t, os.WriteFile(dir+"/"+set+".json", b, 0o644))
	mustOK(t, s.Close())
}

// df252Truth are the ten nearest of each question by section 16zz10, kept in a file.
func df252Truth(t *testing.T, s *Store, id, file, metric string, qs [][]float32) (out [][]float64) {
	if b, err := os.ReadFile(file); err == nil && json.Unmarshal(b, &out) == nil && len(out) == len(qs) {
		return out
	}
	rd := must2(s.TypedOpen(id, 0))
	defer rd.Close()
	f, _ := rd.schema.Field("v")
	q := &VectorSearch{Field: "v", Metric: VectorMetric(metric), K: 10}
	for _, v := range qs {
		x := must2(VectorValue(f.Type, v))
		q.Queries = append(q.Queries, x.B)
	}
	l, _, err := rd.Nearest(t.Context(), q)
	mustOK(t, err)
	out = make([][]float64, len(qs))
	for i := range l {
		for _, h := range l[i] {
			out[i] = append(out[i], h.Distance)
		}
	}
	b, _ := json.Marshal(out)
	mustOK(t, os.WriteFile(file, b, 0o644))
	return out
}

// TestDF252Ask asks an index in one arm, a process each. DF252_ARM: LAYOUT WHERE EFFORT,.. [CACHE_MIB [RTT_MS]]; where is warm, cold (new store, the system's cache dropped,
// before every question), local (the store's own caches as they fill), remote, disk (remote after a restart, with the persistent cache filled by the same questions).
// plain in front of where: without what this batch plans for remote packs.
func TestDF252Ask(t *testing.T) {
	in, set, dir := os.Getenv("DF252_IN"), os.Getenv("DF252_SET"), os.Getenv("DF252_DIR")
	arm := strings.Fields(os.Getenv("DF252_ARM"))
	layout, where := arm[0], arm[1]
	from, many := 500, 200 // questions before 200 chose the layout
	fmt.Sscanf(os.Getenv("DF252_ASK"), "%d %d", &from, &many)
	qs := df252Read(t, in+"/"+set+".query")[from : from+many]
	if where, plain := strings.CutPrefix(where, "plain"); plain {
		cellRemotePlans = false
		arm[1] = where
	}
	where = arm[1]
	if len(arm) > 3 && arm[3] != "-" {
		var mib int64
		fmt.Sscan(arm[3], &mib)
		cellCacheBytes, annCacheBytes, vecCacheBytes = mib<<20, mib<<20, mib<<20
	}
	ids := map[string]string{}
	b := must2(os.ReadFile(dir + "/" + set + ".json"))
	mustOK(t, json.Unmarshal(b, &ids))
	store := dir + "/" + set
	var l *df252Link
	if where == "remote" || where == "disk" {
		store += "-far"
		l = &df252Link{h: df252Tier(t, dir+"/"+set+"-tier")}
		rtt := 20
		if len(arm) > 4 {
			fmt.Sscan(arm[4], &rtt)
		}
		l.rtt.Store(int64(time.Duration(rtt) * time.Millisecond))
		ln := must2(net.Listen("tcp", "127.0.0.1:"+os.Getenv("DF252_PORT")))
		go http.Serve(ln, l)
		if where == "remote" {
			remoteDiskCacheBytes = 0
		}
	}
	if f := os.Getenv("DF252_FANOUT"); f != "" {
		fmt.Sscan(f, &remoteFanout)
	}
	s := must2(OpenStore(store))
	truth := df252Truth(t, must2(OpenStore(dir+"/"+set)), ids["source"], dir+"/"+set+fmt.Sprintf(".truth%d-%d", from, many), df252Metric(set), qs)
	drop := func() {
		mustOK(t, s.Close())
		closeRemoteStore(store)
		if where == "cold" {
			mustOK(t, os.WriteFile("/proc/sys/vm/drop_caches", []byte("1"), 0))
		}
		s = must2(OpenStore(store))
	}
	type took struct {
		ms                  float64
		found, pages, read  int
		gets, waves, cells  int
		bytes, page, device int64
	}
	one := func(i, effort int) (x took) {
		if l != nil {
			l.take()
		}
		d0 := df252Device()
		t0 := time.Now()
		src := must2(s.RecordsOpen(ids["source"], 0))
		rd := must2(s.AnnFor(ids[layout], src.root))
		a, err := rd.Search(t.Context(), src, AnnQuery{Vector: qs[i], K: 10, Effort: effort})
		mustOK(t, err)
		x.ms = float64(time.Since(t0).Microseconds()) / 1000
		x.device = df252Device() - d0
		rd.Close()
		src.Close()
		for _, h := range a.Hits {
			x.found += b2i(h.Distance <= truth[i][9]*(1+1e-12)+1e-12)
		}
		x.pages, x.read, x.page, x.cells = a.Pages, a.Read, a.Bytes, a.Cells
		if l != nil {
			x.gets, x.waves, x.bytes = l.take()
		}
		return x
	}
	for _, e := range strings.Split(arm[2], ",") {
		effort := 0
		fmt.Sscan(e, &effort)
		drop()
		var first took
		if where != "cold" {
			first = one(0, effort)
		}
		if where == "warm" || where == "disk" {
			for i := range qs {
				one(i, effort)
			}
			if where == "disk" {
				drop()
				first = one(0, effort)
			}
		}
		var all []took
		for i := range qs {
			if where == "cold" {
				if i >= 40 {
					break
				}
				drop()
				src := must2(s.RecordsOpen(ids["source"], 0)) // what every question of an open store has: roots, definition, centres
				must2(s.AnnFor(ids[layout], src.root)).Close()
				src.Close()
			}
			all = append(all, one(i, effort))
		}
		var m took
		var ms []float64
		for _, x := range all {
			ms = append(ms, x.ms)
			m.found += x.found
			m.pages += x.pages
			m.read += x.read
			m.gets += x.gets
			m.waves += x.waves
			m.bytes += x.bytes
			m.page += x.page
			m.cells += x.cells
			m.device += x.device
		}
		slices.Sort(ms)
		n := len(all)
		var mem runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&mem)
		out := map[string]any{"set": set, "layout": layout, "where": os.Getenv("DF252_ARM"), "effort": effort, "questions": n, "recall": float64(m.found) / float64(10*n), "p50": ms[n/2], "p95": ms[n*95/100],
			"pages": m.pages / n, "page_kib": m.page / int64(n) >> 10, "rows_read": m.read / n, "cells": m.cells / n, "heap_mib": mem.HeapInuse >> 20, "first_ms": first.ms, "device_kib": m.device / int64(n) >> 10}
		if l != nil {
			out["gets"], out["waves"], out["kib"], out["first_waves"], out["first_gets"] = float64(m.gets)/float64(n), float64(m.waves)/float64(n), m.bytes/int64(n)>>10, first.waves, first.gets
		}
		b, _ := json.Marshal(out)
		fmt.Println(string(b))
	}
	mustOK(t, s.Close())
}

// df252Device is how many bytes this process had from block devices.
func df252Device() (n int64) {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		fmt.Sscanf(l, "read_bytes: %d", &n)
	}
	return n
}

// df252Tier serves the bucket of a remote tier from a store of its own.
func df252Tier(t *testing.T, dir string) http.Handler {
	store := must2(OpenStore(dir))
	store.CreateBucket("remote-packs")
	os.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "AKIADF22REMOTEACCESS1")
	os.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "DF22RemoteSecretKeyForZeroS3Tests012345")
	return NewServer(store, Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}, "us-east-1")
}

// TestDF252Offload copies a store of TestDF252Make and moves all of its packs to a remote tier.
func TestDF252Offload(t *testing.T) {
	set, dir := os.Getenv("DF252_SET"), os.Getenv("DF252_DIR")
	ln := must2(net.Listen("tcp", "127.0.0.1:"+os.Getenv("DF252_PORT")))
	go http.Serve(ln, df252Tier(t, dir+"/"+set+"-tier"))
	far := dir + "/" + set + "-far"
	mustOK(t, os.CopyFS(far, os.DirFS(dir+"/"+set)))
	must2(tierMove(far, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}))
	mustOK(t, RemoteInit(far, remoteConfig{Endpoint: "http://" + ln.Addr().String(), Bucket: "remote-packs", Prefix: "df252", Region: "us-east-1"}))
	s := must2(OpenStore(far))
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep := must2(s.remoteOffload(opt))
	fmt.Printf("%s: %d packs, %.1f MB offloaded\n", set, rep.Packs, float64(rep.PackBytes)/1e6)
	mustOK(t, s.Close())
}

// TestDF252Together has four readers ask at once: each its own questions, all the same ones, or half and half; with pages shared while they are read, or not, for
// a cache that holds them or nothing. The arms alternate, three times.
func TestDF252Together(t *testing.T) {
	in, set, dir := os.Getenv("DF252_IN"), os.Getenv("DF252_SET"), os.Getenv("DF252_DIR")
	qs := df252Read(t, in+"/"+set+".query")[500:900]
	ids := map[string]string{}
	mustOK(t, json.Unmarshal(must2(os.ReadFile(dir+"/"+set+".json")), &ids))
	s := must2(OpenStore(dir + "/" + set))
	defer s.Close()
	src := must2(s.RecordsOpen(ids["source"], 0))
	defer src.Close()
	x := must2(s.AnnFor(ids["cells"], src.root))
	defer x.Close()
	room := cellCacheBytes
	for round := range 3 {
		for _, cache := range []string{"none", "64 MiB"} {
			for _, kind := range []string{"alone", "own", "half", "same"} {
				for i := range 2 {
					cellSharing = (i+round)%2 == 0
					if cellCacheBytes = room; cache == "none" {
						cellCacheBytes = 1
					}
					s.vols.pages = cellCache{}
					var ms []float64
					var mu sync.Mutex
					var wg sync.WaitGroup
					var pages atomic.Int64
					readers := 4
					if kind == "alone" {
						readers = 1
					}
					var u0, u1 syscall.Rusage
					syscall.Getrusage(syscall.RUSAGE_SELF, &u0)
					t0 := time.Now()
					for w := range readers {
						wg.Go(func() {
							for j := range 100 {
								q := qs[w*100+j]
								if kind == "same" || kind == "half" && j%2 == 0 {
									q = qs[j]
								}
								t1 := time.Now()
								a := must2(x.Search(t.Context(), src, AnnQuery{Vector: q, K: 10, Effort: 64}))
								d := float64(time.Since(t1).Microseconds()) / 1000
								pages.Add(int64(a.Pages))
								mu.Lock()
								ms = append(ms, d)
								mu.Unlock()
							}
						})
					}
					wg.Wait()
					took := time.Since(t0).Seconds()
					syscall.Getrusage(syscall.RUSAGE_SELF, &u1)
					cpu := float64(u1.Utime.Nano()+u1.Stime.Nano()-u0.Utime.Nano()-u0.Stime.Nano()) / 1e6 / float64(len(ms))
					slices.Sort(ms)
					fmt.Printf(`{"set":%q,"cache":%q,"questions":%q,"shared":%v,"per_s":%.0f,"p50":%.2f,"p95":%.2f,"p99":%.2f,"cpu_ms":%.2f,"pages":%.1f}`+"\n", set, cache, kind, cellSharing, float64(len(ms))/took, ms[len(ms)/2], ms[len(ms)*95/100], ms[len(ms)*99/100], cpu, float64(pages.Load())/float64(len(ms)))
				}
			}
		}
	}
}

// TestDF252Refresh changes a copy of a store: 20 new rows, then 1% new and 1% gone, each followed by a refresh of both indexes; then recall at held-out questions.
func TestDF252Refresh(t *testing.T) {
	in, set, dir := os.Getenv("DF252_IN"), os.Getenv("DF252_SET"), os.Getenv("DF252_DIR")
	to := t.TempDir() + "/s"
	mustOK(t, os.CopyFS(to, os.DirFS(dir+"/"+set)))
	ids := map[string]string{}
	mustOK(t, json.Unmarshal(must2(os.ReadFile(dir+"/"+set+".json")), &ids))
	s := must2(OpenStore(to))
	defer s.Close()
	base, qs := df252Read(t, in+"/"+set+".base"), df252Read(t, in+"/"+set+".query")[500:700]
	n := len(base)
	for step, many := range []int{20, n / 100} {
		rows, del := df249Model{}, []int64(nil)
		for i := range many { // new rows are means of two old ones
			a, b := base[(i*7919+step)%n], base[(i*104729+step)%n]
			v := make([]float32, len(a))
			for j := range v {
				v[j] = (a[j] + b[j]) / 2
			}
			rows[int64(n+step*100000+i)] = v
			if step == 1 {
				del = append(del, int64(i*97))
			}
		}
		df252Put(t, s, ids["source"], rows, del)
		for _, layout := range []string{"cells", "graph"} {
			t0 := time.Now()
			x := must2(s.AnnRefresh(ids[layout], AnnRefreshOptions{}))
			fmt.Printf("%s %s: %d new, %d gone: %.0f ms, %s, %d entered, chunks %.0f KB, nodes %.0f KB\n", set, layout, x.Added, x.Gone, float64(time.Since(t0).Microseconds())/1000, x.How, x.Linked, float64(x.Bytes)/1e3, float64(x.NodeBytes)/1e3)
		}
	}
	src := must2(s.RecordsOpen(ids["source"], 0))
	defer src.Close()
	truth := df252Truth(t, s, ids["source"], t.TempDir()+"/t", df252Metric(set), qs)
	for _, layout := range []string{"cells", "graph"} {
		x := must2(s.AnnFor(ids[layout], src.root))
		found := 0
		for i, q := range qs {
			for _, h := range must2(x.Search(t.Context(), src, AnnQuery{Vector: q, K: 10})).Hits {
				found += b2i(h.Distance <= truth[i][9]*(1+1e-12)+1e-12)
			}
		}
		x.Close()
		fmt.Printf("%s %s: recall afterwards %.3f\n", set, layout, float64(found)/float64(10*len(qs)))
	}
}

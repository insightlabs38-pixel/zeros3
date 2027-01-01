//go:build df255lab

package main

// DF255 lab, in process (go test -tags df255lab -run TestDF255Lab -v): a collection of real vectors with several generations and an index of each, its
// history offloaded behind a link of DF255_RTT (ms) and DF255_MBS (MB/s a stream), asked at every route with empty caches and with warm ones.
// DF255_DATA: a prefix of files as code/conv.py writes them; DF255_DIR: where the store is made once and kept; DF255_N, DF255_GENS, DF255_ASKS, DF255_METRIC.

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

func df255Env(name string, def int) int {
	if n, err := strconv.Atoi(os.Getenv("DF255_" + name)); err == nil {
		return n
	}
	return def
}

func df255Load(t testing.TB, name string, limit int) [][]float32 {
	b, err := os.ReadFile(name)
	mustOKTB(t, err)
	n, d := int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[4:]))
	n = min(n, limit)
	out := make([][]float32, n)
	for i := range out {
		out[i] = make([]float32, d)
		for j := range d {
			out[i][j] = math.Float32frombits(binary.LittleEndian.Uint32(b[8+4*(i*d+j):]))
		}
	}
	return out
}

type df255Lab struct {
	Source, Index string            // the graph
	Kinds         map[string]string // graph, cells, quant: their indexes
	Gens          []uint64
}

func df255Disk(dir string) (n int64) {
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			n += allocatedSize(p)
		}
		return nil
	})
	return n
}

func df255Serve(t *testing.T, dir string, rtt time.Duration, bps float64) (*df255Link, func()) {
	rs, err := OpenStore(dir)
	mustOK(t, err)
	if _, err := os.Stat(filepath.Join(dir, "made")); err != nil {
		mustOK(t, rs.CreateBucket("remote-packs"))
		mustOK(t, os.WriteFile(filepath.Join(dir, "made"), nil, 0o644))
	}
	creds := Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	l := &df255Link{h: NewServer(rs, creds, "us-east-1"), bps: bps}
	l.rtt.Store(int64(rtt))
	ts := httptest.NewUnstartedServer(l)
	ts.Listener.Close()
	ts.Listener = must2(df255Listen())
	ts.Start()
	return l, func() { ts.Close(); rs.Close() }
}

func TestDF255Lab(t *testing.T) {
	dir, data := os.Getenv("DF255_DIR"), os.Getenv("DF255_DATA")
	if dir == "" || data == "" {
		t.Skip("DF255_DIR and DF255_DATA")
	}
	metric := os.Getenv("DF255_METRIC")
	if metric == "" {
		metric = "l2sq"
	}
	n, gens, asks := df255Env("N", 90000), df255Env("GENS", 4), df255Env("ASKS", 10)
	say := func(v any) { b, _ := json.Marshal(v); fmt.Println(string(b)) }
	mustOK(t, os.MkdirAll(dir, 0o755))
	link, done := df255Serve(t, dir+"/remote", 0, 0)
	defer done()
	var lab df255Lab
	if b, err := os.ReadFile(dir + "/lab.json"); err == nil {
		mustOK(t, json.Unmarshal(b, &lab))
	} else {
		V := df255Load(t, data+".base", n+gens*n/20)
		s := must2(OpenStore(dir + "/store"))
		x := df244Schema(t, fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"tag","type":"int64"},{"name":"v","type":"vector(float32,%d)","nullable":true}],"key":["id"]}`, len(V[0])))
		lab.Source = must2(s.TypedCreate(x, "")).ID
		name := func(n string) uint32 { f, _ := x.Field(n); return f.ID }
		put := func(ids []int, of func(int) []float32) {
			for l := range slices.Chunk(ids, 20000) {
				b := &TypedBatch{}
				for _, id := range l {
					v, _ := VectorValue(TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: uint32(len(V[0]))}, of(id))
					b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(int64(id))}, Set: []TypedCell{{name("tag"), TypedInt(int64(id % 1000))}, {name("v"), v}}})
				}
				_, err := s.TypedCommit(lab.Source, b)
				mustOK(t, err)
			}
		}
		all := make([]int, n)
		for i := range all {
			all[i] = i
		}
		put(all, func(i int) []float32 { return V[i] })
		lab.Kinds = map[string]string{}
		step := func(name, kind string, fn func() *VectorIndexStatus) *VectorIndexStatus {
			was, began := df255Disk(dir+"/store"), time.Now()
			r := fn()
			fmt.Printf("%-8s %-6s %6.2f s, %7d KB more on disk, %7d KB in the generation\n", name, kind, time.Since(began).Seconds(), (df255Disk(dir+"/store")-was)/1024, r.Bytes/1024)
			return r
		}
		for _, kind := range []string{"graph", "cells", "quant"} {
			r := step("build", kind, func() *VectorIndexStatus {
				return must2(s.VectorIndexCreate(context.Background(), lab.Source, &VectorIndexBuild{Field: "v", Metric: VectorMetric(metric), Kind: kind}))
			})
			for _, x := range r.Recall {
				fmt.Printf("         %-6s effort %4d recall %.4f, %6.0f compared, %6.0f us\n", kind, x.Effort, x.Recall, x.Compared, x.Micros)
			}
			lab.Kinds[kind], lab.Gens = r.ID, []uint64{r.Source}
		}
		lab.Index = lab.Kinds["graph"]
		rng := rand.New(rand.NewPCG(255, 1))
		for g := 1; g < gens; g++ { // 2% get another vector, 2% come, scattered over the keys
			ids := rng.Perm(n)[:n/50]
			slices.Sort(ids)
			put(ids, func(i int) []float32 { return V[n+(i+g*977)%(gens*n/20)] })
			fresh := make([]int, n/50)
			for i := range fresh {
				fresh[i] = n + g*n + i*7
			}
			at := 0
			put(fresh, func(int) []float32 { at++; return V[n+(at+g*n/50)%(gens*n/20)] })
			for _, kind := range []string{"graph", "cells", "quant"} {
				x := step("refresh", kind, func() *VectorIndexStatus {
					return must2(s.VectorIndexRefresh(context.Background(), lab.Kinds[kind], 0, df255Env("REBUILD", 0) > 0))
				})
				if kind == "graph" {
					lab.Gens = append(lab.Gens, x.Source)
				}
			}
		}
		mustOK(t, s.Close())
		must2(compactStore(dir+"/store", defaultCompactOptions()))
		mustOK(t, RemoteInit(dir+"/store", remoteConfig{Endpoint: df255URL, Bucket: "remote-packs", Region: "us-east-1"}))
		df38Manage(t, dir+"/store")
		rule := fmt.Sprintf(`{"format_version":1,"rules":[{"scope":"history","bucket":"%s","tier":"cold"}]}`, volTierBucket)
		mustOK(t, os.WriteFile(filepath.Join(dir, "store", tierPolicyFileName), []byte(rule), 0o644))
		res := must2(tierRebalance(dir+"/store", rebalanceOptions{Apply: true, TargetBytes: 64 << 20, Offload: true}))
		if res.OffloadError != "" {
			t.Fatal(res.OffloadError)
		}
		say(map[string]any{"step": "offload", "report": res.Offload})
		closeRemoteStore(dir + "/store")
		mustOK(t, os.WriteFile(dir+"/lab.json", must2(json.Marshal(lab)), 0o644))
	}
	link.rtt.Store(int64(time.Duration(df255Env("RTT", 30)) * time.Millisecond))
	link.bps = float64(df255Env("MBS", 60)) * 1e6
	df255Run(t, dir+"/store", data, lab, link, metric, asks, say)
}

// df255Link delays ranged reads as a link does and counts them.
type df255Link struct {
	h           http.Handler
	rtt, gets   atomicInt
	bytes, most atomicInt
	now         atomicInt
	bps         float64
}

func (l *df255Link) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.Header.Get("Range") != "" {
		l.gets.Add(1)
		if os.Getenv("DF255_TRACE") != "" {
			fmt.Println("  GET", r.URL.Path, r.Header.Get("Range"))
		}
		if n := l.now.Add(1); n > l.most.Load() {
			l.most.Store(n)
		}
		defer l.now.Add(-1)
		time.Sleep(time.Duration(l.rtt.Load()))
		w = &df255Slow{w, l}
	}
	l.h.ServeHTTP(w, r)
}

type df255Slow struct {
	http.ResponseWriter
	l *df255Link
}

func (s *df255Slow) Write(p []byte) (n int, err error) {
	for len(p) > 0 && err == nil {
		k := min(len(p), 64<<10)
		if s.l.bps > 0 {
			time.Sleep(time.Duration(float64(k) / s.l.bps * 1e9))
		}
		var m int
		m, err = s.ResponseWriter.Write(p[:k])
		s.l.bytes.Add(int64(m))
		n, p = n+m, p[k:]
	}
	return n, err
}

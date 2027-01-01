//go:build df255lab

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type atomicInt = atomic.Int64

const df255Addr, df255URL = "127.0.0.1:39255", "http://127.0.0.1:39255"

func df255Listen() (net.Listener, error) { return net.Listen("tcp", df255Addr) }

func df255Run(t *testing.T, dir, data string, lab df255Lab, link *df255Link, metric string, asks int, say func(any)) {
	remoteDiskCacheBytes = 0
	Q := df255Load(t, data+".query", 1000)
	ctx := context.Background()
	var local int64
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			local += allocatedSize(p)
		}
		return nil
	})
	say(map[string]any{"step": "store", "local_bytes": local, "gens": lab.Gens})
	ways := []string{"exact", "auto"}
	for _, kind := range []string{"graph", "cells", "quant"} {
		if lab.Kinds[kind] != "" {
			ways = append(ways, "complete "+kind, "approx "+kind)
		}
	}
	if only := os.Getenv("DF255_WAYS"); only != "" {
		ways = strings.Split(only, ",")
	}
	gens := []uint64{lab.Gens[len(lab.Gens)-1], lab.Gens[(len(lab.Gens)-1)/2]}
	if df255Env("OLD", 0) > 0 {
		gens = gens[1:]
	}
	for _, gen := range gens {
		truth := map[int][]VectorHit{}
		for _, how := range ways {
			for _, warm := range []bool{false, true} {
				var ms []float64
				var gets, bytes, most, charged, chargedKB, rounds, measured int64
				found, of := 0, 0
				way := map[string]int{}
				closeRemoteStore(dir)
				s := must2(OpenStore(dir))
				m, first := asks, 0
				if !warm {
					m = min(asks, df255Env("COLD", 3))
				}
				var price []string
				for i := range m {
					if !warm && i > 0 {
						s.Close()
						closeRemoteStore(dir)
						s = must2(OpenStore(dir))
					}
					link.gets.Store(0)
					link.bytes.Store(0)
					link.most.Store(0)
					q := &VectorQuery{Version: 1, From: RecordsAt{ID: lab.Source, Generation: gen}, Field: "v", Metric: VectorMetric(metric), K: 10, Vectors: df251Asks(Q[i]), Select: []string{"tag"}}
					mode, kind, _ := strings.Cut(how, " ")
					q.Mode, q.Index, vtOnly = mode, lab.Kinds[kind], map[string]string{"complete": "codes"}[mode]
					if i == 0 || !warm {
						q.Explain = true
						for _, w := range must2(s.VectorsQuery(ctx, q)).Stats.Ways {
							if w.Not != "" && w.Not != "another way is cheaper" {
								continue
							}
							price = append(price, fmt.Sprintf("%s %.0f ms %d/%d KB", w.Way, w.MS, w.Reads.Requests, w.Reads.Remote/1024))
						}
						q.Explain = false
					}
					began := time.Now()
					a := must2(s.VectorsQuery(ctx, q))
					d := float64(time.Since(began).Microseconds()) / 1000
					if how == "exact" {
						truth[i] = a.Hits[0]
					}
					if warm && i == 0 {
						first = int(d)
					}
					ms = append(ms, d)
					way[a.Stats.Way]++
					measured += int64(a.Stats.Measured)
					gets, bytes, most = gets+link.gets.Load(), bytes+link.bytes.Load(), max(most, link.most.Load())
					if r := a.Stats.Reads; r != nil {
						charged, chargedKB, rounds = charged+r.Requests, chargedKB+r.Remote/1024, rounds+r.Rounds
					}
					for _, h := range a.Hits[0] {
						of++
						found += b2i(h.Distance <= truth[i][len(truth[i])-1].Distance)
					}
				}
				s.Close()
				slices.Sort(ms)
				n := int64(m)
				fmt.Printf("gen %d %-14s warm %-5v p50 %7.1f max %7.1f first %5d | gets %4d kb %6d | charged %4d kb %6d rounds %d par %d | recall %.3f measured %d %v | %v\n", gen, how, warm, ms[len(ms)/2], ms[len(ms)-1], first, gets/n, bytes/n/1024, charged/n, chargedKB/n, rounds/n, most,
					float64(found)/float64(of), measured/n, way, price[:min(4, len(price))])
			}
		}
	}
}

func df255First[A, B any](a A, _ B, err error) A {
	if err != nil {
		panic(err)
	}
	return a
}

// TestDF255Session asks the cold generation DF255_ASKS questions one after the other from empty caches, by each way and by choice, with and without saying how many they are.
func TestDF255Session(t *testing.T) {
	dir, data := os.Getenv("DF255_DIR"), os.Getenv("DF255_DATA")
	if dir == "" {
		t.Skip("DF255_DIR")
	}
	var lab df255Lab
	mustOK(t, json.Unmarshal(must2(os.ReadFile(dir+"/lab.json")), &lab))
	link, done := df255Serve(t, dir+"/remote", time.Duration(df255Env("RTT", 30))*time.Millisecond, float64(df255Env("MBS", 60))*1e6)
	defer done()
	Q := df255Load(t, data+".query", 1000)
	gen := lab.Gens[(len(lab.Gens)-1)/2]
	for _, n := range []int{1, 5, 20, 100} {
		for _, how := range []string{"rows", "codes", "auto", "auto expect"} {
			for _, disk := range []int64{0} {
				remoteDiskCacheBytes = disk
				closeRemoteStore(dir + "/store")
				s := must2(OpenStore(dir + "/store"))
				link.gets.Store(0)
				link.bytes.Store(0)
				vtOnly = map[string]string{"rows": "rows", "codes": "codes"}[how]
				way := map[string]int{}
				began := time.Now()
				for i := range n {
					q := &VectorQuery{Version: 1, From: RecordsAt{ID: lab.Source, Generation: gen}, Field: "v", Metric: VectorMetric(os.Getenv("DF255_METRIC")), K: 10, Vectors: df251Asks(Q[i]), Select: []string{"tag"}}
					if how == "auto expect" {
						q.Expect = n - i
					}
					way[must2(s.VectorsQuery(t.Context(), q)).Stats.Way]++
				}
				fmt.Printf("%3d questions %-12s %7.0f ms, %4d GETs, %6d KB %v\n", n, how, float64(time.Since(began).Microseconds())/1000, link.gets.Load(), link.bytes.Load()/1024, way)
				vtOnly = ""
				s.Close()
			}
		}
	}
}

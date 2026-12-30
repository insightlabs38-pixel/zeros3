package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestBacklogNativePacedCompiled4127(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("raw"))
	must(s.CreateBucket("gzip"))
	ctx := context.Background()
	type row struct {
		man         manifestV1
		bucket, key string
		sha         [32]byte
		size        int64
		stamp       time.Time
	}
	var rows []row
	gz := func(p []byte, level int) []byte {
		var b bytes.Buffer
		w, e := gzip.NewWriterLevel(&b, level)
		must(e)
		_, e = w.Write(p)
		must(e)
		must(w.Close())
		return b.Bytes()
	}
	for _, bucket := range []string{"raw", "gzip"} {
		for i := 0; i < 3; i++ {
			p := bytes.Clone(source[117903 : 117903+(128<<10)])
			for j := i * 193; j < len(p); j += 4096 {
				p[j] ^= byte(i + 1)
			}
			if bucket == "gzip" {
				p = gz(p, []int{1, 6, 9}[i])
			}
			key := fmt.Sprintf("version-%d", i)
			en, e := s.PutObject(bucket, key, p, "application/octet-stream", nil)
			must(e)
			man, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
			must(e)
			rows = append(rows, row{man, bucket, "same-history", sha256.Sum256(p), int64(len(p)), time.Unix(int64(i+1), 0)})
		}
	}
	graph := func(budget int64, cache bool) *rgGraph {
		pol := OptimizePolicy{CompiledTransforms: true, Candidates: 2, WorkBudget: budget}
		g := &rgGraph{s: s, pol: pol, block: 4096, cid: map[[32]byte]int32{}, idx: map[[32]byte]int32{}, model: rgDefaultModel}
		if cache {
			g.pc = s.newPlanCache(pol)
			if g.pc == nil {
				t.Fatal("cache unavailable")
			}
		}
		for i, r := range rows {
			nd := &rgNode{sha: r.sha, size: r.size, live: true, sk: []uint64{1, 2}, obj: &authObj{sha: r.sha, man: r.man, bucket: r.bucket, key: r.key, t: r.stamp}}
			g.nodes = append(g.nodes, nd)
			g.idx[r.sha] = int32(i)
		}
		return g
	}
	eligible := []int32{0, 1, 2, 3, 4, 5}
	run := func(g *rgGraph) {
		m := &authMigrator{s: s, ctx: ctx, wc: newAuthWinCache(16 << 20)}
		must(g.compiledOpts(ctx, m, eligible))
	}
	// Normal unbounded incumbent graph is the exact plan-geometry oracle.
	stock := graph(0, false)
	run(stock)
	if stock.encs < 6 {
		t.Fatal("stock compiled candidates")
	}
	var warm *rgGraph
	for pass := 0; pass <= 6; pass++ {
		g := graph(1, true)
		run(g)
		t.Logf("pass=%d freshModes=%d freshGroups=%d hits=%d deferred=%d work=%d", pass, g.encs, g.pc.st.CompiledMisses, g.pc.st.CompiledHits, g.deferred, g.work)
		if pass < 6 {
			if g.pc.st.CompiledMisses != 1 || g.pc.st.CompiledHits != pass || g.work <= 0 || g.deferred != 5-pass {
				t.Fatal("bounded restart progress")
			}
		} else {
			if g.pc.st.CompiledMisses != 0 || g.pc.st.CompiledHits != 6 || g.work != 0 || g.deferred != 0 || g.encs != 0 {
				t.Fatal("complete warm pass")
			}
			warm = g
		}
		g.pc.finish(false)
		if pass < 6 {
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
		}
	}
	defer s.Close()
	if warm == nil {
		t.Fatal("no warm graph")
	}
	if !reflect.DeepEqual(stock.csha, warm.csha) || !reflect.DeepEqual(stock.cphys, warm.cphys) || !reflect.DeepEqual(stock.clen, warm.clen) || !reflect.DeepEqual(stock.cpend, warm.cpend) || !reflect.DeepEqual(stock.craw, warm.craw) {
		t.Fatal("exact complete graph accounting")
	}
	selected := 0
	for i, nd := range stock.nodes {
		got := warm.nodes[i]
		if len(nd.opts) != len(got.opts) {
			t.Fatal("option count", i, len(nd.opts), len(got.opts))
		}
		for j, o := range nd.opts {
			n := got.opts[j]
			if n.compiledReceipt == nil || n.compiled == nil || len(n.compiled.records) != 0 {
				t.Fatal("payload cached")
			}
			a, b := *o, *n
			a.compiled = nil
			b.compiled = nil
			b.compiledReceipt = nil
			ar, e := a.rep.root.marshal()
			must(e)
			br, e := b.rep.root.marshal()
			must(e)
			if !bytes.Equal(ar, br) {
				t.Fatal("root identity")
			}
			a.rep = b.rep
			if !reflect.DeepEqual(a, b) {
				t.Fatal("complete option geometry", i, j)
			}
			if selected < 3 {
				fresh, e := warm.recompileSelectedReceipt(ctx, got, n)
				must(e)
				r := *n.compiledReceipt
				r.Receipt.Records = append([]rgCompiledRecordReceipt(nil), r.Receipt.Records...)
				r.Receipt.Records[0].Price++
				bad := *n
				bad.compiledReceipt = &r
				if _, e = warm.recompileSelectedReceipt(ctx, got, &bad); e == nil {
					t.Fatal("changed receipt accepted")
				}
				must(s.stageCompiledAuthority(ctx, fresh, 0))
				native := s.newRepSource(fresh.root.Descs, nil)
				env := &repEnv{Src: native, Limits: repProdLimits}
				size, h, e := env.reconstruct(fresh.root.Rep, io.Discard)
				native.close()
				must(e)
				if size != fresh.root.ObjSize || h != fresh.root.ObjSHA {
					t.Fatal("fresh native staged proof")
				}
				selected++
			}
		}
	}
	if selected != 3 {
		t.Fatal("selected proof count")
	}
	// A cache-off bounded pass still obeys the requested work budget; it is
	// deliberately not represented as restart-progress-capable.
	cold := graph(1, false)
	run(cold)
	if cold.encs <= 0 || cold.encs > 3 || cold.deferred != 5 || cold.work <= 0 {
		t.Fatal("cache-off bounded behavior")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("complete warm candidate graph equals unbounded incumbent; three fresh selected native stage proofs, changed receipt refused, cache-off bounds preserved")
}

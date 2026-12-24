package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

// TestDF175GroupLifecycle holds DF172 to DF175 in one store: a view of a Parquet file made by the server, tables of text that
// packs code by column, archives whose recipes name their compressor, and a build cache whose outputs are all of
// these. The store is optimized, packed again and reopened; what is read, taken by another machine, exported and moved to a
// second server is exact, and stays so when the sources are gone.
func TestDF175GroupLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts codecs of packs
	l := newAuthLab(t)
	cfg := df145Serve(t, l.s)
	rel := df174Releases(t)
	for _, k := range []string{"npm/v0.tgz", "npm/v1.tgz", "npm/v2.tgz", "whl/v0.whl", "whl/v1.whl"} {
		l.put(k, rel[k])
	}
	csv, logs := df173Lines(175, "csv", 20000), df173Lines(176, "log", 12000)
	l.put("t.csv", csv)
	pq, err := os.ReadFile(df172Fixtures(t)[0])
	mustOK(t, err)
	l.put("t.parquet", pq)
	f, err := repPQOpen(bytes.NewReader(pq), int64(len(pq)), repPQLimits{})
	mustOK(t, err)
	_, err = datasetColumns(cfg, [2]string{"b", "t.parquet"}, [2]string{"b", "view.parquet"}, []string{f.Columns[0].Path[0]}, nil, nil)
	mustOK(t, err)
	_, view, err := l.s.GetObject("b", "view.parquet")
	mustOK(t, err)
	l.want["view.parquet"] = view

	// A build turns the sources into artifacts. They arrive compressed, from two machines at once.
	outs := map[string][]byte{"view": view, "table": csv, "log": logs, "bundle": rel["npm/v2.tgz"], "wheel": rel["whl/v1.whl"], "mixed": slices.Concat(csv[:300_000], view, logs[:200_000]),
		"new": df173Lines(177, "csv", 90000)}
	tree := df175Cache(t, cfg)
	var wg sync.WaitGroup
	for _, keys := range [][]string{{"view", "table", "mixed"}, {"log", "bundle", "wheel", "table", "new"}} {
		g := df175Start(t, gocacheConfig{Peer: cfg, Tree: tree, Mbit: 50, Job: "job" + keys[0]})
		wg.Go(func() {
			for _, k := range keys {
				g.put(k, outs[k])
			}
			if st := g.close(); st.Status != "committed" {
				t.Errorf("%+v", st)
			}
		})
	}
	wg.Wait()
	df175Disk(t, l.s, tree, 3, outs)
	if c := df23Codecs(l.s); c[packCodecDeflate] < 10 || c[packCodecTable] != 0 {
		t.Fatalf("codecs on arrival: %v", c)
	}

	if rep := b8Optimize(t, l, OptimizePolicy{Profile: "archive"}); rep.Failed != 0 {
		t.Fatalf("%+v", rep.Changes)
	}
	exact := 0
	for _, r := range b8Forms(t, l) {
		if r != nil && r.Form == authFormRep {
			if need, err := l.s.repRootReplay(r.Root); err == nil && need.exact {
				exact++
			}
		}
	}
	size := func() (n int64) {
		for _, p := range l.s.packSnap().packs {
			n += p.size
		}
		return n
	}
	was := size()
	l.offline(func() { b5Repack(t, l.dir, repackOptions{Recompress: true}) }) // and opened again: every feature is known
	l.reclaim()
	c, features := df23Codecs(l.s), l.s.formatSnapshot().Features
	if exact == 0 || c[packCodecTable] == 0 || !slices.Contains(features, dfxFeature) || !slices.Contains(features, packTableFeature) {
		t.Fatalf("%d exact recipes, codecs %v, features %v", exact, c, features)
	}
	t.Logf("packs %d to %d bytes, codecs %v, %d exact recipes", was, size(), c, exact)
	l.exact("packed")
	l.verifyOK("packed")

	// Another machine behind a slow link, from records of every codec; then the sources and old generations go.
	cfg = df145Serve(t, l.s)
	pin := df175Start(t, gocacheConfig{Peer: cfg, Tree: tree, Gen: 3, Mbit: 50})
	for k, b := range outs {
		pin.get(k, b)
	}
	if st := pin.close(); st.Status != "read-only" || st.FetchedWire >= st.FetchedBytes*3/4 {
		t.Fatalf("%+v", st)
	}
	for k := range l.want {
		mustOK(t, l.s.DeleteObject("b", k))
	}
	_, err = l.s.FileTreeRetain(tree, 1)
	mustOK(t, err)
	l.want = map[string][]byte{}
	l.reclaim()
	df175Disk(t, l.s, tree, 0, outs)
	l.verifyOK("sources gone")

	// As a file that needs no store, and on a second server without the first.
	rd, err := l.s.FileTreeOpenReader(tree, 0)
	mustOK(t, err)
	dir := filepath.Join(t.TempDir(), "gocache")
	_, err = rd.Export("", dir, false)
	mustOK(t, err)
	mustOK(t, rd.Close())
	for k, b := range outs {
		d, name := buildName(sha256.Sum256(b), 'd')
		if have, err := os.ReadFile(filepath.Join(dir, d, name)); err != nil || !bytes.Equal(have, b) {
			t.Fatalf("%s exported: %v", k, err)
		}
	}
	b := df163Open(t, t.TempDir())
	cb := df145Serve(t, b)
	_, err = transferRoot(rootTransferConfig{Source: df145Serve(t, l.s), Dest: cb, Kind: fileTreeKind, ID: tree, Workers: 4, WireMbit: 50})
	mustOK(t, err)
	l.close()
	df175Disk(t, b, tree, 0, outs)
	g := df175Start(t, gocacheConfig{Peer: cb, Tree: tree, Log: io.Discard, Trim: time.Hour})
	for k, b := range outs {
		g.get(k, b)
	}
	g.put("next", logs[:50_000])
	if st := g.close(); st.Status != "committed" || st.Published != 4 {
		t.Fatalf("%+v", st)
	}
	outs["next"] = logs[:50_000]
	df175Disk(t, b, tree, 4, outs)
	if res, err := b.Verify(true); err != nil || !res.OK() {
		t.Fatalf("%v %+v", err, res)
	}
}

// TestDF175TablesBesideEdits: DF173's table records made some content cheaper than DF136's edits over a declared source. The
// server then keeps it as an ordinary object, and is right: the price it saw is what the packs come to.
func TestDF175TablesBesideEdits(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the size of packs
	src := df133Producers(t)["mesh-xyz-f8"].Source
	_, _, all := df133Memory(t, new(src))
	data := df136Edits["rounded"](all, rand.New(rand.NewPCG(1, 3)))
	stored := map[bool]int64{}
	for _, tables := range []bool{false, true} {
		packTables = tables
		t.Cleanup(func() { packTables = true })
		l := newAuthLab(t)
		resp, err := df133Post(t, l, df136Request(t, "x", src, data))
		mustOK(t, err)
		if want := map[bool]string{false: "edited", true: "ordinary"}[tables]; resp.Stored != want && !(df136Retired && resp.Stored == "held") {
			t.Fatalf("tables %v: stored as %s, want %s", tables, resp.Stored, want)
		}
		l.want["x"] = data
		price := int64(0)
		for _, c := range l.man("x").Chunks {
			if resp.Stored != "ordinary" { // its chunks are not stored
				break
			}
			sum, err := decodeHexSHA256(c.SHA256)
			mustOK(t, err)
			b, err := l.s.casRead(sum)
			mustOK(t, err)
			price += packPriceLen(b) + packRecordBytes
		}
		l.reclaim()
		l.offline(func() { b5Repack(t, l.dir, repackOptions{Recompress: true}) })
		l.exact("packed")
		for _, p := range l.s.packSnap().packs {
			stored[tables] += p.size
		}
		if tables && resp.Stored == "ordinary" && (stored[true] > price+price/50 || stored[true] > stored[false]*10/9+srcMinSaving) {
			t.Fatalf("%d bytes of packs, priced %d; as edits %d", stored[true], price, stored[false])
		}
	}
}

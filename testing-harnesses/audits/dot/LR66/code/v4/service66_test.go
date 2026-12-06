package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type item66 struct {
	Name, Key, Group, SHA, EnvSHA string
	Bytes                         int
	Starts                        []int
	Charged                       int64
}

func corpus66(t *testing.T) []lr65History {
	t.Helper()
	var out []lr65History
	if os.Getenv("LR66_PREP_MANAGED") == "1" {
		for _, in := range lr65Load(t) {
			if !strings.HasSuffix(in.name, "-lr64") {
				out = append(out, in)
			}
		}
	}
	d := os.Getenv("LR66_PREP_GO")
	if d != "" {
		names, e := filepath.Glob(filepath.Join(d, "*.new"))
		if e != nil || len(names) == 0 {
			t.Fatal(d, e)
		}
		for _, name := range names {
			p := strings.TrimSuffix(name, ".new")
			b, e := os.ReadFile(p + ".old")
			if e != nil {
				t.Fatal(e)
			}
			x, e := os.ReadFile(name)
			if e != nil {
				t.Fatal(e)
			}
			if bytes.Equal(b, x) {
				t.Log("skip identical release section", filepath.Base(p))
				continue
			}
			out = append(out, lr65History{name: filepath.Base(p), b: b, x: x})
		}
	}
	if len(out) == 0 {
		t.Skip("select managed or Go fixtures")
	}
	return out
}

func TestLR66Prepare(t *testing.T) {
	root := os.Getenv("LR66_STORE")
	if root == "" {
		t.Skip("set LR66_STORE")
	}
	items := corpus66(t)
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal("prepare requires a fresh dedicated directory", e)
	}
	if e := os.Mkdir(filepath.Join(root, "expected"), 0700); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(filepath.Join(root, "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("lr66"); e != nil {
		t.Fatal(e)
	}
	var out []item66
	seenTarget := map[[32]byte]bool{}
	for i, in := range items {
		target := sha256.Sum256(in.x)
		if seenTarget[target] {
			t.Log("same authenticated target, using its first envelope:", in.name)
			continue
		}
		seenTarget[target] = true
		key := fmt.Sprintf("v%03d", i)
		z := in.z
		if len(z) == 0 {
			z = lr65MakeNative(t, in.b, in.x)
		}
		h, need, e := xdParseHeader(z)
		if e != nil || need || h.total != int64(len(z)) {
			t.Fatal(in.name, e, need)
		}
		if h.sha != sha256.Sum256(in.x) || len(h.bases) != 1 || h.bases[0].SHA != sha256.Sum256(in.b) {
			t.Fatal(in.name, "unexpected base or target", len(h.bases))
		}
		var n int64
		starts := make([]int, 0, len(h.frames))
		for j, f := range h.frames {
			ops, e := xdDecodeFrame(&h, j, z[f.poff:f.poff+f.plen])
			if e != nil {
				t.Fatal(e)
			}
			pr := xdCompile(f, ops)
			if pr == nil {
				t.Fatal(in.name, "compile", j)
			}
			n += pr.size()
			starts = append(starts, int(f.tpos))
		}
		if _, e = s.PutObject("lr66", key, in.x, "application/octet-stream", nil); e != nil {
			t.Fatal(in.name, e)
		}
		b, e := g1Pin(s, in.b)
		if e != nil || b != h.bases[0].SHA {
			t.Fatal(in.name, "pin", e)
		}
		ps, e := s.authWritePieces(context.Background(), z)
		if e != nil {
			t.Fatal(in.name, "pieces", e)
		}
		rec := &authRecord{SHA: h.sha, Size: int64(len(in.x)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: h.bases, Pieces: ps}
		if _, _, e = s.authProve(rec, 3); e != nil {
			t.Fatal(in.name, "prove", e)
		}
		if e = s.authPublish(rec); e != nil {
			t.Fatal(in.name, "publish", e)
		}
		if e = os.WriteFile(filepath.Join(root, "expected", key), in.x, 0600); e != nil {
			t.Fatal(e)
		}
		group := "stock"
		if strings.HasPrefix(in.name, "go-amd64-") {
			group = "go-amd64"
		}
		if strings.HasPrefix(in.name, "go-arm64-") {
			group = "go-arm64"
		}
		line := item66{in.name, key, group, fmt.Sprintf("%x", h.sha), fmt.Sprintf("%x", sha256.Sum256(z)), len(in.x), starts, n}
		out = append(out, line)
		t.Logf("input66\t%s\t%s\t%d\t%d\t%d\t%d\t%s\t%s", line.Name, line.Group, line.Bytes, len(z), len(line.Starts), line.Charged, line.SHA, line.EnvSHA)
	}
	v, e := json.MarshalIndent(out, "", " ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, "index.json"), v, 0600); e != nil {
		t.Fatal(e)
	}
}

type req66 struct{ ix, from, n int }

func requests66(items []item66, phase string, count int, seed int64) []req66 {
	r := rand.New(rand.NewSource(seed))
	var slots []req66
	for i, x := range items {
		for j, lo := range x.Starts {
			hi := x.Bytes
			if j+1 < len(x.Starts) {
				hi = x.Starts[j+1]
			}
			if lo < hi {
				slots = append(slots, req66{i, lo, hi - lo})
			}
		}
	}
	r.Shuffle(len(slots), func(i, j int) { slots[i], slots[j] = slots[j], slots[i] })
	z := rand.NewZipf(r, 1.13, 2, uint64(len(slots)-1))
	out := make([]req66, 0, count)
	for i := 0; i < count; i++ {
		j := i % len(slots)
		switch phase {
		case "pressure":
			j = (i / 2) % len(slots)
		case "steady":
			if i%4 != 0 {
				j = int(z.Uint64())
			} else {
				j = r.Intn(len(slots))
			}
		case "churn":
			if (i/301)%2 == 1 && i%3 != 0 {
				j = int(z.Uint64()/2+uint64(len(slots)/2)) % len(slots)
			}
		}
		p := slots[j]
		n := []int{512, 4096, 4096, 16384, 65536}[i%5]
		if i%7 == 0 {
			p.from += max(0, p.n-511)
		} else if p.n > n {
			p.from += r.Intn(p.n - n + 1)
		}
		p.n = min(n, items[p.ix].Bytes-p.from)
		out = append(out, p)
	}
	return out
}
func TestLR66Serve(t *testing.T) {
	root := os.Getenv("LR66_STORE")
	if root == "" {
		t.Skip("set LR66_STORE")
	}
	raw, e := os.ReadFile(filepath.Join(root, "index.json"))
	if e != nil {
		t.Fatal(e)
	}
	var all []item66
	if e = json.Unmarshal(raw, &all); e != nil {
		t.Fatal(e)
	}
	var items []item66
	want := [][]byte{}
	var full int64
	g := os.Getenv("LR66_GROUP")
	for _, in := range all {
		if g != "" && g != "all" && in.Group != g {
			continue
		}
		d, e := os.ReadFile(filepath.Join(root, "expected", in.Key))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(d)) != in.SHA {
			t.Fatal(in.Name, e)
		}
		items = append(items, in)
		want = append(want, d)
		full += in.Charged
	}
	if len(items) == 0 {
		t.Fatal("no selected fixtures", g)
	}
	s, e := OpenStore(filepath.Join(root, "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	c := s.xdprogs
	cred := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	srv := httptest.NewServer(NewServer(s, cred, defaultRegion))
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 15 * time.Second
	qn := 1800
	if n, _ := strconv.Atoi(os.Getenv("LR66_REQUESTS")); n > 0 {
		qn = n
	}
	phase := os.Getenv("LR66_PHASE")
	if phase == "" {
		phase = "steady"
	}
	if lr66BasisOn {
		n := 256
		if v, e := strconv.Atoi(os.Getenv("LR66_PROOF_LIMIT")); e == nil && v >= 1 && v <= 3000 {
			n = v
		}
		qn = min(qn, n)
	}
	if phase == "cold" {
		nframes := 0
		for _, item := range items {
			nframes += len(item.Starts)
		}
		qn = min(qn, nframes)
	}
	digest0 := sha256.Sum256(nil)
	hexEmpty := hex.EncodeToString(digest0[:])
	seed := int64(660042)
	if v, e := strconv.ParseInt(os.Getenv("LR66_SEED"), 10, 64); e == nil {
		seed = v
	}
	reqs := requests66(items, phase, qn, seed)
	clock := make([]int64, 0, len(reqs))
	h := sha256.New()
	var chargedPeak int64
	lr66CompileN.Store(0)
	lr66CompileNS.Store(0)
	lr66AltN.Store(0)
	lr66DecodeN.Store(0)
	lr66DecodeNS.Store(0)
	for i := range lr66Extra {
		lr66Extra[i].n.Store(0)
		lr66Extra[i].ns.Store(0)
	}
	var cpuBegin syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &cpuBegin)
	for j, p := range reqs {
		lo, hi := p.from, p.from+p.n-1
		key := items[p.ix].Key
		ctr := fmt.Sprintf("bytes %d-%d/%d", lo, hi, len(want[p.ix]))
		br := fmt.Sprintf("bytes=%d-%d", lo, hi)
		now := time.Now()
		req, e := http.NewRequest(http.MethodGet, srv.URL+"/lr66/"+key, nil)
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Range", br)
		if e = signSigV4Request(req, cred, defaultRegion, hexEmpty, time.Now()); e != nil {
			t.Fatal(e)
		}
		res, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(res.Body)
		res.Body.Close()
		clock = append(clock, time.Since(now).Nanoseconds())
		if e != nil || res.StatusCode != http.StatusPartialContent || res.Header.Get("Content-Range") != ctr || !bytes.Equal(b, want[p.ix][lo:hi+1]) {
			t.Fatalf("signed range %s %s status=%d header=%q got=%d expected=%d err=%v", key, br, res.StatusCode, res.Header.Get("Content-Range"), len(b), p.n, e)
		}
		if lr66BasisOn {
			n, total, hash := lr66TakeBasis()
			ca, cp, route := lr66TakeRoute()
			t.Logf("basis66\t%d\t%s\t%d\t%d\t%d\t%d\t%016x", j, items[p.ix].Name, lo, hi, n, total, hash)
			t.Logf("route66\t%d\t%d\t%d\t%016x", j, ca, cp, route)
			fmt.Fprintf(h, "%d\t%d\t%016x\n", n, total, hash)
		}
		if j%32 == 0 {
			chargedPeak = max(chargedPeak, c.stats().Bytes)
		}
	}
	late := append([]int64(nil), clock[len(clock)/2:]...)
	slices.Sort(late)
	slices.Sort(clock)
	pct := func(p int) int64 { return clock[(len(clock)-1)*p/100] }
	st := c.stats()
	if st.Budget > 0 && st.Hits+st.First+st.Misses == 0 {
		t.Fatal("signed requests did not use the XD serving cache")
	}
	mode := lr66Policy
	if lr66ModeTag != "" {
		mode = lr66ModeTag
	}
	key := []string{mode, g, phase}
	for _, v := range []int64{st.Budget, int64(len(reqs)), full, max(chargedPeak, st.Bytes), st.Bytes, int64(st.Entries), st.Hits, st.First, st.Misses, st.Admits, st.Evictions, lr66CompileN.Load(), lr66CompileNS.Load(), lr66DecodeN.Load(), lr66DecodeNS.Load(), lr66AltN.Load(), pct(50), pct(95), pct(99), late[(len(late)-1)*95/100]} {
		key = append(key, strconv.FormatInt(v, 10))
	}
	var usage syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &usage)
	use := func(x syscall.Rusage) int64 {
		return int64(x.Utime.Sec+x.Stime.Sec)*1000000 + int64(x.Utime.Usec+x.Stime.Usec)
	}
	for _, v := range []int64{lr66Extra[0].n.Load(), lr66Extra[0].ns.Load(), lr66Extra[1].n.Load(), lr66Extra[1].ns.Load(), st.Waits, usage.Maxrss, use(usage) - use(cpuBegin)} {
		key = append(key, strconv.FormatInt(v, 10))
	}
	key = append(key, hex.EncodeToString(h.Sum(nil)))
	t.Logf("served66\t%s", strings.Join(key, "\t"))
}

var lr66ModeTag string

func TestLR66Paired(t *testing.T) {
	plan := os.Getenv("LR66_PAIRED")
	if plan == "" {
		t.Skip("set LR66_PAIRED")
	}
	previous := lr66Policy
	defer func() { lr66Policy, lr66ModeTag = previous, "" }()
	for _, mode := range strings.Split(plan, ",") {
		switch mode {
		case "stock", "aa", "packed", "flat", "pressure", "direct", "direct-lite", "guard-direct":
		default:
			t.Fatal("unrecognized paired program policy", mode)
		}
		lr66Policy, lr66ModeTag = mode, mode
		if mode == "aa" {
			lr66Policy = "stock"
		}
		runtime.GC()
		if !t.Run(mode, TestLR66Serve) {
			t.FailNow()
		}
	}
}

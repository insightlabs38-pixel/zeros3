package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func TestLR66Interleaved(t *testing.T) {
	root, mode := os.Getenv("LR66_STORE"), os.Getenv("LR66_DUAL")
	if root == "" || mode == "" {
		t.Skip("set store and comparison mode")
	}
	switch mode {
	case "stock", "packed", "direct-lite":
	default:
		t.Fatal(mode)
	}
	d, e := os.ReadFile(filepath.Join(root, "index.json"))
	if e != nil {
		t.Fatal(e)
	}
	var all []item66
	if e = json.Unmarshal(d, &all); e != nil {
		t.Fatal(e)
	}
	g := os.Getenv("LR66_GROUP")
	var items []item66
	var want [][]byte
	for _, in := range all {
		if g != "" && g != "all" && g != in.Group {
			continue
		}
		b, e := os.ReadFile(filepath.Join(root, "expected", in.Key))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != in.SHA {
			t.Fatal(in.Name, e)
		}
		items = append(items, in)
		want = append(want, b)
	}
	if len(items) == 0 {
		t.Fatal("no corpus", g)
	}
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	types := []string{"stock", mode}
	var ss [2]*Store
	var ts [2]*httptest.Server
	var clients [2]*http.Client
	for i := range ss {
		s, e := OpenStoreShared(filepath.Join(root, "db"))
		if e != nil {
			t.Fatal(e)
		}
		ss[i] = s
		defer s.Close()
		lr66DualPolicies.Store(s.xdprogs, types[i])
		defer lr66DualPolicies.Delete(s.xdprogs)
		ts[i] = httptest.NewServer(NewServer(s, creds, defaultRegion))
		defer ts[i].Close()
		clients[i] = ts[i].Client()
		clients[i].Timeout = 20 * time.Second
	}
	if ss[0].xdprogs == nil || ss[0].xdprogs == ss[1].xdprogs {
		t.Fatal("expected two independent live caches")
	}
	seed := int64(660042)
	if v, e := strconv.ParseInt(os.Getenv("LR66_SEED"), 10, 64); e == nil {
		seed = v
	}
	trace := requests66(items, "pressure", 2300, seed)
	empty := sha256.Sum256(nil)
	psha := hex.EncodeToString(empty[:])
	usage := func() int64 {
		var x syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &x)
		return int64(x.Utime.Sec+x.Stime.Sec)*1e6 + int64(x.Utime.Usec+x.Stime.Usec)
	}
	clock := [2][]int64{make([]int64, 0, len(trace)), make([]int64, 0, len(trace))}
	var cpu [2]int64
	for j, q := range trace {
		last := q.from + q.n - 1
		rng := fmt.Sprintf("bytes=%d-%d", q.from, last)
		geometry := fmt.Sprintf("bytes %d-%d/%d", q.from, last, len(want[q.ix]))
		for k := range 2 {
			side := (j + k) % 2
			cc := usage()
			start := time.Now()
			req, e := http.NewRequest(http.MethodGet, ts[side].URL+"/lr66/"+items[q.ix].Key, nil)
			if e != nil {
				t.Fatal(e)
			}
			req.Header.Set("Range", rng)
			if e = signSigV4Request(req, creds, defaultRegion, psha, time.Now()); e != nil {
				t.Fatal(e)
			}
			resp, e := clients[side].Do(req)
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(resp.Body)
			resp.Body.Close()
			clock[side] = append(clock[side], time.Since(start).Nanoseconds())
			cpu[side] += usage() - cc
			if e != nil || resp.StatusCode != http.StatusPartialContent || resp.Header.Get("Content-Range") != geometry || !bytes.Equal(b, want[q.ix][q.from:last+1]) {
				t.Fatal(side, j, resp.StatusCode, resp.Header.Get("Content-Range"), e)
			}
		}
	}
	for i, c := range clock {
		slices.Sort(c)
		st := ss[i].xdprogs.stats()
		if st.Hits == 0 || st.Evictions == 0 || st.Bytes > st.Budget {
			t.Fatal("pressure was not exercised", st)
		}
		t.Logf("dual66\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", g, types[i], i, st.Budget, len(trace), st.Hits, st.Evictions, cpu[i], c[(len(c)-1)*50/100], c[(len(c)-1)*95/100])
	}
}

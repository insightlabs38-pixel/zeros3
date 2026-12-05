package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"time"
)

var ma59WindowTrim string
var ma59WindowSamples []string

func ma59WindowRSS() uint64 {
	raw, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(raw))
	if len(f) < 2 {
		return 0
	}
	n, _ := strconv.ParseUint(f[1], 10, 64)
	return n * uint64(os.Getpagesize())
}
func ma59WindowSample() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	ma59WindowSamples = append(ma59WindowSamples, fmt.Sprintf("%d/%d", m.HeapAlloc, ma59WindowRSS()))
}
func ma59WindowBytes(mib int, i int) []byte {
	v := make([]byte, mib<<20)
	for at := 0; at < len(v); at += 128 << 10 {
		// Independent changed bands and repeated unchanged bands make stable, real CAS content.
		data := genRandomBytes(int64(590300+at), 32<<10)
		copy(v[at:], data)
		j := at + (i*12493+1003)%(32<<10)
		v[j] ^= byte(i + 1)
	}
	return v
}
func TestMA59WindowPrepare(t *testing.T) {
	dir := os.Getenv("MA59_WINDOW_WRITE")
	if dir == "" {
		t.Skip("use a new scratch fixture directory")
	}
	for _, sz := range []int{6, 34} {
		t.Run(fmt.Sprint(sz), func(t *testing.T) {
			l := newAuthLab(t)
			for i := 0; i < 4; i++ {
				l.put(fmt.Sprint(i), ma59WindowBytes(sz, i))
			}
			l.reclaim()
			l.close()
			dst := filepath.Join(dir, fmt.Sprint(sz))
			mustOK(t, os.MkdirAll(dst, 0700))
			mustOK(t, os.CopyFS(dst, os.DirFS(l.dir)))
		})
	}
}
func TestMA59Window(t *testing.T) {
	root := os.Getenv("MA59_WINDOW_READ")
	if root == "" {
		t.Skip("prepare fixtures first")
	}
	trim := os.Getenv("MA59_WINDOW_TRIM")
	if trim != "stock" && trim != "target" && trim != "none" {
		t.Fatal("invalid trim mode")
	}
	sz, e := strconv.Atoi(os.Getenv("MA59_WINDOW_MIB"))
	mustOK(t, e)
	n, e := strconv.Atoi(os.Getenv("MA59_WINDOW_BASES"))
	mustOK(t, e)
	if n != 1 && n != 2 {
		t.Fatal("expect one or two bases")
	}
	ma59WindowTrim = trim
	ma59WindowSamples = nil
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fmt.Sprint(sz)))))
	l.open()
	defer l.close()
	p := df24NoCache(df24Policy(OptimizePolicy{Profile: "mixed", Discovery: "region"})).norm()
	p.Locality = []int{0}
	p.Workers = 2
	g, err := l.s.rgBuild(t.Context(), p)
	mustOK(t, err)
	defer g.close()
	var ids [4]int32
	for i := range ids {
		sum, er := decodeHexSHA256(l.man(fmt.Sprint(i)).ObjectSHA256)
		mustOK(t, er)
		x, ok := g.idx[sum]
		if !ok {
			t.Fatal("native input absent")
		}
		ids[i] = x
	}
	m := &authMigrator{ctx: t.Context(), s: l.s, pol: p.AuthPolicy, wc: newAuthWinCache(authPlanWinCacheMax)}
	comp := newCompressor(!p.PriceCurrentStorage)
	debug.FreeOSMemory()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	rss := ma59WindowRSS()
	now := time.Now()
	for _, v := range ids[:2] {
		mustOK(t, g.windowedOpts(t.Context(), m, v, ids[2:2+n], comp))
	}
	ns := time.Since(now).Nanoseconds()
	runtime.ReadMemStats(&after)
	if m.gaps != 0 || g.encs != 2*n {
		t.Fatalf("windowed control miscount: gaps=%d encodes=%d", m.gaps, g.encs)
	}
	var opts [][32]byte
	for _, v := range ids[:2] {
		for _, o := range g.nodes[v].opts {
			if o.win {
				opts = append(opts, o.sum)
			}
		}
	}
	if len(opts) != 2*n {
		t.Fatalf("window options: got %d want %d", len(opts), 2*n)
	}
	gc := after.NumGC - before.NumGC
	forced := after.NumForcedGC - before.NumForcedGC
	if trim == "stock" && forced != uint32(2*n) || trim == "target" && forced != 2 || trim == "none" && forced != 0 {
		t.Fatalf("unexpected forced GC: %d", forced)
	}
	sig := sha256.Sum256([]byte(fmt.Sprint(opts)))
	t.Logf("MA59WINDOW mode=%s mib=%d bases=%d encodes=%d ns=%d alloc=%d forced=%d gc=%d end_heap=%d start_rss=%d end_rss=%d samples=%s options=%x", trim, sz, n, g.encs, ns, after.TotalAlloc-before.TotalAlloc, forced, gc, after.HeapAlloc, rss, ma59WindowRSS(), strings.Join(ma59WindowSamples, ","), sig)
}

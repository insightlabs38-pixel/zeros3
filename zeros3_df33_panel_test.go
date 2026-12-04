//go:build df33bench

package main

// DF33 panel (not a regression test): the production cold path (tier policy cold for current and history, then
// `tier rebalance -apply`, as DF23/F15 measure it) on a pinned corpus, per family. DF33_CORPUS = directory with
// manifest.tsv (family, split, kind, name, size, sha256; kind V = versions of one key oldest first, C = one key per
// file); DF33_FX = cached CDC stores; DF33_OUT = jsonl receipts; DF33_VARIANT = label (and dictionary policy
// through df33SetVariant); DF33_FAMILIES = comma list (default: all). Every current and retained version is read
// back and compared with its SHA-256; verify -deep must be clean.
// go test -tags df33bench -run '^TestDF33Panel$' -timeout 0 .

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type df33Obj struct{ key, file, sha string }

type df33Fam struct {
	name, split string
	objs        []df33Obj
}

func df33Families(corpus string) ([]df33Fam, error) {
	f, err := os.Open(filepath.Join(corpus, "manifest.tsv"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var fams []df33Fam
	idx := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Scan()
	for sc.Scan() {
		r := strings.Split(sc.Text(), "\t")
		fam, split, kind, name, sum := r[0], r[1], r[2], r[3], r[5]
		i, ok := idx[fam]
		if !ok {
			i = len(fams)
			idx[fam] = i
			fams = append(fams, df33Fam{name: fam, split: split})
		}
		key := name
		if kind == "V" {
			key, _, _ = strings.Cut(name, "@")
		}
		fams[i].objs = append(fams[i].objs, df33Obj{key, filepath.Join(corpus, fam, name), sum})
	}
	return fams, sc.Err()
}

func df33CPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Nano()+ru.Stime.Nano()) / 1e9
}

// df33Build writes the family's CDC store once (hot tier, the engine's own write path, then the econ reclaim).
func df33Build(t *testing.T, fx string, f df33Fam) string {
	dir := filepath.Join(fx, f.name)
	if _, err := os.Stat(filepath.Join(dir, ".df33-ready")); err == nil {
		return dir
	}
	os.RemoveAll(dir)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	for _, o := range f.objs {
		data, err := os.ReadFile(o.file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.PutObject("b", o.key, data, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
	}
	s.Close()
	econReclaim(t, dir)
	os.WriteFile(filepath.Join(dir, ".df33-ready"), nil, 0o644)
	return dir
}

type df33Pack struct {
	Bytes   int64   `json:"bytes"`
	Records int     `json:"records"`
	Dicts   []int   `json:"dicts"`    // logical sizes of codec-7 records (copies included)
	DictStr int64   `json:"dict_str"` // stored bytes of codec-7 records
	Native  int64   `json:"native"`   // stored bytes of codec-6 records
	Other   int64   `json:"other"`
	Codecs  [8]int  `json:"codecs"`
	Logical int64   `json:"logical"`
	_       float64 // keep alignment explicit
}

func df33ColdPacks(t *testing.T, dir string) (tot df33Pack, packs int) {
	ps, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tierCold), "*.pack"))
	for _, p := range ps {
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		_, entries, err := loadPackFile(p)
		if err != nil {
			t.Fatal(err)
		}
		packs++
		tot.Bytes += st.Size()
		for _, e := range entries {
			tot.Records++
			if int(e.codec) < len(tot.Codecs) {
				tot.Codecs[e.codec]++
			}
			tot.Logical += int64(e.logical)
			switch e.codec {
			case packCodecNativeDict:
				tot.Dicts = append(tot.Dicts, int(e.logical))
				tot.DictStr += int64(e.stored)
			case packCodecNative:
				tot.Native += int64(e.stored)
			default:
				tot.Other += int64(e.stored)
			}
		}
	}
	return tot, packs
}

func df33CopyTree(t *testing.T, src, dst string) {
	os.RemoveAll(dst)
	if out, err := exec.Command("cp", "-a", src, dst).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	os.RemoveAll(filepath.Join(dst, "plan-cache"))
	os.Remove(filepath.Join(dst, "LOCK"))
}

// df33ResetDictCache empties the process-wide dictionary cache (cold-cache reads).
func df33ResetDictCache() {
	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
}

func TestDF33Panel(t *testing.T) {
	corpus, fx, out := os.Getenv("DF33_CORPUS"), os.Getenv("DF33_FX"), os.Getenv("DF33_OUT")
	if corpus == "" || fx == "" {
		t.Skip("DF33_CORPUS and DF33_FX unset")
	}
	variant := os.Getenv("DF33_VARIANT") // a label: the engine under test decides
	fams, err := df33Families(corpus)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, f := range strings.Split(os.Getenv("DF33_FAMILIES"), ",") {
		if f != "" {
			want[f] = true
		}
	}
	scratch := os.Getenv("DF33_SCRATCH")
	if scratch == "" {
		scratch = t.TempDir()
	}
	var w *os.File
	if out != "" {
		w, err = os.OpenFile(out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer w.Close()
	}
	for _, f := range fams {
		if len(want) > 0 && !want[f.name] {
			continue
		}
		base := df33Build(t, fx, f)
		dir := filepath.Join(scratch, "lane-"+f.name)
		df33CopyTree(t, base, dir)
		if _, err := tierInit(dir, tierCold); err != nil {
			t.Fatal(err)
		}
		for _, sc := range []string{"current", "history"} {
			if _, err := tierPolicySet(dir, tierPolicyRule{Scope: sc, Tier: "cold"}); err != nil {
				t.Fatal(err)
			}
		}
		resetRSSPeak()
		c0, t0 := df33CPU(), time.Now()
		if _, err := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true}); err != nil {
			t.Fatal(err)
		}
		rebWall, rebCPU := time.Since(t0).Seconds(), df33CPU()-c0
		rss := rssPeakMiB()
		cold, packs := df33ColdPacks(t, dir)
		alloc := df33Alloc(dir)
		// cold-cache whole reads of every current and retained version, then 4 KiB random ranges
		df33ResetDictCache()
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		c0, t0 = df33CPU(), time.Now()
		keys := map[string]bool{}
		var shas []string
		for _, o := range f.objs {
			shas = append(shas, o.sha)
			keys[o.key] = true
		}
		got := map[string]int{}
		var lens []int64
		var mans []manifestV1
		for _, k := range slices.Sorted(func(y func(string) bool) {
			for k := range keys {
				if !y(k) {
					return
				}
			}
		}) {
			vs, err := df20Versions(s, k)
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range vs {
				man, err := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
				if err != nil {
					t.Fatal(err)
				}
				data, err := s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
				if err != nil {
					t.Fatalf("%s/%s: %v", f.name, k, err)
				}
				h := sha256.Sum256(data)
				got[hex.EncodeToString(h[:])]++
				lens = append(lens, man.TotalLength)
				mans = append(mans, man)
			}
		}
		readWall, readCPU := time.Since(t0).Seconds(), df33CPU()-c0
		for _, h := range shas {
			if got[h] == 0 {
				t.Fatalf("%s: version %s not read back", f.name, h[:12])
			}
			got[h]--
		}
		df33ResetDictCache()
		r := rand.New(rand.NewPCG(33, 33))
		t0 = time.Now()
		n := 0
		for range 400 {
			i := r.IntN(len(mans))
			if lens[i] == 0 {
				continue
			}
			off := r.Int64N(max(1, lens[i]-4096))
			if _, err := s.readManifestRange(mans[i], byteRange{off, min(lens[i], off+4096) - 1}); err != nil {
				t.Fatal(err)
			}
			n++
		}
		rangeUS := time.Since(t0).Seconds() * 1e6 / float64(max(1, n))
		vr, err := s.Verify(true)
		s.Close()
		if err != nil || len(vr.Issues) != 0 {
			t.Fatalf("%s verify -deep: %v %v", f.name, err, vr.Issues)
		}
		remote := map[string]any{}
		if os.Getenv("DF33_REMOTE") != "" {
			remote = df33RemoteLane(t, dir, mans, lens)
		}
		row := map[string]any{"remote": remote, "variant": variant, "family": f.name, "split": f.split, "versions": len(shas), "cold_packs": packs,
			"cold": cold, "alloc": alloc, "rebalance_wall": rebWall, "rebalance_cpu": rebCPU, "rss_peak": rss,
			"read_wall": readWall, "read_cpu": readCPU, "range4k_us": rangeUS, "verify": "ok", "at": time.Now().UTC().Format(time.RFC3339)}
		b, _ := json.Marshal(row)
		t.Logf("%s", b)
		if w != nil {
			w.Write(append(b, '\n'))
		}
		os.RemoveAll(dir)
	}
}

// df33Alloc is the store's allocated bytes without the disposable plan cache.
func df33Alloc(dir string) (alloc int64) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.Contains(p, string(filepath.Separator)+"plan-cache"+string(filepath.Separator)) {
			return nil
		}
		var st syscall.Stat_t
		if syscall.Stat(p, &st) == nil {
			alloc += st.Blocks * 512
		}
		return nil
	})
	return
}

// df33RemoteLane offloads the cold packs to a local S3 endpoint behind the DF22 shaper (20 ms RTT, 200 Mbit/s)
// and measures retained local bytes (stubs and read indexes), remote object bytes, then 200 isolated 4 KiB
// reads and every whole version with a cold dictionary cache: GETs, bytes fetched and wall per read.
func df33RemoteLane(t *testing.T, dir string, mans []manifestV1, lens []int64) map[string]any {
	r := newDF22Remote(t)
	shaper := newDF22Net(r.url)
	ts := httptest.NewServer(shaper)
	defer ts.Close()
	shaper.set(20*time.Millisecond, 200)
	t0 := time.Now()
	s := df23Offload(t, dir, r, ts.URL)
	defer s.Close()
	offWall := time.Since(t0).Seconds()
	var remoteBytes int64
	if res, err := r.store.ListObjectsV2(r.bucket, "", "", "", 1000); err == nil {
		for _, o := range res.contents {
			remoteBytes += o.entry.size
		}
	}
	local := df33Alloc(dir)
	df33ResetDictCache()
	df33DropRemote(dir) // a fresh page cache: offload's read-back is not a reader's
	g0, b0 := shaper.gets.Load(), shaper.bytesIn.Load()
	rng := rand.New(rand.NewPCG(34, 34))
	t0 = time.Now()
	n := 0
	for range 200 {
		i := rng.IntN(len(mans))
		if lens[i] == 0 {
			continue
		}
		off := rng.Int64N(max(1, lens[i]-4096))
		if _, err := s.readManifestRange(mans[i], byteRange{off, min(lens[i], off+4096) - 1}); err != nil {
			t.Fatal(err)
		}
		n++
	}
	sparse := map[string]any{"reads": n, "gets": shaper.gets.Load() - g0, "bytes": shaper.bytesIn.Load() - b0, "ms_per_read": time.Since(t0).Seconds() * 1e3 / float64(max(1, n))}
	df33ResetDictCache()
	df33DropRemote(dir)
	g0, b0 = shaper.gets.Load(), shaper.bytesIn.Load()
	t0 = time.Now()
	for i, m := range mans {
		if lens[i] == 0 {
			continue
		}
		if _, err := s.readManifestRange(m, byteRange{0, lens[i] - 1}); err != nil {
			t.Fatal(err)
		}
	}
	// release keep-alive connections so the servers' Close does not wait on them
	df33DropRemote(dir)
	shaper.client.CloseIdleConnections()
	whole := map[string]any{"gets": shaper.gets.Load() - g0, "bytes": shaper.bytesIn.Load() - b0, "wall": time.Since(t0).Seconds()}
	return map[string]any{"offload_wall": offWall, "remote_bytes": remoteBytes, "local_alloc": local, "sparse4k": sparse, "whole": whole}
}

func df33DropRemote(dir string) {
	if v, ok := remoteStores.LoadAndDelete(filepath.Clean(dir)); ok {
		v.(*remoteStore).http.CloseIdleConnections()
	}
}

// TestDF33OldReaderFixtures writes two cold stores into DF33_OLDREADER_DIR for the previous binary:
// small/ (dictionaries of at most 32 KiB: readable by older builds) and big/ (a larger dictionary and
// store feature packndict2: older builds must refuse the store, not report chunks missing).
func TestDF33OldReaderFixtures(t *testing.T) {
	out := os.Getenv("DF33_OLDREADER_DIR")
	if out == "" {
		t.Skip("DF33_OLDREADER_DIR unset")
	}
	for name, objs := range map[string]map[string][]byte{"small": df33SmallObjects(300), "big": df33BigObjects(600)} {
		dir := df23Native(t, objs)
		dst := filepath.Join(out, name)
		os.RemoveAll(dst)
		if b, err := exec.Command("cp", "-a", dir, dst).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, b)
		}
		var keys []string
		for k, v := range objs {
			h := sha256.Sum256(v)
			keys = append(keys, k+"\t"+hex.EncodeToString(h[:]))
		}
		slices.Sort(keys)
		os.WriteFile(dst+".objects.tsv", []byte(strings.Join(keys, "\n")+"\n"), 0o644)
	}
}

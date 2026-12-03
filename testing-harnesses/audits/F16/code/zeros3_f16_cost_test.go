//go:build f16cost

package main

// F16 cost map of the current engine (research harness, not a regression test).
// It drives the real engine through the same in-process ingest/commit and read
// paths the HTTP handlers use (PutObject/GetObject test helpers), then charges
// every byte the store holds to a layer: payload records, manifest records,
// pack/segment framing, journal, namespace checkpoint pages, loose files, etc.
//
//	F16_CORPUS  directory with manifest-*.tsv written by code/fetch_f16.py
//	F16_FAMILY  family name, or synth:<count>:<bytes>:<seed> for generated objects
//	F16_LANE    v1 (defaults) | bin (opt-in J2 journal + binary journal frames + binary manifests)
//	F16_STORE   store directory (removed first)
//	F16_OUT     JSONL receipt file (appended)
//	F16_MAINT   1: also run gc + repack -compress + compact + gc and charge the result
//
// go test -tags f16cost -run TestF16Cost -count=1 -timeout 0

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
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

type f16Put struct {
	key  string
	file string
	data []byte
}

func f16Inputs(t *testing.T) []f16Put {
	fam := os.Getenv("F16_FAMILY")
	if strings.HasPrefix(fam, "synth:") {
		p := strings.Split(fam, ":")
		n, _ := strconv.Atoi(p[1])
		sz, _ := strconv.Atoi(p[2])
		seed, _ := strconv.Atoi(p[3])
		return f16Synth(n, sz, uint64(seed))
	}
	c := os.Getenv("F16_CORPUS")
	var out []f16Put
	ms, _ := filepath.Glob(filepath.Join(c, "manifest-*.tsv"))
	for _, m := range ms {
		f, err := os.Open(m)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		sc.Scan()
		for sc.Scan() {
			r := strings.Split(sc.Text(), "\t")
			if r[0] != fam {
				continue
			}
			key := r[3]
			if r[2] == "V" {
				key, _, _ = strings.Cut(r[3], "@")
			}
			out = append(out, f16Put{key: key, file: filepath.Join(c, r[0], r[3])})
		}
		f.Close()
	}
	if len(out) == 0 {
		t.Fatalf("no inputs for %q", fam)
	}
	return out
}

// f16Synth makes n small text-like objects of about sz bytes (uniform 0.5..1.5 sz) with key
// paths like a package tree; content mixes a shared vocabulary with per-object tokens.
func f16Synth(n, sz int, seed uint64) []f16Put {
	r := rand.New(rand.NewPCG(seed, 16))
	words := make([]string, 512)
	for i := range words {
		b := make([]byte, 3+r.IntN(8))
		for j := range b {
			b[j] = byte('a' + r.IntN(26))
		}
		words[i] = string(b)
	}
	out := make([]f16Put, n)
	for i := range out {
		target := sz/2 + r.IntN(sz+1)
		var sb strings.Builder
		for sb.Len() < target {
			if r.IntN(8) == 0 {
				fmt.Fprintf(&sb, "%x ", r.Uint64())
			} else {
				sb.WriteString(words[r.IntN(len(words))])
				sb.WriteByte(' ')
			}
		}
		out[i] = f16Put{key: fmt.Sprintf("pkg%04d/v%d/src/file%05d.js", i/50, i%3, i), data: []byte(sb.String()[:target])}
	}
	return out
}

func (p f16Put) bytes(t *testing.T) []byte {
	if p.data != nil {
		return p.data
	}
	b, err := os.ReadFile(p.file)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func f16ProcIO(field string) int64 {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(l, ": "); ok && k == field {
			n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			return n
		}
	}
	return 0
}

func f16CPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
}

func f16Open(t *testing.T, dir, lane string, create bool) *Store {
	t.Helper()
	var s *Store
	var err error
	switch lane {
	case "v1":
		s, err = OpenStore(dir)
	case "bin":
		if create {
			os.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
			defer os.Unsetenv("ZEROS3_JOURNAL_FORMAT")
		}
		s, err = openStoreWithFeatures(dir, true, nsCheckpointDefault(), false, false, false, storeResearch{binary: true})
		if err == nil {
			s.writeBinaryManifests = true
		}
	default:
		t.Fatalf("lane %q", lane)
	}
	if err != nil {
		t.Fatal(err)
	}
	return s
}

type f16Class struct {
	Files    int   `json:"files"`
	Apparent int64 `json:"apparent"`
	Alloc    int64 `json:"alloc"`
}

// f16Records charges every pack and segment record: payload bytes by class
// (chunk, manifest, dictionary, other) and framing (pack header, record headers,
// index, footer).
type f16Records struct {
	ChunkRecs, ManifestRecs, DictRecs                  int
	ChunkStored, ManifestStored, DictStored            int64
	ChunkLogical, ManifestLogical                      int64
	RecordHeaders, IndexBytes, FooterBytes, FileHeader int64
	Codecs                                             map[string]int
}

func f16ScanPack(path string, manifests map[[32]byte]bool, out *f16Records) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(b) < packHeaderSize || string(b[:4]) != packMagic {
		return fmt.Errorf("%s: not a pack", path)
	}
	end := int64(len(b))
	sealed := strings.HasSuffix(path, packFileSuffix)
	if sealed {
		ft := b[len(b)-packFooterSize:]
		count := binary.LittleEndian.Uint64(ft[8:])
		idx := binary.LittleEndian.Uint64(ft[16:])
		end = int64(idx)
		out.IndexBytes += int64(count) * packIndexEntrySize
		out.FooterBytes += packFooterSize
	}
	out.FileHeader += packHeaderSize
	off := int64(packHeaderSize)
	for off+packRecordHeaderSize <= end {
		var sum [32]byte
		copy(sum[:], b[off:off+32])
		logical := int64(binary.LittleEndian.Uint32(b[off+32:]))
		stored := int64(binary.LittleEndian.Uint32(b[off+36:]))
		codec := b[off+40]
		out.RecordHeaders += packRecordHeaderSize
		out.Codecs[strconv.Itoa(int(codec))]++
		switch {
		case codec == packCodecDict || codec == packCodecNativeDict || codec == packCodecPresetDict:
			out.DictRecs++
			out.DictStored += stored
		case manifests[sum]:
			out.ManifestRecs++
			out.ManifestStored += stored
			out.ManifestLogical += logical
		default:
			out.ChunkRecs++
			out.ChunkStored += stored
			out.ChunkLogical += logical
		}
		off += packRecordHeaderSize + stored
	}
	if off != end {
		return fmt.Errorf("%s: records end at %d, expected %d", path, off, end)
	}
	return nil
}

func f16Breakdown(t *testing.T, dir string, manifests map[[32]byte]bool) (map[string]*f16Class, *f16Records) {
	classes := map[string]*f16Class{}
	recs := &f16Records{Codecs: map[string]int{}}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		cls := strings.SplitN(rel, string(filepath.Separator), 2)[0]
		if strings.HasPrefix(rel, "tiers/") {
			parts := strings.Split(rel, "/")
			cls = "tiers/" + parts[1] + "/" + parts[2]
		}
		if strings.HasSuffix(p, packFileSuffix) || strings.HasSuffix(p, segFileSuffix) {
			if err := f16ScanPack(p, manifests, recs); err != nil {
				t.Errorf("scan: %v", err)
			}
		}
		var st syscall.Stat_t
		if syscall.Stat(p, &st) != nil {
			return nil
		}
		c := classes[cls]
		if c == nil {
			c = &f16Class{}
			classes[cls] = c
		}
		c.Files++
		c.Apparent += st.Size
		c.Alloc += st.Blocks * 512
		return nil
	})
	return classes, recs
}

func f16Manifests(t *testing.T, s *Store, puts []f16Put) map[[32]byte]bool {
	m := map[[32]byte]bool{}
	seen := map[string]bool{}
	for _, p := range puts {
		if seen[p.key] {
			continue
		}
		seen[p.key] = true
		hist, cur, err := s.ListVersions("b", p.key)
		if err != nil {
			continue
		}
		if cur != nil {
			m[cur.manifestSHA256] = true
		}
		for _, h := range hist {
			m[h.manifestSHA256] = true
		}
	}
	return m
}

func f16Pct(d []time.Duration, q float64) float64 {
	if len(d) == 0 {
		return 0
	}
	s := slices.Clone(d)
	slices.Sort(s)
	return float64(s[int(q*float64(len(s)-1))].Nanoseconds()) / 1e3
}

func f16Heap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func TestF16Cost(t *testing.T) {
	dir, out, lane := os.Getenv("F16_STORE"), os.Getenv("F16_OUT"), os.Getenv("F16_LANE")
	if dir == "" || out == "" || lane == "" {
		t.Skip("set F16_STORE, F16_OUT, F16_LANE")
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	puts := f16Inputs(t)
	os.RemoveAll(dir)
	rec := map[string]any{"family": os.Getenv("F16_FAMILY"), "lane": lane, "go": runtime.Version()}

	// ingest (one writer, sequential PUTs; versioned families oldest first under one key)
	h0 := f16Heap()
	s := f16Open(t, dir, lane, true)
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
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
		if _, err := s.PutObject("b", p.key, data, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		putLat = append(putLat, time.Since(ts))
	}
	rec["objects"], rec["keys"], rec["logical"] = len(puts), len(keys), logical
	rec["put_wall_s"], rec["put_cpu_s"], rec["put_write_bytes"] = time.Since(t0).Seconds(), f16CPU()-c0, f16ProcIO("write_bytes")-w0
	rec["put_p50_us"], rec["put_p99_us"] = f16Pct(putLat, 0.5), f16Pct(putLat, 0.99)
	man := f16Manifests(t, s, puts)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	_ = h0
	cls, recs := f16Breakdown(t, dir, man)
	rec["after_put"] = map[string]any{"classes": cls, "records": recs}

	measure := func(stage string) {
		st := map[string]any{}
		runtime.GC()
		hb := f16Heap()
		t1 := time.Now()
		s := f16Open(t, dir, lane, false)
		st["open_s"] = time.Since(t1).Seconds()
		st["open_heap_delta"] = int64(f16Heap()) - int64(hb)
		var head, get, neg []time.Duration
		ks := make([]string, 0, len(keys))
		for k := range keys {
			ks = append(ks, k)
		}
		slices.Sort(ks)
		for _, k := range ks {
			ts := time.Now()
			if _, _, err := s.HeadObject("b", k); err != nil {
				t.Fatal(err)
			}
			head = append(head, time.Since(ts))
		}
		for i := 0; i < 2000 && i < len(ks)*4; i++ {
			k := fmt.Sprintf("%s.absent%d", ks[i%len(ks)], i)
			ts := time.Now()
			if _, _, err := s.HeadObject("b", k); err == nil {
				t.Fatal("absent key found")
			}
			neg = append(neg, time.Since(ts))
		}
		var getBytes int64
		for _, k := range ks {
			ts := time.Now()
			_, data, err := s.GetObject("b", k)
			if err != nil {
				t.Fatal(err)
			}
			get = append(get, time.Since(ts))
			if sha256.Sum256(data) != sums[k] {
				t.Fatalf("%s: content mismatch", k)
			}
			getBytes += int64(len(data))
		}
		t2 := time.Now()
		listed, after := 0, ""
		for {
			pg, err := s.ListObjectsV2("b", "", "", after, 1000)
			if err != nil {
				t.Fatal(err)
			}
			listed += len(pg.contents)
			if !pg.truncated {
				break
			}
			after = pg.lastConsumedKey
		}
		st["list_s"], st["listed"] = time.Since(t2).Seconds(), listed
		st["head_p50_us"], st["head_p99_us"] = f16Pct(head, 0.5), f16Pct(head, 0.99)
		st["neg_p50_us"], st["neg_p99_us"] = f16Pct(neg, 0.5), f16Pct(neg, 0.99)
		st["get_p50_us"], st["get_p99_us"], st["get_bytes"] = f16Pct(get, 0.5), f16Pct(get, 0.99), getBytes
		st["warm_heap"] = f16Heap()
		s.Close()
		rec[stage] = st
	}
	measure("read_after_put")

	if os.Getenv("F16_MAINT") == "1" {
		w0, c0, t0 := f16ProcIO("write_bytes"), f16CPU(), time.Now()
		if _, err := gcCollect(dir, true); err != nil {
			t.Fatal(err)
		}
		if _, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := compactStore(dir, authCompactOpts()); err != nil {
			t.Fatal(err)
		}
		if _, err := gcCollect(dir, true); err != nil {
			t.Fatal(err)
		}
		rec["maint_wall_s"], rec["maint_cpu_s"], rec["maint_write_bytes"] = time.Since(t0).Seconds(), f16CPU()-c0, f16ProcIO("write_bytes")-w0
		cls, recs := f16Breakdown(t, dir, man)
		rec["after_maint"] = map[string]any{"classes": cls, "records": recs}
		measure("read_after_maint")
	}
	j, _ := json.Marshal(rec)
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(append(j, '\n'))
	f.Close()
	t.Logf("%s", j)
	_ = hex.EncodeToString
}

//go:build df40cost

package main

// DF40 Phase A cost harness (research, not a regression test). It drives the
// real engine in process through the same commit paths the HTTP handlers use,
// with a chronological trace: ingest, churn rounds (overwrite, delete, copy,
// re-put), exact history prune, optional maintenance. After each stage it
// charges every file by st_blocks and breaks the journal down by record type.
// It also screens sealed-history encodings of the actual journal bytes.
//
//	DF40_CORPUS  directory with manifest-*.tsv (fetch_df35.py layout)
//	DF40_FAMILY  family, or synth:<count>:<bytes>:<seed>
//	DF40_STORE   store directory (removed first)
//	DF40_OUT     JSONL receipt (appended)
//	DF40_ROUNDS  churn rounds (default 4)
//	DF40_MAINT   1: also run gc + repack + compact + gc at the end
//	DF40_SEAL    1: run the native journal seal after prune and charge it
//
// go test -tags df40cost -run TestDF40Cost -count=1 -timeout 0

import (
	"bufio"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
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

type df40Put struct {
	key  string
	file string
	data []byte
}

func df40Inputs(t *testing.T) []df40Put {
	fam := os.Getenv("DF40_FAMILY")
	if strings.HasPrefix(fam, "synth:") {
		p := strings.Split(fam, ":")
		n, _ := strconv.Atoi(p[1])
		sz, _ := strconv.Atoi(p[2])
		seed, _ := strconv.Atoi(p[3])
		return df40Synth(n, sz, uint64(seed))
	}
	c := os.Getenv("DF40_CORPUS")
	var out []df40Put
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
			out = append(out, df40Put{key: key, file: filepath.Join(c, r[0], r[3])})
		}
		f.Close()
	}
	if len(out) == 0 {
		t.Fatalf("no inputs for %q", fam)
	}
	return out
}

func df40Synth(n, sz int, seed uint64) []df40Put {
	r := rand.New(rand.NewPCG(seed, 40))
	words := make([]string, 512)
	for i := range words {
		b := make([]byte, 3+r.IntN(8))
		for j := range b {
			b[j] = byte('a' + r.IntN(26))
		}
		words[i] = string(b)
	}
	out := make([]df40Put, n)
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
		out[i] = df40Put{key: fmt.Sprintf("pkg%04d/v%d/src/file%05d.js", i/50, i%3, i), data: []byte(sb.String()[:target])}
	}
	return out
}

func (p df40Put) bytes(t *testing.T) []byte {
	if p.data != nil {
		return p.data
	}
	b, err := os.ReadFile(p.file)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func df40CPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
}

type df40Class struct {
	Files    int   `json:"files"`
	Apparent int64 `json:"apparent"`
	Alloc    int64 `json:"alloc"`
}

// df40Classes charges every file under dir by its first path element (the
// journal directory by file name).
func df40Classes(dir string) map[string]*df40Class {
	classes := map[string]*df40Class{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		parts := strings.Split(rel, string(filepath.Separator))
		cls := parts[0]
		switch {
		case cls == "journal" && len(parts) > 1:
			cls = "journal/" + parts[1]
		case cls == "tiers" && len(parts) > 2:
			cls = "tiers/" + parts[1] + "/" + parts[2]
		}
		var st syscall.Stat_t
		if syscall.Stat(p, &st) != nil {
			return nil
		}
		c := classes[cls]
		if c == nil {
			c = &df40Class{}
			classes[cls] = c
		}
		c.Files++
		c.Apparent += st.Size
		c.Alloc += st.Blocks * 512
		return nil
	})
	return classes
}

type df40JType struct {
	Frames  int   `json:"frames"`
	Payload int64 `json:"payload"`
	JSON    int   `json:"json"`
}

// df40Journal breaks the logical journal down by record type.
func df40Journal(t *testing.T, r io.ReaderAt, end int64) (map[string]*df40JType, []byte) {
	out := map[string]*df40JType{}
	raw := make([]byte, end)
	if _, err := r.ReadAt(raw, 0); err != nil && err != io.EOF {
		t.Fatal(err)
	}
	sc, _, err := scanJournalRange(bytes.NewReader(raw), 0, end, 0, false, func(rec journalRecord) error {
		k := strconv.Itoa(int(rec.recType))
		c := out[k]
		if c == nil {
			c = &df40JType{}
			out[k] = c
		}
		c.Frames++
		c.Payload += int64(len(rec.payload))
		if len(rec.payload) > 0 && rec.payload[0] == '{' {
			c.JSON++
		}
		return nil
	})
	if err != nil || sc.Damage != nil {
		t.Fatalf("journal scan: %v %v", err, sc.Damage)
	}
	return out, raw
}

// df40Screen compresses the exact frame stream in independent frame-aligned
// blocks and reports stored bytes and codec time.
func df40Screen(raw []byte) []map[string]any {
	var frames []int // frame end offsets
	sc, _, _ := scanJournalRange(bytes.NewReader(raw), 0, int64(len(raw)), 0, false, nil)
	_ = sc
	for off := 0; off+journalHeaderSize <= len(raw); {
		n := int(uint32(raw[off+16])<<24 | uint32(raw[off+17])<<16 | uint32(raw[off+18])<<8 | uint32(raw[off+19]))
		off += journalHeaderSize + n + 4
		frames = append(frames, off)
	}
	var res []map[string]any
	for _, block := range []int{64 << 10, 256 << 10, 1 << 20, 4 << 20} {
		for _, level := range []int{1, 6, 9} {
			var stored, blocks int
			t0 := time.Now()
			var comp [][]byte
			start := 0
			for i := 0; i < len(frames); {
				end := start
				for i < len(frames) && (end == start || frames[i]-start <= block) {
					end = frames[i]
					i++
				}
				var b bytes.Buffer
				w, _ := flate.NewWriter(&b, level)
				w.Write(raw[start:end])
				w.Close()
				comp = append(comp, b.Bytes())
				stored += b.Len()
				blocks++
				start = end
			}
			enc := time.Since(t0)
			t1 := time.Now()
			for _, c := range comp {
				io.Copy(io.Discard, flate.NewReader(bytes.NewReader(c)))
			}
			dec := time.Since(t1)
			res = append(res, map[string]any{"block": block, "level": level, "stored": stored, "blocks": blocks,
				"index": blocks * 40, "enc_s": enc.Seconds(), "dec_s": dec.Seconds()})
		}
	}
	return res
}

func TestDF40Cost(t *testing.T) {
	dir, out := os.Getenv("DF40_STORE"), os.Getenv("DF40_OUT")
	if dir == "" || out == "" {
		t.Skip("set DF40_STORE, DF40_OUT")
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	puts := df40Inputs(t)
	rounds := 4
	if v := os.Getenv("DF40_ROUNDS"); v != "" {
		rounds, _ = strconv.Atoi(v)
	}
	os.RemoveAll(dir)
	rec := map[string]any{"family": os.Getenv("DF40_FAMILY"), "go": runtime.Version(), "rounds": rounds}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("DF40_BINMAN") == "1" {
		s.writeBinaryManifests = true
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	mutations := 0
	sums := map[string][32]byte{}
	var logical int64
	c0, t0 := df40CPU(), time.Now()
	var putLat []time.Duration
	for _, p := range puts {
		data := p.bytes(t)
		logical += int64(len(data))
		ts := time.Now()
		if _, err := s.PutObject("b", p.key, data, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		putLat = append(putLat, time.Since(ts))
		sums[p.key] = sha256.Sum256(data)
		mutations++
	}
	rec["objects"], rec["logical"] = len(puts), logical
	rec["put_wall_s"], rec["put_cpu_s"] = time.Since(t0).Seconds(), df40CPU()-c0
	slices.Sort(putLat)
	rec["put_p50_us"], rec["put_p99_us"] = putLat[len(putLat)/2].Microseconds(), putLat[len(putLat)*99/100].Microseconds()
	stage := func(name string) {
		end := s.journal.writeOffset
		types, raw := df40Journal(t, s.journal.log, end)
		rec[name] = map[string]any{"mutations": mutations, "journal_end": end, "types": types, "classes": df40Classes(dir),
			"sealed_end": s.journal.log.sealedEnd()}
		if name == "after_prune" {
			rec["screen"] = df40Screen(raw)
		}
	}
	stage("after_put")
	keys := slices.Sorted(func(yield func(string) bool) {
		for k := range sums {
			if !yield(k) {
				return
			}
		}
	})
	r := rand.New(rand.NewPCG(40, 1))
	var deleted []string
	for round := 0; round < rounds; round++ {
		for _, k := range deleted {
			data := []byte(fmt.Sprintf("// restored %d\n", round))
			if _, err := s.PutObject("b", k, data, "text/plain", map[string]string{"round": strconv.Itoa(round)}); err != nil {
				t.Fatal(err)
			}
			sums[k] = sha256.Sum256(data)
			mutations++
		}
		deleted = deleted[:0]
		for _, k := range keys {
			switch x := r.IntN(100); {
			case x < 20:
				_, old, err := s.GetObject("b", k)
				if err != nil {
					t.Fatal(err)
				}
				data := append(slices.Clone(old), fmt.Sprintf("\n// churn round %d\n", round)...)
				if _, err := s.PutObject("b", k, data, "application/javascript", map[string]string{"round": strconv.Itoa(round), "owner": "df40 ünïcode"}); err != nil {
					t.Fatal(err)
				}
				sums[k] = sha256.Sum256(data)
				mutations++
			case x < 23:
				if err := s.DeleteObject("b", k); err != nil {
					t.Fatal(err)
				}
				delete(sums, k)
				deleted = append(deleted, k)
				mutations++
			case x < 25:
				dst := fmt.Sprintf("copies/r%d/%s", round, k)
				if _, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: k, DstBucket: "b", DstKey: dst}); err != nil {
					t.Fatal(err)
				}
				sums[dst] = sums[k]
				mutations++
			}
		}
	}
	stage("after_churn")
	keep := 2
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyHistoryPrune(&res); err != nil {
		t.Fatal(err)
	}
	mutations++
	stage("after_prune")
	if os.Getenv("DF40_SEAL") == "1" {
		c1, t1 := df40CPU(), time.Now()
		sr, err := s.maintainJournalSeal(1)
		if err != nil {
			t.Fatal(err)
		}
		rec["seal_wall_s"], rec["seal_cpu_s"], rec["seal"] = time.Since(t1).Seconds(), df40CPU()-c1, sr
		stage("after_seal")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopen := func(name string) {
		t1 := time.Now()
		s2, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		open := time.Since(t1)
		for k, want := range sums {
			_, data, err := s2.GetObject("b", k)
			if err != nil || sha256.Sum256(data) != want {
				t.Fatalf("%s: %s: %v", name, k, err)
			}
		}
		s2.Close()
		rec[name+"_open_s"] = open.Seconds()
	}
	reopen("reopen")
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	reopen("reopen_full_replay")
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "")
	if os.Getenv("DF40_MAINT") == "1" {
		t2 := time.Now()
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
		rec["maint_wall_s"] = time.Since(t2).Seconds()
		rec["after_maint"] = map[string]any{"classes": df40Classes(dir)}
		reopen("reopen_maint")
	}
	j, _ := json.Marshal(rec)
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(append(j, '\n'))
	f.Close()
	t.Logf("%s", j)
}

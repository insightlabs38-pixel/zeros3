package main

// DF40 integrated metadata profile: one workload, compiled unchanged against the
// DF39 engine (incumbent) and the DF40 engine (candidate). It uses only APIs both
// engines have. Skipped unless DF40_PROFILE is set.
//
//	DF40_PROFILE      input: a directory of files (each one object), or synth:N:SIZE:SEED
//	DF40_PROFILE_SEED workload seed (overwrites, deletes, copies)
//	DF40_PROFILE_OUT  JSON-lines receipt to append to
//	DF40_PROFILE_DIR  scratch store directory (removed first and after)

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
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

type df40Obj struct {
	key  string
	data []byte
}

func df40ProfileInputs(t *testing.T, spec string) []df40Obj {
	t.Helper()
	var out []df40Obj
	if rest, ok := strings.CutPrefix(spec, "synth:"); ok {
		f := strings.Split(rest, ":")
		n, _ := strconv.Atoi(f[0])
		size, _ := strconv.Atoi(f[1])
		seed, _ := strconv.ParseUint(f[2], 10, 64)
		r := rand.New(rand.NewPCG(seed, 40))
		for i := range n {
			b := make([]byte, size/2+r.IntN(size))
			const alphabet = "abcdefghijklmnopqrstuvwxyz {}:,\"\n0123456789"
			for j := range b {
				b[j] = alphabet[r.IntN(len(alphabet))]
			}
			out = append(out, df40Obj{fmt.Sprintf("s%02d/%06d.json", i%37, i), b})
		}
		return out
	}
	err := filepath.WalkDir(spec, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(spec, p)
		out = append(out, df40Obj{filepath.ToSlash(rel), b})
		return nil
	})
	if err != nil || len(out) == 0 {
		t.Fatalf("inputs %s: %d objects, %v", spec, len(out), err)
	}
	return out
}

func df40ContentType(key string) string {
	switch filepath.Ext(key) {
	case ".json":
		return "application/json"
	case ".js", ".mjs", ".cjs":
		return "text/javascript"
	case ".md", ".txt":
		return "text/plain"
	case ".ts":
		return "application/typescript"
	}
	return "application/octet-stream"
}

// df40Classes returns allocated bytes (st_blocks) per top-level class.
func df40ProfileBytes(dir string) map[string]int64 {
	out := map[string]int64{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		class, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
		if class == "journal" && strings.HasPrefix(filepath.ToSlash(rel), "journal/namespace") {
			class = "journal-checkpoint"
		}
		out[class] += fi.Sys().(*syscall.Stat_t).Blocks * 512
		out["total"] += fi.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	})
	return out
}

func df40VmHWM() int64 {
	b, _ := os.ReadFile("/proc/self/status")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "VmHWM:"); ok {
			n, _ := strconv.ParseInt(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "kB")), 10, 64)
			return n << 10
		}
	}
	return 0
}

func df40Median(f func() time.Duration) float64 {
	var d []time.Duration
	for range 7 {
		d = append(d, f())
	}
	slices.Sort(d)
	return d[3].Seconds()
}

func TestDF40IntegratedProfile(t *testing.T) {
	spec := os.Getenv("DF40_PROFILE")
	if spec == "" {
		t.Skip("set DF40_PROFILE to an input for the integrated A/B profile")
	}
	seed, _ := strconv.ParseUint(os.Getenv("DF40_PROFILE_SEED"), 10, 64)
	dir := os.Getenv("DF40_PROFILE_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	os.RemoveAll(dir)
	defer os.RemoveAll(dir)
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	objs := df40ProfileInputs(t, spec)
	r := rand.New(rand.NewPCG(seed, 4040))
	rec := map[string]any{"input": spec, "seed": seed, "objects": len(objs), "go": runtime.Version()}
	walls, hwm := map[string]float64{}, map[string]int64{}
	phase := func(name string, f func()) {
		t0 := time.Now()
		f()
		walls[name] += time.Since(t0).Seconds()
		hwm[name] = df40VmHWM()
	}
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][32]byte{}
	mutations := 0
	put := func(key string, data []byte) {
		if _, err := s.PutObject("b", key, data, df40ContentType(key), map[string]string{"source": "df40", "rev": strconv.Itoa(mutations)}); err != nil {
			t.Fatal(err)
		}
		want[key] = sha256.Sum256(data)
		mutations++
	}
	current := map[string][]byte{}
	phase("ingest", func() {
		for _, o := range objs {
			put(o.key, o.data)
			current[o.key] = o.data
		}
	})
	keys := slices.Sorted(func(yield func(string) bool) {
		for k := range current {
			if !yield(k) {
				return
			}
		}
	})
	phase("churn", func() {
		var deleted []string
		for round := range 4 {
			for _, k := range deleted {
				put(k, current[k])
			}
			deleted = deleted[:0]
			for _, k := range keys {
				switch x := r.IntN(100); {
				case x < 20:
					b := bytes.Clone(current[k])
					tag := []byte(fmt.Sprintf("/*r%d*/", round))
					at := r.IntN(len(b) + 1)
					b = append(b[:at], append(tag, b[at:]...)...)
					current[k] = b
					put(k, b)
				case x < 23:
					if err := s.DeleteObject("b", k); err != nil && !errors.Is(err, errNoSuchKey) {
						t.Fatal(err)
					}
					delete(want, k)
					deleted = append(deleted, k)
					mutations++
				case x < 25:
					if _, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: k, DstBucket: "b", DstKey: k + ".copy"}); err != nil {
						t.Fatal(err)
					}
					want[k+".copy"] = want[k]
					mutations++
				}
			}
		}
	})
	keep := 2
	phase("prune", func() {
		res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
		mustOK(t, err)
		mustOK(t, s.ApplyHistoryPrune(&res))
	})
	mustOK(t, s.Close())
	rec["bytes_before_gc"] = df40ProfileBytes(dir)
	phase("gc", func() {
		if _, err := gcCollect(dir, true); err != nil {
			t.Fatal(err)
		}
	})
	rec["bytes"] = df40ProfileBytes(dir)
	rec["mutations"] = mutations
	walls["reopen"] = df40Median(func() time.Duration {
		t0 := time.Now()
		s, err := OpenStore(dir)
		mustOK(t, err)
		d := time.Since(t0)
		mustOK(t, s.Close())
		return d
	})
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	walls["replay"] = df40Median(func() time.Duration {
		t0 := time.Now()
		s, err := OpenStore(dir)
		mustOK(t, err)
		d := time.Since(t0)
		mustOK(t, s.Close())
		return d
	})
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "")
	s, err = OpenStore(dir)
	mustOK(t, err)
	phase("verify", func() {
		v, err := s.Verify(true)
		mustOK(t, err)
		if !v.OK() {
			t.Fatalf("deep verify: %+v", v)
		}
	})
	phase("read", func() {
		for k, sum := range want {
			_, data, err := s.GetObject("b", k)
			if err != nil || sha256.Sum256(data) != sum {
				t.Fatalf("read %s: %v", k, err)
			}
		}
	})
	st, err := s.computeStats(statsScope{})
	mustOK(t, err)
	rec["manifest_bytes"], rec["versions"] = st.ManifestFileBytes, st.VersionCount
	mustOK(t, s.Close())
	rec["walls"], rec["vmhwm"], rec["vmhwm_after"], rec["exact"] = walls, df40VmHWM(), hwm, true
	j, _ := json.Marshal(rec)
	t.Log(string(j))
	if o := os.Getenv("DF40_PROFILE_OUT"); o != "" {
		f, err := os.OpenFile(o, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		mustOK(t, err)
		f.Write(append(j, '\n'))
		f.Close()
	}
}

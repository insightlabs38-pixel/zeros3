//go:build f20

package main

// F20 lifecycle applier (research, not a regression test). Applies one epoch of a chronological trace
// (code/make_trace_f20.py: put / delete / prune ops) to a store through the in-process PutObject, DeleteObject and
// history-prune paths, then closes the store. Maintenance (optimize, gc, repack) runs afterwards as separate CLI
// processes of the lane's engine binary, so every pass is a fresh process (a restart) with its own executable.
//
//	F20_TRACE F20_CORPUS F20_SPLIT F20_STORE F20_EPOCH F20_OUT
//
// go test -tags f20 -run '^TestF20Apply$' -count=1 -timeout 0

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type f20Op struct {
	seq, epoch         int
	op, key, fam, name string
	size               int64
	sha, arg           string
}

func f20Trace(t testing.TB) []f20Op {
	f, err := os.Open(os.Getenv("F20_TRACE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []f20Op
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	sc.Scan()
	for sc.Scan() {
		r := strings.Split(sc.Text(), "\t")
		for len(r) < 9 {
			r = append(r, "")
		}
		seq, _ := strconv.Atoi(r[0])
		ep, _ := strconv.Atoi(r[1])
		size, _ := strconv.ParseInt(r[6], 10, 64)
		out = append(out, f20Op{seq, ep, r[2], r[3], r[4], r[5], size, r[7], r[8]})
	}
	return out
}

func f20CPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
}

func TestF20Apply(t *testing.T) {
	root := os.Getenv("F20_STORE")
	if root == "" {
		t.Skip("F20_STORE unset")
	}
	epoch, err := strconv.Atoi(os.Getenv("F20_EPOCH"))
	if err != nil {
		t.Fatal("F20_EPOCH")
	}
	fresh := false
	if _, err := os.Stat(root); os.IsNotExist(err) {
		fresh = true
	}
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if fresh {
		if err := s.CreateBucket("b"); err != nil {
			t.Fatal(err)
		}
	}
	c0, w0 := f20CPU(), time.Now()
	var puts, dels, prunes int
	var logical int64
	for _, o := range f20Trace(t) {
		if o.epoch != epoch {
			continue
		}
		switch o.op {
		case "put":
			data, err := os.ReadFile(filepath.Join(os.Getenv("F20_CORPUS"), os.Getenv("F20_SPLIT"), o.fam, o.name))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.PutObject("b", o.key, data, "application/octet-stream", nil); err != nil {
				t.Fatalf("%s: %v", o.key, err)
			}
			puts++
			logical += int64(len(data))
		case "delete":
			if err := s.DeleteObject("b", o.key); err != nil {
				t.Fatalf("delete %s: %v", o.key, err)
			}
			dels++
		case "prune":
			keep := 2
			if n, err := strconv.Atoi(o.arg); err == nil && n > 0 {
				keep = n
			}
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: o.key, KeepLast: &keep})
			if err == nil {
				err = s.ApplyHistoryPrune(&res)
			}
			if err != nil {
				t.Fatalf("prune %s: %v", o.key, err)
			}
			prunes++
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if out := os.Getenv("F20_OUT"); out != "" {
		f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(map[string]any{"kind": "F20_APPLY", "epoch": epoch, "puts": puts, "deletes": dels,
			"prunes": prunes, "logical": logical, "cpu_s": f20CPU() - c0, "wall_s": time.Since(w0).Seconds()})
		f.Write(append(b, '\n'))
		f.Close()
	}
}

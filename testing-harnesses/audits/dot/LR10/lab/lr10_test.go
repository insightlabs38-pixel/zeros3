package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type lr10Event struct {
	name   string
	size   int64
	step   time.Duration
	peek   bool
	action uint8
}
type lr10Receipt struct {
	agenda                             time.Time
	found, started, whole              bool
	oldest                             time.Time
	scopes                             [32]byte
	pending                            int
	running                            bool
	slices, converged, fails, overflow uint64
	debt                               int64
}

func lr10Events(t *testing.T, which string) []lr10Event {
	t.Helper()
	var names []string
	var lens []int64
	if which == "hot" || which == "wide" || which == "overflow" || which == "note-heavy" {
		n := 16
		switch which {
		case "wide":
			n = 896
		case "overflow":
			n = 1450
		case "note-heavy":
			n = 512
		}
		for i := 0; i < 14000; i++ {
			k := (i*59 + i/n) % n
			names = append(names, "bench\x00scope-"+strconv.Itoa(k)+"/obj-"+strconv.Itoa(i))
			lens = append(lens, int64(1200+(i%31)*2115))
		}
	} else {
		file, e := os.Open(filepath.Join("input", which+".tar.gz"))
		if e != nil {
			t.Fatal(e)
		}
		defer file.Close()
		z, e := gzip.NewReader(file)
		if e != nil {
			t.Fatal(e)
		}
		defer z.Close()
		tr := tar.NewReader(z)
		for len(names) < 12000 {
			h, e := tr.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if h.Typeflag != tar.TypeReg || h.Size <= 0 {
				continue
			}
			_, path, ok := strings.Cut(h.Name, "/")
			if !ok || path == "" {
				continue
			}
			names = append(names, "bench\x00"+path)
			lens = append(lens, h.Size)
		}
	}
	if len(names) < 256 {
		t.Fatal("insufficient fixture", which, len(names))
	}
	base := append([]string(nil), names...)
	sizes := append([]int64(nil), lens...)
	for j := 1; j < 3; j++ {
		for i := range base {
			k := (i + j*97) % len(base)
			names = append(names, base[k])
			lens = append(lens, sizes[k])
		}
	}
	out := make([]lr10Event, len(names))
	for i, key := range names {
		ev := lr10Event{name: key, size: lens[i], step: 20 * time.Microsecond, peek: i%2 == 0}
		if which == "note-heavy" {
			ev.peek = i%64 == 0
		}
		if i%997 == 996 {
			ev.step += 4 * time.Millisecond
		}
		if which == "overflow" {
			ev.step = 3 * time.Microsecond
		}
		if i%127 == 126 {
			ev.action = 1
		}
		if i%127 == 60 {
			ev.action = 2
		} // finish after 61 arrivals during a running slice
		if i == len(names)-1 {
			ev.action = 3
			ev.step += time.Hour
			ev.peek = true
		}
		out[i] = ev
	}
	return out
}

func lr10ScopeSHA(scopes []optScope) [32]byte {
	h := sha256.New()
	var buf [8]byte
	for _, s := range scopes {
		binary.LittleEndian.PutUint32(buf[:4], uint32(len(s.Bucket)))
		binary.LittleEndian.PutUint32(buf[4:], uint32(len(s.Prefix)))
		h.Write(buf[:])
		h.Write([]byte(s.Bucket))
		h.Write([]byte(s.Prefix))
	}
	return [32]byte(h.Sum(nil))
}

// lr10Play calls the native note/take/finish path under a controlled clock.
// Timing runs never allocate receipt snapshots or exercise full optimizer I/O.
func lr10Play(events []lr10Event, mode uint8, inspect bool) ([]lr10Receipt, OptSchedStatus, int) {
	now := time.Unix(1700113000, 0)
	q := newOptSched(OptimizePolicy{}, 4*time.Millisecond, 140*time.Millisecond, 45)
	q.lr10Mode = mode
	q.now = func() time.Time { return now }
	var rows []lr10Receipt
	var current []optScope
	var whole, started bool
	peak := 0
	for i, e := range events {
		now = now.Add(e.step)
		q.note(e.name, e.size)
		select {
		case <-q.poke:
		default:
		}
		r := lr10Receipt{}
		if e.peek {
			q.mu.Lock()
			r.agenda, r.found = q.lr10Due(now)
			q.mu.Unlock()
		}
		if e.action == 2 || e.action == 3 {
			if started {
				outcome := optConverged
				switch {
				case i%23 == 0:
					outcome = optStuck
				case i%17 == 0:
					outcome = optFailed
				case i%11 == 0:
					outcome = optDeferred
				}
				if e.action == 3 {
					outcome = optConverged
				}
				q.finish(current, whole, outcome, 80*time.Microsecond, &OptSliceReport{})
				started = false
			}
		}
		if e.action == 1 || e.action == 3 {
			current, whole, r.oldest, started = q.take()
			if inspect && started {
				r.scopes = lr10ScopeSHA(current)
			}
			r.started, r.whole = started, whole
			if e.action == 3 && started {
				q.finish(current, whole, optConverged, 40*time.Microsecond, &OptSliceReport{})
			}
		}
		peak = max(peak, len(q.fams))
		if inspect {
			r.pending, r.running, r.slices, r.converged, r.fails, r.overflow = len(q.fams), q.running, q.st.Slices, q.st.Converged, q.st.Failures, q.st.Overflows
			if e.peek || e.action != 0 {
				r.debt = q.status().PendingBytes
			}
			rows = append(rows, r)
		}
	}
	return rows, q.status(), peak
}

func lr10Compare(t *testing.T, events []lr10Event, mode uint8) (int, OptSchedStatus, int) {
	t.Helper()
	a, sa, peak := lr10Play(events, 0, true)
	b, sb, otherPeak := lr10Play(events, mode, true)
	if sa.PendingFams != sb.PendingFams || sa.PendingWhole != sb.PendingWhole || sa.PendingBytes != sb.PendingBytes || sa.Failures != sb.Failures || sa.Slices != sb.Slices || peak != otherPeak {
		t.Fatal("terminal queue state diverged", mode, sa, sb)
	}
	now := time.Unix(1700113000, 0)
	early := 0
	for i := range a {
		x, y := a[i], b[i]
		now = now.Add(events[i].step)
		if x.agenda != y.agenda {
			if mode != 3 || !y.agenda.Before(x.agenda) || !y.agenda.After(now) || x.found != y.found {
				t.Fatal("peek changed deadline", mode, i, x.agenda, y.agenda, x.found, y.found)
			}
			early++
			y.agenda = x.agenda
		}
		if x != y {
			t.Fatal("exact scope or debt diverged", mode, i, x, y)
		}
	}
	return early, sb, peak
}

func TestLR10Boundary(t *testing.T) {
	for m := uint8(0); m < 4; m++ {
		now := time.Time{}
		q := newOptSched(OptimizePolicy{}, 0, 0, 0)
		q.now = func() time.Time { return now }
		q.lr10Mode = m
		if _, ok := q.lr10Due(now); ok {
			t.Fatal("empty")
		}
		q.note("a\x00b/file", 7)
		if at, ok := q.lr10Due(now); !ok || !at.IsZero() {
			t.Fatal("zero is an exact valid deadline", m, at, ok)
		}
		if sc, _, _, ok := q.take(); !ok || len(sc) != 1 {
			t.Fatal("one scope not due", m, sc)
		}
	}
}

func TestLR10Study(t *testing.T) {
	names := []string{"dev-2", "go-1", "kube-1", "python-1", "wide", "hot", "overflow", "note-heavy"}
	reps := 7
	if os.Getenv("LR10_SCREEN") == "1" {
		names = []string{"dev-2", "hot"}
		reps = 2
	}
	for _, name := range names {
		v := lr10Events(t, name)
		for m := uint8(1); m < 4; m++ {
			early, s, p := lr10Compare(t, v, m)
			fmt.Printf("EXACT,%s,%d,%d,%d,%d,%d,%d,%d,%d\n", name, m, len(v), early, s.Slices, s.Failures, s.Overflows, s.PendingBytes, p)
		}
		var zeros []uint64
		for m := uint8(0); m < 4; m++ {
			_, r, _ := lr10Play(v, m, false)
			zeros = append(zeros, r.Slices)
		}
		if len(slices.Compact(zeros)) != 1 {
			t.Fatal("warmups not equal")
		}
		for rep := 0; rep < reps; rep++ {
			for m := 0; m < 4; m++ {
				arm := uint8((m + rep) % 4)
				start := time.Now()
				_, r, p := lr10Play(v, arm, false)
				fmt.Printf("LR10,%s,%d,%d,%d,%d,%d,%d,%d\n", name, rep, arm, len(v), time.Since(start).Nanoseconds(), r.Slices, r.Overflows, p)
			}
		}
	}
}

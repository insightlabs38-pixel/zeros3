// barrier: out-of-engine control for the small-PUT durability barrier pair.
// Each commit appends a segment record (-rec bytes) and a journal frame
// (-frame bytes) and makes both durable in one of several disciplines; the
// guest block layer (/proc/diskstats) and wall latency are measured around the
// loop. Setup (pre-zero) cost is reported separately so it can be charged.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type disk struct{ Writes, SectorsW, Flushes, WriteMS, FlushMS int64 }

func readDisk(dev string) disk {
	b, _ := os.ReadFile("/proc/diskstats")
	for _, ln := range strings.Split(string(b), "\n") {
		f := strings.Fields(ln)
		if len(f) >= 20 && f[2] == dev {
			n := func(i int) int64 { v, _ := strconv.ParseInt(f[i], 10, 64); return v }
			return disk{n(7), n(9), n(18), n(10), n(19)}
		}
	}
	return disk{}
}

func (a disk) sub(b disk) disk {
	return disk{a.Writes - b.Writes, a.SectorsW - b.SectorsW, a.Flushes - b.Flushes, a.WriteMS - b.WriteMS, a.FlushMS - b.FlushMS}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func syncfs(dir string) {
	f, err := os.Open(dir)
	must(err)
	_, _, e := syscall.Syscall(306 /* SYS_SYNCFS amd64 */, f.Fd(), 0, 0)
	if e != 0 {
		must(e)
	}
	f.Close()
}

func prezero(f *os.File, n int64) {
	z := make([]byte, 1<<20)
	for off := int64(0); off < n; off += int64(len(z)) {
		_, err := f.WriteAt(z, off)
		must(err)
	}
	must(f.Sync())
}

func main() {
	dir := flag.String("dir", "/home/user/runs/barrier", "scratch dir (same fs as store)")
	dev := flag.String("dev", "vda", "block device name in /proc/diskstats")
	mode := flag.String("mode", "cur", "cur|fdatasync|keep|keepseg|keep-fdatasync|falloc|prezero|prezero-srf|combined|combined-prezero")
	n := flag.Int("n", 2000, "commits")
	rec := flag.Int("rec", 1450, "segment record bytes per commit")
	frame := flag.Int("frame", 132, "journal frame bytes per commit")
	batch := flag.Int("batch", 1, "records per barrier (group commit size)")
	label := flag.String("label", "", "label")
	flag.Parse()
	must(os.MkdirAll(*dir, 0o755))
	w := filepath.Join(*dir, *mode)
	os.RemoveAll(w)
	must(os.MkdirAll(w, 0o755))
	segp, jp, ackp := filepath.Join(w, "seg"), filepath.Join(w, "journal.log"), filepath.Join(w, "journal.ack")
	open := func(p string) *os.File {
		f, err := os.OpenFile(p, os.O_RDWR|os.O_CREATE, 0o644)
		must(err)
		return f
	}
	seg, jl, ack := open(segp), open(jp), open(ackp)
	commits := *n / *batch
	segCap := int64(*rec**n) + 1<<20
	jCap := int64(*frame**n) + 1<<20
	if *mode == "combined" || *mode == "combined-prezero" {
		segCap += jCap
	}
	syncfs(*dir)
	d0 := readDisk(*dev)
	t0 := time.Now()
	switch *mode {
	case "prezero", "prezero-srf":
		prezero(seg, segCap)
		prezero(jl, jCap)
	case "combined-prezero":
		prezero(seg, segCap)
	case "keep", "keep-fdatasync", "keepseg":
		must(syscall.Fallocate(int(seg.Fd()), 1 /* FALLOC_FL_KEEP_SIZE */, 0, segCap))
		if *mode != "keepseg" {
			must(syscall.Fallocate(int(jl.Fd()), 1, 0, jCap))
		}
		must(seg.Sync())
		must(jl.Sync())
	case "segfa":
		must(syscall.Fallocate(int(seg.Fd()), 0, 0, segCap))
		must(seg.Sync())
	case "segpz", "segpz-srf":
		prezero(seg, segCap)
	case "falloc":
		must(syscall.Fallocate(int(seg.Fd()), 0, 0, segCap))
		must(syscall.Fallocate(int(jl.Fd()), 0, 0, jCap))
		must(seg.Sync())
		must(jl.Sync())
	}
	must(syscall.Fsync(int(mustOpenDir(w).Fd())))
	setupWall := time.Since(t0)
	syncfs(*dir)
	d1 := readDisk(*dev)
	recb := bytes.Repeat([]byte{0xA5}, *rec**batch)
	frb := bytes.Repeat([]byte{0x5A}, *frame**batch)
	ackb := make([]byte, 512)
	var soff, joff int64
	lat := make([]float64, 0, commits)
	tl := time.Now()
	for i := 0; i < commits; i++ {
		ts := time.Now()
		switch *mode {
		case "combined", "combined-prezero":
			buf := append(append([]byte{}, recb...), frb...)
			_, err := seg.WriteAt(buf, soff)
			must(err)
			soff += int64(len(buf))
			if *mode == "combined" {
				must(seg.Sync())
			} else {
				must(syscall.Fdatasync(int(seg.Fd())))
			}
		default:
			_, err := seg.WriteAt(recb, soff)
			must(err)
			switch *mode {
			case "cur", "keep", "keepseg":
				must(seg.Sync())
			case "prezero-srf", "segpz-srf":
				if _, _, e := syscall.Syscall6(syscall.SYS_SYNC_FILE_RANGE, seg.Fd(), uintptr(soff), uintptr(len(recb)), 1|2|4, 0, 0); e != 0 {
					must(e)
				}
			default:
				must(syscall.Fdatasync(int(seg.Fd())))
			}
			soff += int64(len(recb))
			_, err = jl.WriteAt(frb, joff)
			must(err)
			joff += int64(len(frb))
			if *mode == "cur" || *mode == "keep" || *mode == "keepseg" || strings.HasPrefix(*mode, "seg") {
				must(jl.Sync())
			} else {
				must(syscall.Fdatasync(int(jl.Fd())))
			}
		}
		_, err := ack.WriteAt(ackb, int64(i%8)*512)
		must(err)
		lat = append(lat, float64(time.Since(ts).Microseconds())/1000)
	}
	loopWall := time.Since(tl)
	d2 := readDisk(*dev)
	syncfs(*dir)
	d3 := readDisk(*dev)
	sort.Float64s(lat)
	q := func(p float64) float64 { return lat[int(p*float64(len(lat)-1))] }
	loop, drain, setup := d2.sub(d1), d3.sub(d2), d1.sub(d0)
	out := map[string]any{
		"tool": "barrier", "label": *label, "mode": *mode, "commits": commits, "batch": *batch, "rec": *rec, "frame": *frame,
		"setup": setup, "setup_wall_s": setupWall.Seconds(), "loop": loop, "drain": drain, "loop_wall_s": loopWall.Seconds(),
		"per_commit": map[string]float64{
			"blk_writes": float64(loop.Writes) / float64(commits), "blk_bytes": float64(loop.SectorsW*512) / float64(commits),
			"flushes": float64(loop.Flushes) / float64(commits), "drain_bytes": float64(drain.SectorsW*512) / float64(commits),
			"setup_bytes": float64(setup.SectorsW*512) / float64(commits),
		},
		"lat_ms": map[string]float64{"p50": q(.5), "p99": q(.99), "mean": loopWall.Seconds() * 1000 / float64(commits)},
	}
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
	os.RemoveAll(w)
}

func mustOpenDir(p string) *os.File {
	f, err := os.Open(p)
	must(err)
	return f
}

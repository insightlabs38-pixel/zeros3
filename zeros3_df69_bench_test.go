package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"testing"
)

// go test -run TestDF69Build -v  with ZEROS3_DF69_STORE=dir ZEROS3_DF69_N=n
func TestDF69Build(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF69_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF69_STORE")
	}
	n, _ := strconv.Atoi(os.Getenv("ZEROS3_DF69_N"))
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	body := make([]byte, 200)
	for i := 0; i < n; i++ {
		copy(body, fmt.Sprintf("v%d", i))
		_, err := s.PutObject("b", fmt.Sprintf("dir%03d/key-%08d", i%97, i%(n/2+1)), body, "text/plain", map[string]string{"a": "b"})
		mustOK(t, err)
		if i%10 == 9 {
			_ = s.DeleteObject("b", fmt.Sprintf("dir%03d/key-%08d", (i-3)%97, (i-3)%(n/2+1)))
		}
	}
	mustOK(t, s.Close())
}

func BenchmarkDF69Open(b *testing.B) {
	dir := os.Getenv("ZEROS3_DF69_STORE")
	if dir == "" {
		b.Skip()
	}
	for _, mode := range []bool{false, true} {
		b.Run(fmt.Sprintf("ckpt=%v", mode), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				s, err := openStore(dir, false, mode)
				if err != nil {
					b.Fatal(err)
				}
				s.Close()
			}
		})
	}
}

// BenchmarkDF69Replay isolates journal scan + apply from the rest of open.
func BenchmarkDF69Replay(b *testing.B) {
	dir := os.Getenv("ZEROS3_DF69_STORE")
	if dir == "" {
		b.Skip()
	}
	data, err := os.ReadFile(dir + "/journal/visibility.log")
	if err != nil {
		b.Fatal(err)
	}
	format, err := loadOrInitFormat(dir, dir+"/FORMAT.json")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	frames := 0
	for range b.N {
		s := &Store{root: dir, format: format, buckets: map[string]*bucketEntry{}, uploads: map[string]*multipartUpload{}}
		s.ns.init()
		s.ns.startBulk()
		s.replayIn = &strIntern{m: map[string]string{}}
		sc, aerr, err := scanJournalRange(bytes.NewReader(data), 0, int64(len(data)), 0, false, s.applyRecord)
		if err != nil || aerr != nil || sc.Damage != nil {
			b.Fatal(err, aerr, sc.Damage)
		}
		s.replayIn = nil
		s.ns.endBulk()
		frames = sc.Frames
	}
	b.ReportMetric(float64(frames)*float64(b.N)/b.Elapsed().Seconds(), "frames/s")
}

// TestDF69OpenRetained reports the live heap held by one open store.
func TestDF69OpenRetained(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF69_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF69_STORE")
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	s, err := openStore(dir, false, false)
	mustOK(t, err)
	runtime.GC()
	runtime.ReadMemStats(&after)
	t.Logf("retained %d bytes %d objects", after.HeapAlloc-before.HeapAlloc, after.HeapObjects-before.HeapObjects)
	runtime.KeepAlive(s)
	s.Close()
}

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func ma2744Digest(i int) [32]byte {
	var a [8]byte
	binary.LittleEndian.PutUint64(a[:], uint64(i))
	return sha256.Sum256(a[:])
}

func ma2744Records(t *testing.T, n, g int) ([][]byte, map[[32]byte][]byte) {
	t.Helper()
	f := make([][]byte, 0, n)
	expect := map[[32]byte][]byte{}
	for i := 0; i < n; i++ {
		z := 1 + (i*11)%64
		if g == 0 && i == 17 {
			z = 1604
		} // one legal frame larger than the 48 KiB group
		ps := make([]authPiece, z)
		for j := range ps {
			ps[j] = authPiece{SHA: ma2744Digest(400000 + i*9901 + j), Len: int64(4096)}
		}
		digest := ma2744Digest(i)
		r := &authRecord{SHA: digest, Size: int64(z) * 4096, Gen: 1, Form: authFormPin, Pieces: ps}
		data, e := r.marshal()
		mustOK(t, e)
		f = append(f, agFrame(agRecordFrame, data))
		expect[r.SHA] = data
	}
	for i := 2; i < n; i += 17 {
		k := ma2744Digest(i)
		f = append(f, agTomb(k, 2))
		delete(expect, k)
	}
	return f, expect
}

func TestMA2744NativeGroupedAppend(t *testing.T) {
	g, e := strconv.Atoi(os.Getenv("MA2744_SHAPE"))
	if e != nil {
		t.Skip("native paired fixture only")
	}
	var n int
	switch g {
	case 0:
		n = 384
		b9Grouped(t, 48<<10)
	case 1:
		n = 2304
		b9Grouped(t, 256<<10)
	default:
		t.Fatal("wrong shape", g)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	f, expect := ma2744Records(t, n, g)
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	startCPU, start := df72CPU(), time.Now()
	s.auth.pubMu.Lock()
	e = s.agAppend(f, nil)
	s.auth.pubMu.Unlock()
	wall, cpu := time.Since(start), df72CPU()-startCPU
	runtime.ReadMemStats(&b)
	mustOK(t, e)
	mustOK(t, s.Close())
	files, e := os.ReadDir(filepath.Join(dir, "bodies", agDirName))
	mustOK(t, e)
	h := sha256.New()
	total := 0
	count := 0
	for _, p := range files {
		if p.IsDir() {
			continue
		}
		d, e := os.ReadFile(filepath.Join(dir, "bodies", agDirName, p.Name()))
		mustOK(t, e)
		if len(d) < agHeaderLen || string(d[:4]) != agMagic {
			continue
		}
		io.WriteString(h, p.Name())
		h.Write(d)
		total += len(d)
		count++
	}
	if count < 4 {
		t.Fatal("fixture did not roll groups", count)
	}
	after, e := OpenStore(dir)
	mustOK(t, e)
	defer after.Close()
	for i := 0; i < n; i++ {
		k := ma2744Digest(i)
		want, ok := expect[k]
		d, known, e := after.agLoadRecord(k)
		mustOK(t, e)
		if !known || ok != (d != nil) || (ok && !bytes.Equal(want, d)) {
			t.Fatal("record or tomb not exact", i, known, e)
		}
	}
	t.Logf("MA2744 shape=%d arm=%s pair=%s elapsed_ns=%d cpu_ns=%d alloc=%d groups=%d files_bytes=%d live=%d sha256=%x",
		g, os.Getenv("MA2744_ARM"), os.Getenv("MA2744_PAIR"), wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, count, total, len(expect), h.Sum(nil))
}

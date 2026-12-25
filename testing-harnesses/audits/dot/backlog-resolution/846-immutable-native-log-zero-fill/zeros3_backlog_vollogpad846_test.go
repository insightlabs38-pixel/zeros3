package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu846() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func oldAppend846(l *volLog, rec []byte, off int64) error {
	binary.LittleEndian.PutUint32(rec[4:], crc32.Update(l.seed, castagnoliTable, rec[8:]))
	if _, e := l.f.WriteAt(rec, off); e != nil {
		return e
	}
	if end := off + int64(len(rec)); end > l.room {
		if _, e := l.f.WriteAt(make([]byte, volLogStep), end); e != nil {
			return e
		}
		l.room = end + volLogStep
	}
	fireTestHook(hookVolumeLogWritten)
	if e := syscall.Fdatasync(int(l.f.Fd())); e != nil {
		return e
	}
	fireTestHook(hookVolumeLogSynced)
	return nil
}
func TestBacklogVolLogPad846(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_846_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 4<<20 {
		t.Fatal(e)
	}
	for _, arm := range [][2]int{{4096, 16}, {4096, 512}, {65536, 128}, {65536, 512}} {
		geom, count := arm[0], arm[1]
		t.Run(fmt.Sprint(arm), func(t *testing.T) {
			dir := t.TempDir()
			baseDir := filepath.Join(dir, "base")
			s, e := OpenStore(baseDir)
			if e != nil {
				t.Fatal(e)
			}
			base, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: geom})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			producerDir := filepath.Join(dir, "producer")
			if e = os.CopyFS(producerDir, os.DirFS(baseDir)); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(producerDir)
			if e != nil {
				t.Fatal(e)
			}
			d, e := s.VolumeOpenSession(base.Volume, base.Gen, [16]byte{84})
			if e != nil {
				t.Fatal(e)
			}
			expected := make([]byte, 4<<20)
			for i := 0; i < count; i++ {
				start := (i * 7919) % (len(raw) - geom)
				data := raw[start : start+geom]
				off := (i % 16) * geom
				copy(expected[off:off+geom], data)
				if n, e := d.WriteAt(data, int64(off)); e != nil || n != geom {
					t.Fatal(n, e)
				}
				if e = d.Flush(); e != nil {
					t.Fatal(e)
				}
			}
			h, info, e := s.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, nil)
			if e != nil || h == nil || info.Records != count {
				t.Fatal("native actual log", e, info)
			}
			original, e := os.ReadFile(s.volLogPath(base.Volume, base.Gen))
			if e != nil {
				t.Fatal(e)
			}
			header, n, seed, e := parseVolLogHead(original, base.Volume, base.geo)
			if e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(header.encode(base.Volume, base.geo), original[:n]) {
				t.Fatal("native header exact")
			}
			var records [][]byte
			for pos := n; len(records) < count; {
				_, k, ok := parseVolLogRec(original[pos:], seed, base.geo)
				if !ok {
					t.Fatal("native record", pos)
				}
				records = append(records, bytes.Clone(original[pos:pos+k]))
				pos += k
			}
			target, _, e := d.Publish()
			if e != nil {
				t.Fatal(e)
			}
			if e = d.Close(); e != nil {
				t.Fatal(e)
			}
			got, _, e := s.VolumeDigest(target.Volume, target.Gen)
			if e != nil || got != sha256.Sum256(expected) {
				t.Fatal("native source full digest", e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					dst := filepath.Join(dir, fmt.Sprintf("dest-%d-%d", rep, mode))
					if e = os.CopyFS(dst, os.DirFS(baseDir)); e != nil {
						t.Fatal(e)
					}
					s, e := OpenStore(dst)
					if e != nil {
						t.Fatal(e)
					}
					l, e := s.volLogCreate(base.Volume, base.geo, header)
					if e != nil {
						t.Fatal(e)
					}
					if l.seed != seed || l.size != int64(n) {
						t.Fatal("native seed/size")
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cpu := cpu846()
					grows := 0
					pos := int64(n)
					for _, rec := range records {
						oldRoom := l.room
						if mode == 0 {
							e = oldAppend846(l, rec, pos)
						} else {
							e = l.append(rec, pos)
						}
						if e != nil {
							t.Fatal(e)
						}
						if l.room != oldRoom {
							grows++
						}
						pos += int64(len(rec))
					}
					wall := time.Since(start)
					cpu = cpu846() - cpu
					runtime.ReadMemStats(&b)
					l.close()
					actual, e := os.ReadFile(s.volLogPath(base.Volume, base.Gen))
					if e != nil || !bytes.Equal(actual, original) {
						t.Fatal("exact complete native file incl reserve", e, len(actual), len(original))
					}
					x, y, e := s.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, nil)
					if e != nil || y != info || !reflect.DeepEqual(x, h) {
						t.Fatal("exact native scan", e, y)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dst)
					if e != nil {
						t.Fatal(e)
					}
					w, e := s.VolumeOpenWriter(base.Volume, base.Gen)
					if e != nil {
						t.Fatal("native log recovery", e)
					}
					r, e := w.Commit()
					if e != nil {
						t.Fatal(e)
					}
					w.Close()
					value, rr, e := s.VolumeDigest(r.Volume, r.Gen)
					if e != nil || value != sha256.Sum256(expected) || rr.Gen != target.Gen {
						t.Fatal("exact recovered volume", e)
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					if e = os.RemoveAll(dst); e != nil {
						t.Fatal(e)
					}
					t.Logf("pad846 geom=%d records=%d rep=%d mode=%d grows=%d bytes=%d alloc=%d cpu=%s wall=%s", geom, count, rep, mode, grows, len(actual), b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}

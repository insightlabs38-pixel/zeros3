package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type lr115WriteJob struct {
	path string
	data []byte
}
type lr115WriteLanes struct {
	dir, tmp string
	width    int
	adaptive bool
	probes   int
	slow     int
	delay    time.Duration
	jobs     []lr115WriteJob
	write    func(tmp, dest string, data []byte) error
}

func (l *lr115WriteLanes) add(path string, b []byte) error {
	if l.adaptive && l.probes < 3 {
		l.probes++
		l.width = 1
		at := time.Now()
		l.jobs = append(l.jobs, lr115WriteJob{path, b})
		e := l.flush()
		if time.Since(at) >= 250*time.Microsecond {
			l.slow++
		}
		if l.probes == 3 && l.slow == 3 {
			l.width = 4
		}
		return e
	}

	l.jobs = append(l.jobs, lr115WriteJob{path, b})
	if len(l.jobs) >= l.width {
		return l.flush()
	}
	return nil
}
func (l *lr115WriteLanes) flush() error {
	if len(l.jobs) == 0 {
		return nil
	}
	w := l.write
	if w == nil {
		w = writeFileDurable
	}
	fn := func(j lr115WriteJob) error {
		if l.delay != 0 {
			time.Sleep(l.delay)
		}
		return w(l.tmp, j.path, j.data)
	}
	if l.width == 1 {
		e := fn(l.jobs[0])
		l.jobs = nil
		return e
	}
	var wg sync.WaitGroup
	ee := make([]error, len(l.jobs))
	for i, j := range l.jobs {
		wg.Go(func() { ee[i] = fn(j) })
	}
	wg.Wait()
	l.jobs = nil
	for _, e := range ee {
		if e != nil {
			return e
		}
	}
	return nil
}
func lr115ColdDesc(rows int) snapshotDescriptorV1 {
	d := snapshotDescriptorV1{SnapshotID: newUUIDv7(), SourceBucket: "paged", SnapshotFormatVersion: snapshotFormatVersion, Entries: make([]snapshotEntryV1, 0, rows)}
	for i := range rows {
		key := fmt.Sprintf("diary/%05d/segment-%04x", i, i%521)
		hash := sha256.Sum256([]byte(key))
		d.Entries = append(d.Entries, snapshotEntryV1{Key: key})
		x := &d.Entries[len(d.Entries)-1]
		x.ManifestUUID = "06600000-0000-7000-8000-" + hex.EncodeToString(hash[:6])
		x.ManifestSHA256 = hex.EncodeToString(hash[:])
		x.Size = int64(i + 1)
		x.ContentType = "text/plain"
		x.ETag = hex.EncodeToString(hash[:16])
	}
	return d
}
func TestLR115ColdDurabilityParallel(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	d := lr115ColdDesc(8192)
	legacy, e := encodeSnapshotDescriptor(d)
	if e != nil {
		t.Fatal(e)
	}
	digest := sha256.Sum256(legacy)
	dir := filepath.Join(s.root, snapshotPagesDir)
	var want []byte
	for _, delay := range []time.Duration{0, 300 * time.Microsecond} {
		for rep := range 5 {
			widths := []int{1, 2, 4, 8}
			for step := range widths {
				width := widths[(rep+step)%len(widths)]
				rotated, e := os.MkdirTemp(s.root, "fresh-pages-")
				if e != nil {
					t.Fatal(e)
				}
				l := lr115WriteLanes{dir: rotated, tmp: filepath.Join(s.root, "tmp"), width: width, delay: delay}
				var c lr115PageCounts
				at := time.Now()
				got, e := s.lr115BuildPages(d, nil, legacy, digest, nil, &c, &l)
				nanos := time.Since(at).Nanoseconds()
				if e != nil || c.visits != c.new || c.hits != 0 || len(l.jobs) != 0 {
					t.Fatal(e, c)
				}
				if want == nil {
					want = got
				} else if !bytes.Equal(got, want) {
					t.Fatal("index bytes differ", width)
				}
				idx, e := decodeSnapshotPageIndex(got)
				if e != nil {
					t.Fatal(e)
				}
				rows, pages, e := walkMetadataTree(idx.root, func(sum [32]byte) ([]byte, error) {
					return os.ReadFile(filepath.Join(rotated, hex.EncodeToString(sum[:])))
				}, func(_ []byte, _ *objectEntry) error { return nil })
				if e != nil || int(rows) != len(d.Entries) || pages != c.new {
					t.Fatal(rows, pages, e, c)
				}
				fmt.Printf("LR115COLD %d %d %d %d %d %d\n", delay.Nanoseconds(), rep, width, c.new, c.writeBytes, nanos)
				if e = os.RemoveAll(rotated); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	var c lr115PageCounts
	expected := errors.New("test page sync failure")
	l := lr115WriteLanes{dir: dir, tmp: filepath.Join(s.root, "tmp"), width: 4, write: func(_, _ string, _ []byte) error { return expected }}
	if got, e := s.lr115BuildPages(d, nil, legacy, digest, nil, &c, &l); got != nil || !errors.Is(e, expected) || len(l.jobs) != 0 {
		t.Fatal("unexpected result on failed write", len(got), e)
	}
}

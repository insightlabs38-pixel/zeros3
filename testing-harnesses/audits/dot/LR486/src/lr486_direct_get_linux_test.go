package main

import (
	"bytes"
	"fmt"
	"slices"
	"syscall"
	"testing"
	"time"
)

func lr486ReadAligned(f int, buffer []byte, start, target int64) (int, error) {
	n := int((target - start + 4095) &^ 4095)
	if n > len(buffer) {
		return 0, fmt.Errorf("direct read request exceeds scratch")
	}
	for {
		k, e := syscall.Pread(f, buffer[:n], start)
		if e == syscall.EINTR {
			continue
		}
		if e == nil && int64(k) < target-start {
			return k, fmt.Errorf("short aligned read")
		}
		return k, e
	}
}

func lr486Point(s *Store, fds []int, buf []byte, key string, want []byte) (int, int64, bool, error) {
	st := s.packSnap()
	x, e := s.lookupObject("b", key)
	if e != nil {
		return 0, 0, false, e
	}
	loc, ok := st.lookup(x.manifestSHA256)
	if !ok {
		return 0, 0, false, fmt.Errorf("unpacked manifest")
	}
	me := st.locEntry(x.manifestSHA256, loc)
	lo := int64(me.off) - me.recHdr()
	start := lo &^ 4095
	stop := int64(me.off) + int64(me.stored)
	got, e := lr486ReadAligned(fds[loc.pack], buf, start, stop)
	if e != nil {
		return 0, 0, false, e
	}
	stored := buf[lo-start : stop-start]
	if !packRecordHeaderOK(stored, me) {
		return 0, 0, false, fmt.Errorf("manifest header")
	}
	m, e := decodePackPayloadD(me.codec, stored[me.recHdr():], me.logical, me.sha, nil, st.dictFor(loc.pack), false)
	if e != nil {
		return 0, 0, false, e
	}
	man, _, e := decodeBinaryManifestCore(m, true, false)
	if e != nil {
		return 0, 0, false, e
	}
	if len(man.Chunks) != 1 {
		return 0, 0, false, fmt.Errorf("fixture must be single-chunk")
	}
	body, ok := hexDigest(man.Chunks[0].SHA256)
	if !ok {
		return 0, 0, false, fmt.Errorf("body digest")
	}
	bl, ok := st.lookup(body)
	if !ok {
		return 0, 0, false, fmt.Errorf("unpacked body")
	}
	be := st.locEntry(body, bl)
	bodyFrom := int64(be.off) - be.recHdr()
	bodyTo := int64(be.off) + int64(be.stored)
	hits := bl.pack == loc.pack && bodyFrom >= start && bodyTo <= start+int64(got)
	reads, total := 1, int64(got)
	if !hits {
		start = bodyFrom &^ 4095
		k, e := lr486ReadAligned(fds[bl.pack], buf, start, bodyTo)
		if e != nil {
			return 0, 0, false, e
		}
		reads++
		total += int64(k)
	}
	stored = buf[bodyFrom-start : bodyTo-start]
	if !packRecordHeaderOK(stored, be) {
		return 0, 0, false, fmt.Errorf("body header")
	}
	data, e := decodePackPayloadD(be.codec, stored[be.recHdr():], be.logical, be.sha, nil, st.dictFor(bl.pack), false)
	if e != nil {
		return 0, 0, false, e
	}
	if !bytes.Equal(data, want) {
		return 0, 0, false, fmt.Errorf("exact bytes differed")
	}
	return reads, total, hits, nil
}

func TestLR486DirectPoint(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "1")
	const n = 2400
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	raw := make([][]byte, n)
	names := make([]string, n)
	for i := range n {
		names[i] = fmt.Sprintf("tenant-%d/item-%06d", i%4, i/4)
		width := 1024
		if i%3 == 0 {
			width = 4096
		}
		raw[i] = df72Text(30000+i, width)
		_, e = s.PutObject("b", names[i], raw[i], "text/plain", map[string]string{"note": "direct point coaccess holdout"})
		mustOK(t, e)
		if (i+1)%800 == 0 {
			s.sealSegments()
		}
	}
	mustOK(t, s.Close())
	var opened [3]*Store
	var fds [3][]int
	mem, e := syscall.Mmap(-1, 0, 128<<10, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	mustOK(t, e)
	defer syscall.Munmap(mem)
	defer lr473ClusterMetadata.Store(false)
	defer lr484Tile.Store(0)
	defer lr485ByteTiles.Store(false)
	for mode := range 3 {
		dir := t.TempDir()
		copyTreeT(t, root, dir)
		lr473ClusterMetadata.Store(mode > 0)
		if mode == 2 {
			lr484Tile.Store(4)
			lr485ByteTiles.Store(true)
		}
		r, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, Compress: true})
		lr484Tile.Store(0)
		lr485ByteTiles.Store(false)
		mustOK(t, e)
		if r.PacksWritten == 0 {
			t.Fatal("writer not used")
		}
		s, e := OpenStore(dir)
		mustOK(t, e)
		defer s.Close()
		v, e := s.Verify(true)
		mustOK(t, e)
		if !v.OK() {
			t.Fatal("verification")
		}
		opened[mode] = s
		for _, p := range s.packSnap().packs {
			f, e := syscall.Open(p.path, syscall.O_RDONLY|syscall.O_DIRECT, 0)
			mustOK(t, e)
			defer syscall.Close(f)
			fds[mode] = append(fds[mode], f)
		}
		// Exercise filesystem alignment and warm dictionary lookups separately.
		_, _, _, e = lr486Point(s, fds[mode], mem, names[0], raw[0])
		mustOK(t, e)
	}
	for pair := range 7 {
		for slot := range 3 {
			mode := (pair + slot) % 3
			s := opened[mode]
			count, total, hits := 0, int64(0), 0
			var times [96]time.Duration
			for j := range times {
				i := 3 * ((j*47 + pair*11) % (n / 3))
				start := time.Now()
				nr, nb, hit, e := lr486Point(s, fds[mode], mem, names[i], raw[i])
				times[j] = time.Since(start)
				mustOK(t, e)
				count += nr
				total += nb
				if hit {
					hits++
				}
			}
			slices.Sort(times[:])
			t.Logf("LR486 mode=%d pair=%d direct_calls=%d direct_bytes=%d reused_first_read=%d p50=%d p95=%d", mode, pair, count, total, hits, times[48].Nanoseconds(), times[91].Nanoseconds())
		}
	}
}

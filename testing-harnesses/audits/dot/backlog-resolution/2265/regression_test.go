package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type meterPack2265 struct {
	f           *os.File
	read, calls int64
}

func (m *meterPack2265) ReadAt(b []byte, off int64) (int, error) {
	n, e := m.f.ReadAt(b, off)
	m.read += int64(n)
	m.calls++
	return n, e
}

type pinPack2265 struct {
	m                   *meterPack2265
	size, cap, retained int64
	pin                 bool
	pages               map[int64][]byte
}

func (p *pinPack2265) ReadAt(dst []byte, off int64) (int, error) {
	if off < 0 || off >= p.size {
		return 0, io.EOF
	}
	want := int64(len(dst))
	limit := min(p.size, off+want)
	var n int64
	for off+n < limit {
		at := off + n
		page := at / (64 << 10) * (64 << 10)
		end := min(p.size, page+64<<10)
		if b := p.pages[page]; b != nil {
			k := min(limit-at, end-at)
			copy(dst[n:n+k], b[at-page:at-page+k])
			n += k
			continue
		}
		if p.pin && end-page <= p.cap-p.retained {
			b := make([]byte, end-page)
			got, e := p.m.ReadAt(b, page)
			if e != nil || int64(got) != end-page {
				return int(n), io.ErrUnexpectedEOF
			}
			p.pages[page] = b
			p.retained += end - page
			continue
		}
		// Directly read the largest run not interrupted by a retained page.
		until := limit
		for q := end; q < until; q += 64 << 10 {
			if p.pages[q] != nil {
				until = q
				break
			}
		}
		got, e := p.m.ReadAt(dst[n:n+until-at], at)
		n += int64(got)
		if e != nil {
			return int(n), e
		}
		if int64(got) != until-at {
			return int(n), io.ErrUnexpectedEOF
		}
	}
	if n < want {
		return int(n), io.EOF
	}
	return int(n), nil
}
func TestBacklogSharedMaintenanceReads2265(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, x := range []struct{ name, path string }{{"source", "/tmp/zs-base227/zeros3.go"}, {"elf", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go"}, {"package", "/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz"}} {
		t.Run(x.name, func(t *testing.T) {
			body, e := os.ReadFile(x.path)
			must(e)
			if len(body) > 12<<20 {
				body = body[:12<<20]
			}
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			must(s.CreateBucket("fixture"))
			_, e = s.PutObject("fixture", "body", body, "", nil)
			must(e)
			s.sealSegments()
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			opt := defaultCompactOptions()
			opt.TargetBytes = 4 << 20
			opt.MinBytes = 32 << 10
			opt.PackSmall = true
			_, e = s.compactLive(rr.liveSet(), opt)
			must(e)
			must(s.Close())
			var name string
			var size int64
			must(filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() || filepath.Ext(path) != ".pack" {
					return nil
				}
				st, e := d.Info()
				if e == nil && st.Size() > size {
					name, size = path, st.Size()
				}
				return e
			}))
			if size < 64<<10 {
				t.Fatal("actual pack geometry", size, name)
			}
			info, entries, e := verifyPackFile(name)
			must(e)
			// Use native layout identity, not pathname assumptions.
			f, e := os.Open(name)
			must(e)
			defer f.Close()
			_, idSum, e := readPackLayout(f, size)
			must(e)
			id := fmt.Sprintf("%x", idSum)
			if len(entries) < 2 {
				t.Fatal("entries")
			}
			full, e := os.ReadFile(name)
			must(e)
			if int64(len(full)) != size {
				t.Fatal("size")
			}
			baseline := &meterPack2265{f: f}
			start := time.Now()
			proof, pe, e := newPackStreamProof(baseline, size, id)
			must(e)
			_, e = io.Copy(proof, io.NewSectionReader(baseline, 0, size))
			must(e)
			if !proof.ok() {
				t.Fatal("native pack proof")
			}
			idx, e := buildRemoteReadIndex(baseline, id, pe, 0)
			must(e)
			var parity bytes.Buffer
			pr, e := encodePackParity(io.NewSectionReader(baseline, 0, size), size, id, entries, &parity)
			must(e)
			if pr.PackSHA256 != fmt.Sprintf("%x", sha256.Sum256(full)) {
				t.Fatal("native parity identity")
			}
			t.Logf("actual %s separate pack=%d entries=%d index=%d side=%d reads=%d calls=%d wall=%v info=%v", x.name, size, len(entries), len(idx), parity.Len(), baseline.read, baseline.calls, time.Since(start), info.size)
			for _, cap := range []int64{0, 256 << 10, 1 << 20, 4 << 20} {
				m := &meterPack2265{f: f}
				cache := &pinPack2265{m: m, size: size, cap: cap, pin: true, pages: map[int64][]byte{}}
				start = time.Now()
				// Stage the index; do not consume/publish it until exact full proof and parity agree.
				p, es, e := newPackStreamProof(cache, size, id)
				must(e)
				si, e := buildRemoteReadIndex(cache, id, es, 0)
				must(e)
				cache.pin = false
				var side bytes.Buffer
				got, e := encodePackParity(io.TeeReader(io.NewSectionReader(cache, 0, size), p), size, id, es, &side)
				must(e)
				if !p.ok() || !bytes.Equal(si, idx) || !bytes.Equal(side.Bytes(), parity.Bytes()) || got != pr {
					t.Fatal("independent task proof mismatch", cap)
				}
				if cache.retained > cap {
					t.Fatal("cache bound")
				}
				t.Logf("actual %s shared cap=%d retained=%d reads=%d calls=%d wall=%v exact 3 receipts", x.name, cap, cache.retained, m.read, m.calls, time.Since(start))
			}
			_, _, e = verifyPackFile(name)
			must(e)
		})
	}
}

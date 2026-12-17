package main

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type chunkPlan4736 struct {
	e        packEntry
	loc      packLoc
	len      int64
	eligible bool
}

func TestMA4736ReuseLocalGroupedRead(t *testing.T) {
	mount := os.Getenv("MA4736_FS")
	if mount == "" {
		t.Fatal("missing ext4 fixture mount")
	}
	dir, e := os.MkdirTemp(mount, "signed-layout-records-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	if e = syscall.Statfs(dir, &fs); e != nil || fs.Type != 0xef53 {
		t.Fatal("not ext4", e)
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	rng := rand.New(rand.NewPCG(73, 4))
	makeRaw := func(n int) []byte {
		v := make([]byte, n)
		for i := range v {
			v[i] = byte(rng.IntN(256))
		}
		return v
	}
	small, mid, wide := makeRaw(4096), makeRaw(3<<20), makeRaw(24<<20)
	inputs := []struct {
		name string
		data []byte
	}{{"small", small}, {"mid", mid}, {"wide", wide}}
	for _, c := range inputs {
		if _, e = s.PutObject("b", c.name, c.data, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	s.sealSegments()
	st := s.packSnap()
	for _, c := range inputs {
		_, m, e := s.headServed("b", c.name)
		if e != nil {
			t.Fatal(e)
		}
		var plan []chunkPlan4736
		for i := 0; i < m.chunkCount(); i++ {
			sum, n := m.sum(i), m.length(i)
			l, ok := st.lookup(sum)
			p := chunkPlan4736{e: packEntry{sha: sum}, len: n}
			if ok && l.codec == packCodecRaw && l.tier == tierHot && !st.packs[l.pack].open && remoteBodyAt(st.packs[l.pack].path) == nil && !s.chunkRetired(sum) {
				p.e = st.locEntry(sum, l)
				p.loc = l
				p.eligible = true
			}
			plan = append(plan, p)
		}
		if len(plan) == 0 {
			t.Fatal("empty fixture")
		}
		wantSHA, wantMD5 := sha256.Sum256(c.data), md5.Sum(c.data)
		var consume func(int) (int, int64)
		consume = func(mode int) (int, int64) {
			group := mode == 1 || mode == 2
			fuse := mode == 2
			const spanCap = 512 << 10
			h := &packHandles{fds: &s.fds, scratch: true}
			defer h.close()
			var span []byte
			sh, mh := sha256.New(), md5.New()
			account := func(p []byte) { sh.Write(p); mh.Write(p) }
			var reads int
			var scanned int64
			one := func(p chunkPlan4736) {
				v, _, e := s.casReadOrVirtualH(p.e.sha, h)
				if e != nil || int64(len(v)) != p.len {
					t.Fatalf("stock record verify: %d %v", len(v), e)
				}
				account(v)
				reads++
				if p.eligible {
					scanned += p.e.recHdr() + int64(p.e.stored)
				}
			}
			for i := 0; i < len(plan); {
				p := plan[i]
				if !group || !p.eligible {
					one(p)
					i++
					continue
				}
				first, last := int64(p.e.off)-p.e.recHdr(), int64(p.e.off)+int64(p.e.stored)
				j := i + 1
				for j < len(plan) {
					q := plan[j]
					end := int64(q.e.off) + int64(q.e.stored)
					if !q.eligible || q.loc.pack != p.loc.pack || int64(q.e.off)-q.e.recHdr() != last || end-first > spanCap {
						break
					}
					last = end
					j++
				}
				if j == i+1 {
					one(p)
					i++
					continue
				}
				if span == nil {
					span = make([]byte, 0, spanCap)
				}
				span = span[:int(last-first)]
				f, e := h.open(st, p.loc.pack)
				if e != nil {
					for _, q := range plan[i:j] {
						one(q)
					}
					i = j
					continue
				}
				_, e = f.ReadAt(span, first)
				reads++
				scanned += last - first
				valid := e == nil
				if valid {
					for _, q := range plan[i:j] {
						hdr := q.e.recHdr()
						off := int64(q.e.off) - first
						if q.len != int64(q.e.stored) || !packRecordHeaderOK(span[off-hdr:off], q.e) || sha256.Sum256(span[off:off+int64(q.e.stored)]) != q.e.sha {
							valid = false
							break
						}
						if fuse {
							account(span[off : off+int64(q.e.stored)])
						}
					}
				}
				if fuse && !valid {
					// No state escapes: restart the whole fixture result
					// on the verified stock path rather than releasing
					// any partially hashed outcome.
					return consume(0)
				}
				if valid && !fuse {
					for _, q := range plan[i:j] {
						off := int64(q.e.off) - first
						account(span[off : off+int64(q.e.stored)])
					}
				} else if !valid {
					for _, q := range plan[i:j] {
						one(q)
					}
				}
				i = j
			}
			var gs [32]byte
			var gm [16]byte
			sh.Sum(gs[:0])
			mh.Sum(gm[:0])
			if gs != wantSHA || gm != wantMD5 {
				t.Fatal("whole output hash or ETag differs", c.name)
			}
			return reads, scanned
		}
		a, bytesA := consume(0)
		b, bytesB := consume(1)
		if bytesA != bytesB || b > a || (c.name == "wide" && b >= a) {
			t.Fatalf("grouped reads did not preserve byte coverage: %d/%d %d/%d", a, b, bytesA, bytesB)
		}
		for r := range 8 {
			for off := range 4 {
				arm := (r + off) % 4
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				var reads int
				var scanned int64
				for range 4 {
					n, k := consume(arm)
					reads += n
					scanned += k
				}
				took := time.Since(start)
				runtime.ReadMemStats(&m1)
				fmt.Printf("MA4736 body=%s round=%d arm=%d reads=%d verified_record_bytes=%d ns=%d alloc=%d\n", c.name, r, arm, reads, scanned, took.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
			}
		}
	}
}

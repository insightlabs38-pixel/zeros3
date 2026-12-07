package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type layout272 struct{ files, logical, physical int64 }

func measure272(t *testing.T, dir string) map[string]layout272 {
	t.Helper()
	o := map[string]layout272{}
	e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		r, e := filepath.Rel(dir, path)
		if e != nil {
			return e
		}
		part := strings.Split(r, string(filepath.Separator))[0]
		f, e := d.Info()
		if e != nil {
			return e
		}
		s, ok := f.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("missing st_blocks")
		}
		a := o[part]
		a.files++
		a.logical += f.Size()
		a.physical += s.Blocks * 512
		o[part] = a
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return o
}
func TestMA272RepackAfterPrune(t *testing.T) {
	defer func() { segInlineManifest272 = segInlineManifestBase272 }()
	for family := range 2 {
		for _, limit := range []int{64 << 10, 192 << 10} {
			segInlineManifest272 = limit
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			body := []byte(strings.Repeat("native width data 0123456789!", 3))
			h, e := s.casWrite(body)
			if e != nil {
				t.Fatal(e)
			}
			hs := fmt.Sprintf("%x", h)
			type row struct {
				key    string
				id     string
				digest [32]byte
				num    int
			}
			cases := []row{}
			nPacked, total := 0, 0
			write := time.Now()
			for wi, w := range []int{56 << 10, 70 << 10, 100 << 10, 136 << 10, 176 << 10} {
				for q := range 6 {
					n := 1
					var meta map[string]string
					if family == 0 {
						// Deterministic varied text avoids testing only trivially compressible repeated metadata.
						r := rand.New(rand.NewPCG(uint64(q+234), uint64(w)))
						v := make([]byte, w)
						for i := range v {
							v[i] = "abcdefghijklmnop0123456789"[r.IntN(26)]
						}
						meta = map[string]string{"text": string(v)}
					} else {
						n = w / 36
					}
					rr := make([]chunkRef, n)
					for i := range rr {
						rr[i] = chunkRef{hs, int64(len(body))}
					}
					objectSum := sha256.Sum256(bytes.Repeat(body, n))
					m := buildManifestV1FromRefs(rr, int64(n*len(body)), objectSum, "0123456789abcdef0123456789abcdef", "text/plain", meta)
					id, d, e := s.publishManifest(m)
					if e != nil {
						t.Fatal(family, limit, wi, q, e)
					}
					key := fmt.Sprintf("obj-%d-%d", wi, q)
					if _, e = s.commitObjectRoot("b", key, id, d, m); e != nil {
						t.Fatal(e)
					}
					raw, e := s.loadManifestBytes(id, d)
					if e != nil {
						t.Fatal(e)
					}
					_, packed := s.packLookup(d)
					if packed != (len(raw) <= limit) || sha256.Sum256(raw) != d {
						t.Fatal(family, limit, wi, q, len(raw), packed)
					}
					if packed {
						nPacked++
					}
					total += len(raw)
					cases = append(cases, row{key, id, d, n})
				}
			}
			elapsedW := time.Since(write)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for k, v := range measure272(t, root) {
				fmt.Printf("LAYOUT272 %d %d %s %d %d %d\n", family, limit, k, v.files, v.logical, v.physical)
			}
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			start := time.Now()
			for _, c := range cases {
				m, e := s.loadServedManifest(c.id, c.digest)
				if e != nil || m.chunkCount() != c.num || m.sum(c.num-1) != h {
					t.Fatal(family, limit, c, e)
				}
			}
			elapsedR := time.Since(start)
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep native", family, limit, e)
			}
			for i, c := range cases {
				if i%5 != 0 {
					if e = s.DeleteObject("b", c.key); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			zero := 0
			hpr, e := pruneHistoryStore(root, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true)
			if e != nil || hpr.VersionsPruned != 24 {
				t.Fatal("local archive fixture failed to expire", hpr, e)
			}
			out, e := gcCollect(root, true)
			if e != nil || !out.LiveSetOK || out.CurrentRootCount != 6 || out.HistoricalRootCount != 0 {
				t.Fatal("wrong bounded local collection", out, e)
			}
			for dir, v := range measure272(t, root) {
				fmt.Printf("POST272 %d %d %s %d %d %d\n", family, limit, dir, v.files, v.logical, v.physical)
			}
			rp, err := repackStore(root, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 60})
			if err != nil || !rp.LiveSetOK {
				t.Fatal("repack after native gc", rp, err)
			}
			fmt.Printf("REPACK272 %d %d %d %d %d %d %d\n", family, limit, rp.PacksSelected, rp.RecordsCopied, rp.BytesRead, rp.BytesWritten, rp.BytesDeleted)
			for dir, v := range measure272(t, root) {
				fmt.Printf("FINAL272 %d %d %s %d %d %d\n", family, limit, dir, v.files, v.logical, v.physical)
			}
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			for i, c := range cases {
				if i%5 != 0 {
					continue
				}
				m, e := s.loadServedManifest(c.id, c.digest)
				if e != nil || m.chunkCount() != c.num || m.sum(c.num-1) != h {
					t.Fatal("post-prune survivor", i, e)
				}
			}
			v, e = s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("post-prune verify", v, e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			fmt.Printf("MA272 %d %d %d %d %d %d %d\n", family, limit, len(cases), nPacked, total, elapsedW.Nanoseconds(), elapsedR.Nanoseconds())
		}
	}
}

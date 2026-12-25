package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu845() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func existing845(s *Store, base *VolumeRoot, plan []bundleChunkDesc) ([]bundleChunkDesc, []bundleChunkDesc, error) {
	inv, e := s.volNeeds(base, nil)
	if e != nil {
		return nil, nil, e
	}
	// Both ordinary native descriptor vectors are canonical digest order.
	// Retain only exact missing descriptors (including length identity), no unverified inference.
	var missing, shared []bundleChunkDesc
	j := 0
	for _, d := range plan {
		for j < len(inv) && bytes.Compare(inv[j].sha[:], d.sha[:]) < 0 {
			j++
		}
		if j < len(inv) && inv[j].sha == d.sha {
			if inv[j].length != d.length {
				return nil, nil, fmt.Errorf("native length identity")
			}
			shared = append(shared, d)
		} else {
			missing = append(missing, d)
		}
	}
	return missing, shared, nil
}

const imageSize845 = 96 << 20

func openImage845(t *testing.T, root, name string) (*os.File, *gzip.Reader) {
	t.Helper()
	f, e := os.Open(filepath.Join(root, "ext94/exact-image-cache", name+".ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := gzip.NewReader(f)
	if e != nil {
		f.Close()
		t.Fatal(e)
	}
	return f, gz
}
func TestBacklogVolProof845(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_845_ROOT")
	expected := map[string]string{"imageA": "4a776fc04c94d49afdbd211d4812a02dc6ad2f3c993e5e3f0adc22bf57791896", "imageB": "9ebd05b26b2c45c15b38a242930f82958255c654f7b7c721ba79267bc001f858", "a1": "31ac35296a15f84ca95bebf89092ea869c9823accf3c749c07410c91387ea2ba"}
	for _, geom := range []int{4096, 65536} {
		t.Run(fmt.Sprint(geom), func(t *testing.T) {
			dir := t.TempDir()
			baseDir := filepath.Join(dir, "base")
			s, e := OpenStore(baseDir)
			if e != nil {
				t.Fatal(e)
			}
			f, gz := openImage845(t, root, "imageA")
			h := sha256.New()
			base, e := s.VolumeImport(io.TeeReader(gz, h), imageSize845, VolumeGeometry{Block: geom})
			if e != nil {
				t.Fatal(e)
			}
			var end [1]byte
			if n, e := gz.Read(end[:]); n != 0 || e != io.EOF {
				t.Fatal("exact gzip end", n, e)
			}
			gz.Close()
			f.Close()
			if fmt.Sprintf("%x", h.Sum(nil)) != expected["imageA"] {
				t.Fatal("pinned image A SHA")
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, name := range []string{"imageB"} {
				t.Run(name, func(t *testing.T) {
					dst := filepath.Join(dir, name)
					if e = os.CopyFS(dst, os.DirFS(baseDir)); e != nil {
						t.Fatal(e)
					}
					s, e := OpenStore(dst)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close(); os.RemoveAll(dst) }()
					read, e := s.VolumeOpenReader(base.Volume, base.Gen)
					if e != nil {
						t.Fatal(e)
					}
					w, e := s.VolumeOpenWriter(base.Volume, base.Gen)
					if e != nil {
						t.Fatal(e)
					}
					f, gz := openImage845(t, root, name)
					h := sha256.New()
					a := make([]byte, 1<<20)
					b := make([]byte, len(a))
					changed := 0
					for off := 0; off < imageSize845; off += len(a) {
						if n, e := read.ReadAt(a, int64(off)); e != nil || n != len(a) {
							t.Fatal("native base read", e, n)
						}
						if _, e = io.ReadFull(gz, b); e != nil {
							t.Fatal(e)
						}
						h.Write(b)
						for j := 0; j < len(a); j += geom {
							if !bytes.Equal(a[j:j+geom], b[j:j+geom]) {
								if n, e := w.WriteAt(b[j:j+geom], int64(off+j)); e != nil || n != geom {
									t.Fatal("actual changed block", e, n)
								}
								changed++
							}
						}
					}
					read.Close()
					if n, e := gz.Read(end[:]); n != 0 || e != io.EOF {
						t.Fatal("exact gzip end", n, e)
					}
					gz.Close()
					f.Close()
					if fmt.Sprintf("%x", h.Sum(nil)) != expected[name] {
						t.Fatal("pinned target image SHA")
					}
					target, e := w.Commit()
					if e != nil {
						t.Fatal(e)
					}
					w.Close()
					digest, r, e := s.VolumeDigest(target.Volume, target.Gen)
					if e != nil || fmt.Sprintf("%x", digest) != expected[name] || r.Commitment() != target.Commitment() {
						t.Fatal("exact original image", e)
					}
					stock, e := s.volNeeds(target, base)
					if e != nil {
						t.Fatal(e)
					}
					missing, shared, e := existing845(s, base, stock)
					if e != nil {
						t.Fatal(e)
					}
					sum := func(p []bundleChunkDesc) (v uint64) {
						for _, d := range p {
							v += uint64(d.length)
						}
						return
					}
					t.Logf("image845 geom=%d target=%s changed_blocks=%d stock=%d stock_bytes=%d missing=%d missing_bytes=%d shared=%d shared_bytes=%d", geom, name, changed, len(stock), sum(stock), len(missing), sum(missing), len(shared), sum(shared))
					q, e := OpenStore(baseDir)
					if e != nil {
						t.Fatal(e)
					}
					defer q.Close()
					pinned, e := q.VolumeOpenReader(base.Volume, base.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer pinned.Close()
					locs := q.packSnap()
					packs := map[int32]bool{}
					packed := 0
					for _, d := range shared {
						if loc, ok := locs.lookup(d.sha); ok {
							packed++
							packs[loc.pack] = true
						}
					}
					t.Logf("proof845 geom=%d descriptors=%d packed=%d packs=%d bytes=%d", geom, len(shared), packed, len(packs), sum(shared))
					type rank struct {
						d    bundleChunkDesc
						pack int32
						off  uint64
						ok   bool
					}
					proof := func(mode int) (int, uint64) {
						// Physical ordering is a hint alone; every descriptor uses
						// ordinary native lookup/verification and full SHA/length.
						order := shared
						if mode == 2 {
							rankv := make([]rank, len(shared))
							for i, d := range shared {
								l, ok := locs.lookup(d.sha)
								rankv[i] = rank{d, l.pack, l.off, ok}
							}
							slices.SortFunc(rankv, func(a, b rank) int {
								if a.ok != b.ok {
									if a.ok {
										return -1
									}
									return 1
								}
								if a.pack != b.pack {
									if a.pack < b.pack {
										return -1
									}
									return 1
								}
								if a.off != b.off {
									if a.off < b.off {
										return -1
									}
									return 1
								}
								return bytes.Compare(a.d.sha[:], b.d.sha[:])
							})
							order = make([]bundleChunkDesc, len(rankv))
							for i, r := range rankv {
								order[i] = r.d
							}
						}
						h := &packHandles{scratch: true}
						defer h.close()
						seen := make(map[[32]byte]uint32, len(order))
						var total uint64
						for _, d := range order {
							var v []byte
							var e error
							if mode == 0 {
								v, e = q.casRead(d.sha)
							} else {
								v, e = q.casReadH(d.sha, nil, h)
								if e != nil {
									v, e = q.casRead(d.sha)
								}
							}
							if e != nil || len(v) != int(d.length) || sha256.Sum256(v) != d.sha {
								t.Fatal("exact retained payload", e)
							}
							if _, ok := seen[d.sha]; ok {
								t.Fatal("duplicate exact descriptor")
							}
							seen[d.sha] = d.length
							total += uint64(d.length)
						}
						for _, d := range shared {
							if seen[d.sha] != d.length {
								t.Fatal("exact proof coverage")
							}
						}
						return len(seen), total
					}
					for rep := 0; rep < 6; rep++ {
						for j := 0; j < 3; j++ {
							mode := (rep + j) % 3
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							cpu := cpu845()
							n, nb := proof(mode)
							wall := time.Since(start)
							cpu = cpu845() - cpu
							runtime.ReadMemStats(&b)
							if n != len(shared) || nb != sum(shared) {
								t.Fatal("complete proof")
							}
							t.Logf("proof845 timing geom=%d rep=%d mode=%d count=%d bytes=%d alloc=%d cpu=%s wall=%s", geom, rep, mode, n, nb, b.TotalAlloc-a.TotalAlloc, cpu, wall)
						}
					}
					old, br, e := q.VolumeDigest(base.Volume, base.Gen)
					if e != nil || fmt.Sprintf("%x", old) != expected["imageA"] || br.Commitment() != base.Commitment() {
						t.Fatal("exact retained base", e)
					}
					if v, e := q.Verify(true); e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}

				})
			}
		})
	}
}

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func coded107Copy(src, dst string) error {
	if e := os.MkdirAll(filepath.Dir(dst), 0755); e != nil {
		return e
	}
	a, e := os.Open(src)
	if e != nil {
		return e
	}
	defer a.Close()
	b, e := os.Create(dst)
	if e != nil {
		return e
	}
	_, e = io.Copy(b, a)
	ce := b.Close()
	if e != nil {
		return e
	}
	return ce
}
func coded107Pack(path string) bool {
	return isPackFileName(filepath.Base(path)) && strings.Contains("/"+filepath.ToSlash(path), "/packs/")
}
func TestBacklogCoded109(t *testing.T) {
	root := os.Getenv("ZEROS3_CODED107_ROOT")
	objs := heat93Source(t, root)
	smalls, e := strconv.Atoi(os.Getenv("ZEROS3_CODED109_SMALLS"))
	if e != nil || smalls < 1 {
		t.Fatal("small count")
	}
	if os.Getenv("ZEROS3_CODED109_LEAN") == "1" {
		objs = objs[:1]
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	for _, o := range objs {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(o.raw), true, ingestOptions{size: int64(len(o.raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", o.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	for j := 0; j < smalls; j++ {
		data := []byte(fmt.Sprintf("measurement=%03d status=stable", j%128))
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("record/%06d/%02d", j, j%23), ing, "text/plain", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	opt := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true}
	if _, e = s.AuthorityOptimize(t.Context(), opt); e != nil {
		t.Fatal(e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	// This is the actual stopped-store capture and inventory verifier used by managed
	// backup, but not the registry-backed backup publication protocol.
	artifact := t.TempDir()
	image := filepath.Join(artifact, backupImageDir)
	var inv bytes.Buffer
	inv.WriteString(backupInventoryHeader)
	st, e := captureStore(dir, image, &inv, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	isha := sha256.Sum256(inv.Bytes())
	if e = os.WriteFile(filepath.Join(artifact, backupInventoryName), inv.Bytes(), 0644); e != nil {
		t.Fatal(e)
	}
	if e = checkBackupImage(artifact, hex.EncodeToString(isha[:]), int64(inv.Len()), nil); e != nil {
		t.Fatal(e)
	}
	var rows []backupInventoryLine
	if _, _, e = readBackupInventory(filepath.Join(artifact, backupInventoryName), func(l backupInventoryLine) error { rows = append(rows, l); return nil }); e != nil {
		t.Fatal(e)
	}
	cfg := protectConfig{FormatVersion: 1, K: 4, M: 2, Slice: 64 << 10}
	for i := 0; i < 6; i++ {
		cfg.Domains = append(cfg.Domains, t.TempDir())
	}
	doms, _, e := protDomains(image, &cfg, true)
	if e != nil {
		t.Fatal(e)
	}
	// Put the exact original inventory and all nonpack metadata/loose rows into
	// three copies, tolerating either of two logical domain losses. Data packs
	// instead use one systematic column per domain, 4+2.
	var packBytes, metaBytes int64
	var nPacks int
	var enc protEncodeStats
	start := time.Now()
	cpu := heat93CPU()
	for _, l := range rows {
		p := filepath.Join(image, filepath.FromSlash(l.path))
		if l.dir {
			for i := 0; i < 3; i++ {
				if e = os.MkdirAll(filepath.Join(cfg.Domains[i], "generation", backupImageDir, filepath.FromSlash(l.path)), 0755); e != nil {
					t.Fatal(e)
				}
			}
			continue
		}
		if coded107Pack(l.path) {
			info, _, e := verifyPackFile(p)
			if e != nil {
				t.Fatal(e)
			}
			if info.id+packFileSuffix != filepath.Base(p) {
				t.Fatal("pack filename identity")
			}
			if e = protEncodePack(p, info, &cfg, doms, &enc); e != nil {
				t.Fatal(e)
			}
			packBytes += l.size
			nPacks++
		} else {
			metaBytes += l.size
			for i := 0; i < 3; i++ {
				if e = coded107Copy(p, filepath.Join(cfg.Domains[i], "generation", backupImageDir, filepath.FromSlash(l.path))); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	if nPacks == 0 {
		t.Fatal("capture contains no sealed native packs")
	}
	for i := 0; i < 3; i++ {
		if e = coded107Copy(filepath.Join(artifact, backupInventoryName), filepath.Join(cfg.Domains[i], "generation", backupInventoryName)); e != nil {
			t.Fatal(e)
		}
	}
	var logical, physical int64
	for _, d := range cfg.Domains {
		a, b, e := heat93Allocation(d)
		if e != nil {
			t.Fatal(e)
		}
		logical += a
		physical += b
	}
	codedWall, codedCPU := time.Since(start), heat93CPU()-cpu
	// Actual three independent copies of the complete capture and inventory,
	// using the same ordinary file copy policy for this experimental baseline.
	var copyLogical, copyPhysical int64
	for i := 0; i < 3; i++ {
		dst := t.TempDir()
		for _, l := range rows {
			p := filepath.Join(dst, backupImageDir, filepath.FromSlash(l.path))
			if l.dir {
				if e = os.MkdirAll(p, 0755); e != nil {
					t.Fatal(e)
				}
			} else if e = coded107Copy(filepath.Join(image, filepath.FromSlash(l.path)), p); e != nil {
				t.Fatal(e)
			}
		}
		if e = coded107Copy(filepath.Join(artifact, backupInventoryName), filepath.Join(dst, backupInventoryName)); e != nil {
			t.Fatal(e)
		}
		if e = checkBackupImage(dst, hex.EncodeToString(isha[:]), int64(inv.Len()), nil); e != nil {
			t.Fatal(e)
		}
		cl, cp, e := heat93Allocation(dst)
		if e != nil {
			t.Fatal(e)
		}
		copyLogical += cl
		copyPhysical += cp
	}
	t.Logf("generation smalls=%d files=%d total=%d pack=%d nonpack=%d native_packs=%d inventory=%d coded_logical=%d coded_allocated=%d copies3_logical=%d copies3_allocated=%d encode_cpu=%s encode_wall=%s", smalls, st.Files, st.Bytes, packBytes, metaBytes, nPacks, inv.Len(), logical, physical, copyLogical, copyPhysical, codedCPU, codedWall)
	// For each pair of absent logical domains, reconstruct a new exact image
	// without reading the original capture or any missing-domain files.
	for d1 := 0; d1 < 6; d1++ {
		for d2 := d1 + 1; d2 < 6; d2++ {
			if !((d1 == 0 && (d2 == 1 || d2 == 3)) || (d1 == 1 && d2 == 2) || (d1 == 2 && d2 == 4) || (d1 == 4 && d2 == 5)) {
				continue
			}
			t.Run(fmt.Sprintf("%d-%d", d1, d2), func(t *testing.T) {
				var live []protDomain
				meta := -1
				for i, d := range doms {
					if i == d1 || i == d2 {
						continue
					}
					live = append(live, d)
					if i < 3 && meta < 0 {
						meta = i
					}
				}
				if meta < 0 {
					t.Fatal("no metadata replica")
				}
				sets, bad := protLoadSets(live)
				if len(bad) != 0 || len(sets) != nPacks {
					t.Fatal("missing surviving catalogs", bad, len(sets))
				}
				dst := t.TempDir()
				if e := coded107Copy(filepath.Join(cfg.Domains[meta], "generation", backupInventoryName), filepath.Join(dst, backupInventoryName)); e != nil {
					t.Fatal(e)
				}
				at, cpu := time.Now(), heat93CPU()
				sum, size, e := readBackupInventory(filepath.Join(dst, backupInventoryName), func(l backupInventoryLine) error {
					p := filepath.Join(dst, backupImageDir, filepath.FromSlash(l.path))
					if l.dir {
						return os.MkdirAll(p, 0755)
					}
					if !coded107Pack(l.path) {
						return coded107Copy(filepath.Join(cfg.Domains[meta], "generation", backupImageDir, filepath.FromSlash(l.path)), p)
					}
					id := strings.TrimSuffix(filepath.Base(p), packFileSuffix)
					ps := sets[id]
					if ps == nil || ps.cat.packSize != l.size {
						return fmt.Errorf("pack catalog %s", id)
					}
					code, e := newProtCode(ps.cat.k, ps.cat.m)
					if e != nil {
						return e
					}
					rd, close := protOpenColumns(ps, live, "")
					defer close()
					r := &protSetReader{ps: ps, code: code, rd: rd, cache: map[[2]int][]byte{}}
					if e = os.MkdirAll(filepath.Dir(p), 0755); e != nil {
						return e
					}
					f, e := os.Create(p)
					if e != nil {
						return e
					}
					n, e := io.Copy(f, io.NewSectionReader(r, 0, l.size))
					ce := f.Close()
					if e != nil {
						return e
					}
					if ce != nil {
						return ce
					}
					if n != l.size {
						return fmt.Errorf("short pack")
					}
					info, _, e := verifyPackFile(p)
					if e != nil {
						return e
					}
					if info.id != id {
						return fmt.Errorf("wrong pack identity")
					}
					return nil
				})
				if e != nil || sum != isha || size != int64(inv.Len()) {
					t.Fatal("inventory identity", e)
				}
				if e = checkBackupImage(dst, hex.EncodeToString(isha[:]), int64(inv.Len()), nil); e != nil {
					t.Fatal(e)
				}
				recovered, e := OpenStore(filepath.Join(dst, backupImageDir))
				if e != nil {
					t.Fatal(e)
				}
				defer recovered.Close()
				heat93Verify(t, recovered)
				for _, o := range objs {
					obj, e := recovered.lookupObject("b", o.key)
					if e != nil {
						t.Fatal(e)
					}
					sm, e := recovered.servedManifest(obj.manifestUUID, obj.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					r := recovered.openBodyReaderFor(sm, byteRange{0, int64(len(o.raw)) - 1}, false)
					var out []byte
					for {
						p, e := r.next()
						if e == io.EOF {
							break
						}
						if e != nil {
							r.close()
							t.Fatal(e)
						}
						out = append(out, p...)
					}
					r.close()
					if !bytes.Equal(out, o.raw) {
						t.Fatal("recovered exact object")
					}
				}
				t.Logf("lost=%d,%d surviving=%d metadata=%d packs=%d exact_inventory=%x wall=%s cpu=%s", d1, d2, len(live), meta, len(sets), isha, time.Since(at), heat93CPU()-cpu)
			})
		}
	}
}

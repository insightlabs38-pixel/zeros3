package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func (s *Store) stockMovePack831(id string, from, to tier) error {
	var src *packInfo
	st := s.packSnap()
	for i := range st.packs {
		if st.packs[i].tier == from && st.packs[i].id == id {
			src = &st.packs[i]
		}
	}
	if src == nil {
		return fmt.Errorf("pack %s is not in the %s tier", id, from)
	}
	if err := s.prepareTier(to); err != nil {
		return err
	}
	fireTestHook(hookMoveStart)
	dstDir := tierPackDir(s.root, to)
	if _, err := os.Stat(dstDir); os.IsNotExist(err) { // e.g. a store that only ever used cold
		if err := os.MkdirAll(dstDir, 0o755); err != nil {
			return err
		}
		if err := syncDir(filepath.Dir(dstDir)); err != nil {
			return err
		}
	}
	dst := filepath.Join(dstDir, id+packFileSuffix)
	if _, err := os.Stat(dst); err == nil {
		// A published target is adopted only if it is the same valid pack.
		if info, _, err := verifyPackFile(dst); err != nil || info.id != id {
			return fmt.Errorf("%s tier holds an invalid %s (%v); source left intact", to, filepath.Base(dst), err)
		}
	} else if !os.IsNotExist(err) {
		return err
	} else {
		staged, err := s.stockCopyPack831(src.path, to)
		if err != nil {
			return err
		}
		if info, _, err := verifyPackFile(staged); err != nil || info.id != id {
			os.Remove(staged)
			return fmt.Errorf("staged copy of %s failed validation (%v); source left intact", id, err)
		}
		fireTestHook(hookMoveValidated)
		if to != tierHot {
			if err := s.ensureStoreFormat(storeFormatVersionTiers); err != nil {
				os.Remove(staged)
				return fmt.Errorf("upgrading store format: %w", err)
			}
		}
		fireTestHook(hookMoveAfterFormat)
		fireTestHook(hookMoveBeforeRename)
		if err := os.Rename(staged, dst); err != nil {
			os.Remove(staged)
			return fmt.Errorf("publishing %s into %s tier: %w", id, to, err)
		}
		fireTestHook(hookMoveAfterRename)
		if err := syncDir(dstDir); err != nil {
			return fmt.Errorf("syncing %s packs dir: %w", to, err)
		}
	}
	fireTestHook(hookMoveAfterDirSync)
	// The target must load as the same pack before the source may go.
	pub, entries, err := loadPackFile(dst)
	if err == nil {
		err = checkPackRecords(dst)
	}
	if err != nil || pub.id != id || len(entries) != src.records {
		return fmt.Errorf("%s copy of %s is not readable (%v); source left intact", to, id, err)
	}
	pub.tier = to
	if err := s.addPack(pub, entries); err != nil {
		return err
	}
	fireTestHook(hookMoveBeforeDelete)
	if err := s.fds.unlinked(func() error { return os.Remove(src.path) }, src.path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing source pack: %w", err)
	}
	fireTestHook(hookMoveAfterDelete)
	if err := syncDir(filepath.Dir(src.path)); err != nil {
		return fmt.Errorf("syncing %s packs dir: %w", from, err)
	}
	return nil
}
func (s *Store) stockCopyPack831(src string, t tier) (string, error) {
	in, err := openPackScan(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.CreateTemp(tierTmpDir(s.root, t), "pack-*.tmp")
	if err != nil {
		return "", err
	}
	fail := func(err error) (string, error) {
		out.Close()
		os.Remove(out.Name())
		return "", err
	}
	buf := make([]byte, 1<<20)
	for {
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				return fail(err)
			}
			fireTestHook(hookMoveCopy)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return fail(rerr)
		}
	}
	fireTestHook(hookMoveBeforeSync)
	if err := out.Sync(); err != nil {
		return fail(err)
	}
	fireTestHook(hookMoveAfterSync)
	if err := out.Close(); err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}

func cpu831() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTierCopy831(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_831_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 4<<20 {
		t.Fatal(e)
	}
	type packRow struct {
		id   string
		size int64
		sum  [][32]byte
	}
	for _, shape := range [][2]int{{128, 1}, {16, 8}, {8, 64}} {
		t.Run(fmt.Sprint(shape), func(t *testing.T) {
			runs := 3
			if os.Getenv("ZEROS3_831_RACE_SMALL") != "" {
				runs = 1
				shape[0] = min(shape[0], 16)
			}
			for rep := 0; rep < runs; rep++ {
				var bytesMoved [2]int64
				for j := 0; j < 2; j++ {
					mode := (j + rep) % 2
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					var packs []packRow
					all := map[[32]byte][]byte{}
					seen := map[[32]byte]bool{}
					for i := 0; i < shape[0]; i++ {
						b, e := s.newPackBuilder(tierHot, nil, shape[1])
						if e != nil {
							t.Fatal(e)
						}
						var sums [][32]byte
						for z := 0; z < shape[1]; z++ {
							at := ((i*shape[1] + z) * 7919) % (len(raw) - 8192)
							data := raw[at : at+8192]
							sum := sha256.Sum256(data)
							if seen[sum] {
								t.Fatal("actual distinct fixture")
							}
							seen[sum] = true
							all[sum] = data
							sums = append(sums, sum)
							b.Add(sum, data)
						}
						stage, entries, e := b.Finish()
						if e != nil {
							t.Fatal(e)
						}
						p, e := s.publishPack(tierHot, stage, entries)
						if e != nil {
							t.Fatal(e)
						}
						packs = append(packs, packRow{p.id, p.size, sums})
					}
					// Root one actual body per pack via normal ingestion; all other pack records remain independently physically checked.
					for i, p := range packs {
						data := all[p.sum[0]]
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", fmt.Sprintf("obj/%04d", i), ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
					}
					s.sealSegments()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					cpu := cpu831()
					var scratch []byte
					for _, p := range packs {
						if mode == 0 {
							e = s.stockMovePack831(p.id, tierHot, tierWarm)
						} else {
							e = s.movePackScratch(p.id, tierHot, tierWarm, &scratch)
						}
						if e != nil {
							t.Fatal(e)
						}
						bytesMoved[mode] += p.size
					}
					if e = s.reloadPacks(); e != nil {
						t.Fatal(e)
					}
					elapsed, used := time.Since(at), cpu831()-cpu
					runtime.ReadMemStats(&b)
					t.Logf("tier831 packs=%d records=%d rep=%d mode=%d bytes=%d scratch=%d alloc=%d allocs=%d cpu=%s wall=%s", shape[0], shape[1], rep, mode, bytesMoved[mode], cap(scratch), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, used, elapsed)
					for _, p := range packs {
						path := filepath.Join(tierPackDir(s.root, tierWarm), p.id+packFileSuffix)
						info, entries, e := verifyPackFile(path)
						if e != nil || info.id != p.id || info.size != p.size || len(entries) != len(p.sum) {
							t.Fatal("exact target physical pack", e)
						}
						if _, e = os.Stat(filepath.Join(tierPackDir(s.root, tierHot), p.id+packFileSuffix)); !os.IsNotExist(e) {
							t.Fatal("source not retired after verified move", e)
						}
						for _, sum := range p.sum {
							body, e := s.casRead(sum)
							if e != nil || !bytes.Equal(body, all[sum]) {
								t.Fatal("native exact moved CAS body", e)
							}
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for i, p := range packs {
						_, man, e := s.HeadObject("b", fmt.Sprintf("obj/%04d", i))
						if e != nil {
							t.Fatal(e)
						}
						r := s.newManifestReaderAt(man)
						var out bytes.Buffer
						n, e := io.Copy(&out, io.NewSectionReader(r, 0, man.TotalLength))
						r.close()
						if e != nil || n != 8192 || !bytes.Equal(out.Bytes(), all[p.sum[0]]) {
							t.Fatal("exact native object reopen", e)
						}
					}
					if q, e := s.Verify(true); e != nil || !q.OK() {
						t.Fatal(e, q.Issues)
					}
					s.Close()
				}
				if !reflect.DeepEqual(bytesMoved[0], bytesMoved[1]) {
					t.Fatal("physical bytes differ", bytesMoved)
				}
			}
		})
	}
}

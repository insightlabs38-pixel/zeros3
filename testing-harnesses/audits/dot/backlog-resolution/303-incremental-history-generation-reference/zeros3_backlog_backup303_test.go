package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type b303gen struct {
	inventoryPath string
	sha           [32]byte
	size          int64
	objects       map[string][]byte
	hist          map[string][]string
}

func b303Hist(t *testing.T, s *Store, keys map[string][]byte) map[string][]string {
	out := map[string][]string{}
	for k := range keys {
		h, cur, e := s.ListVersions("b", k)
		if e != nil || cur == nil {
			t.Fatal(e, k)
		}
		var v []string
		for _, r := range h {
			v = append(v, fmt.Sprintf("%s/%s/%x/%d/%s/%s/%s/%s/%d", r.versionID, r.manifestUUID, r.manifestSHA256, r.size, r.etag, r.contentType, r.archivedAt.UTC().Format(time.RFC3339Nano), r.reason, r.seq))
		}
		// Compare stable version values, not addresses: all fields are scalar or
		// fixed digest arrays here; validation below also opens current bytes.
		out[k] = v
	}
	return out
}
func b303CopyFile(src, dst string, n int64, expected [32]byte) error {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	h := sha256.New()
	m, e := io.Copy(io.MultiWriter(out, h), f)
	if e == nil && m == n && !bytes.Equal(h.Sum(nil), expected[:]) {
		e = fmt.Errorf("digest mismatch")
	}
	if e == nil && m != n {
		e = fmt.Errorf("size mismatch")
	}
	if e == nil {
		e = out.Sync()
	}
	ce := out.Close()
	if e == nil {
		e = ce
	}
	return e
}
func b303Class(path string) int {
	if strings.HasPrefix(path, "journal/history/") {
		return 0
	}
	if strings.HasPrefix(path, "journal/") {
		return 1
	}
	return 2
}
func b303Restore(t *testing.T, cas, dst string, g b303gen) {
	if e := os.MkdirAll(dst, 0755); e != nil {
		t.Fatal(e)
	}
	img := filepath.Join(dst, backupImageDir)
	if e := os.MkdirAll(img, 0755); e != nil {
		t.Fatal(e)
	}
	var rows []backupInventoryLine
	sum, n, e := readBackupInventory(g.inventoryPath, func(l backupInventoryLine) error { rows = append(rows, l); return nil })
	if e != nil || sum != g.sha || n != g.size {
		t.Fatal("stored generation descriptor", e)
	}
	for _, l := range rows {
		p := filepath.Join(img, filepath.FromSlash(l.path))
		if l.dir {
			if e := os.MkdirAll(p, 0755); e != nil {
				t.Fatal(e)
			}
			continue
		}
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := b303CopyFile(filepath.Join(cas, hex.EncodeToString(l.sum[:])), p, l.size, l.sum); e != nil {
			t.Fatal("restore verified", l.path, e)
		}
	}
	if e := b303CopyFile(g.inventoryPath, filepath.Join(dst, backupInventoryName), g.size, g.sha); e != nil {
		t.Fatal(e)
	}
	if e := checkBackupImage(dst, hex.EncodeToString(g.sha[:]), g.size, nil); e != nil {
		t.Fatal("native full image inventory", e)
	}
	s, e := OpenStore(img)
	if e != nil {
		t.Fatal("native reopen", e)
	}
	defer s.Close()
	for k, want := range g.objects {
		_, cur, e := s.ListVersions("b", k)
		if e != nil || cur == nil {
			t.Fatal("recovered root", k, e)
		}
		m, _, e := s.readManifestSHA(cur.manifestUUID, cur.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		r := s.newManifestReaderAt(m)
		got, e := io.ReadAll(io.NewSectionReader(r, 0, cur.size))
		r.close()
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("recovered actual bytes", k, e)
		}
	}
	got := b303Hist(t, s, g.objects)
	for k, v := range g.hist {
		w := got[k]
		if len(v) != len(w) {
			t.Fatal("history count", k, len(v), len(w))
		}
		for i := range v {
			if v[i] != w[i] {
				t.Fatal("history identity", k, i)
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep verification", e, v.Issues)
	}
}
func TestBacklogBackup303(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_303_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, retain := range []int{0, 2} {
		t.Run(fmt.Sprint(retain), func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "src")
			cas := filepath.Join(root, "cas")
			if e = os.MkdirAll(cas, 0755); e != nil {
				t.Fatal(e)
			}
			s, e := OpenStore(source)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var generations []b303gen
			bodies := map[string][]byte{}
			have := map[[32]byte]int64{}
			born := map[[32]byte]int{}
			for gen := 0; gen < 4; gen++ {
				if gen > 0 {
					s, e = OpenStore(source)
					if e != nil {
						t.Fatal(e)
					}
				}
				for i := 0; i < 2048; i++ {
					// Real churn with stable 256-key hot set plus fresh keys.
					k := fmt.Sprintf("base/%04d", i)
					if gen > 0 {
						if i < 1536 {
							k = fmt.Sprintf("base/%04d", i%256)
						} else {
							k = fmt.Sprintf("new/%02d/%04d", gen, i)
						}
					}
					p := (i*7919 + gen*100003) % (len(raw) - 1024)
					b := raw[p : p+512+i%512]
					if _, e = seal199Put(s, "b", k, b, "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
					bodies[k] = b
				}
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &retain})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&pr); e != nil {
					t.Fatal(e)
				}
				s.sealSegments()
				if _, e = s.maintainJournalSeal(1); e != nil {
					t.Fatal(e)
				}
				if e = s.nsConsolidate(true); e != nil {
					t.Fatal(e)
				}
				hist := b303Hist(t, s, bodies)
				objects := map[string][]byte{}
				for k, v := range bodies {
					objects[k] = v
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				fr, e := sealJournalStoreFold(source, false, true, 1)
				if e != nil {
					t.Fatal("native offline fold", e)
				}
				art := filepath.Join(root, fmt.Sprintf("capture-%d", gen))
				img := filepath.Join(art, backupImageDir)
				var inv bytes.Buffer
				inv.WriteString(backupInventoryHeader)
				at := time.Now()
				st, e := captureStore(source, img, &inv, nil, nil)
				if e != nil {
					t.Fatal(e)
				}
				captureTime := time.Since(at)
				sum := sha256.Sum256(inv.Bytes())
				file := filepath.Join(art, backupInventoryName)
				if e = os.WriteFile(file, inv.Bytes(), 0644); e != nil {
					t.Fatal(e)
				}
				if e = checkBackupImage(art, hex.EncodeToString(sum[:]), int64(inv.Len()), nil); e != nil {
					t.Fatal(e)
				}
				var rows []backupInventoryLine
				if _, _, e = readBackupInventory(file, func(l backupInventoryLine) error { rows = append(rows, l); return nil }); e != nil {
					t.Fatal(e)
				}
				var full, newBytes, priorReuse, sameGenReuse [3]int64
				var files, newFiles [3]int
				var runs int
				at = time.Now()
				for _, l := range rows {
					if l.dir {
						continue
					}
					class := b303Class(l.path)
					full[class] += l.size
					files[class]++
					if strings.HasPrefix(l.path, "journal/history/run-") {
						runs++
					}
					dst := filepath.Join(cas, hex.EncodeToString(l.sum[:]))
					if n, ok := have[l.sum]; ok {
						if n != l.size {
							t.Fatal("digest size")
						}
						if born[l.sum] < gen {
							priorReuse[class] += l.size
						} else {
							sameGenReuse[class] += l.size
						}
						continue
					}
					if e = b303CopyFile(filepath.Join(img, filepath.FromSlash(l.path)), dst, l.size, l.sum); e != nil {
						t.Fatal(e)
					}
					have[l.sum] = l.size
					born[l.sum] = gen
					newBytes[class] += l.size
					newFiles[class]++
				}
				if e = syncDir(cas); e != nil {
					t.Fatal(e)
				}
				transferTime := time.Since(at)
				for i := range full {
					if full[i] != newBytes[i]+priorReuse[i]+sameGenReuse[i] {
						t.Fatal("transfer accounting")
					}
				}
				descriptor := filepath.Join(cas, fmt.Sprintf("generation-%d.inventory", gen))
				if e = b303CopyFile(file, descriptor, int64(inv.Len()), sum); e != nil {
					t.Fatal(e)
				}
				if e = syncDir(cas); e != nil {
					t.Fatal(e)
				}
				// Optional independently verified historical run fixtures for the next study.
				if fixture := os.Getenv("ZEROS3_BACKLOG_305_FIXTURES"); fixture != "" {
					fd := filepath.Join(fixture, fmt.Sprintf("retain-%d", retain), fmt.Sprintf("gen-%d", gen))
					if e = os.MkdirAll(fd, 0755); e != nil {
						t.Fatal(e)
					}
					for _, l := range rows {
						if !l.dir && b303Class(l.path) == 0 {
							p := filepath.Join(fd, filepath.Base(l.path))
							if e = b303CopyFile(filepath.Join(cas, hex.EncodeToString(l.sum[:])), p, l.size, l.sum); e != nil {
								t.Fatal(e)
							}
						}
					}
				}
				g := b303gen{descriptor, sum, int64(inv.Len()), objects, hist}
				generations = append(generations, g)
				t.Logf("retain=%d gen=%d captured_files=%d bytes=%d inv_bytes=%d history_runs=%d native_fold=%+v file_counts=%v fresh_counts=%v full_bytes=%v new_bytes=%v prior_reused=%v within_gen_reused=%v capture=%s new_blob_write=%s", retain, gen, st.Files, st.Bytes, inv.Len(), runs, fr.Seal.Fold, files, newFiles, full, newBytes, priorReuse, sameGenReuse, captureTime, transferTime)
				// The object directory is independent of captures, so remove just the
				// disposable copied image after its native inventory was verified and
				// all its content transferred. Restores then rely only on CAS + descriptor.
				if e = os.RemoveAll(art); e != nil {
					t.Fatal(e)
				}
			}
			for i, g := range generations {
				dest := filepath.Join(root, fmt.Sprintf("restore-%d", i))
				b303Restore(t, cas, dest, g)
				if e = os.RemoveAll(dest); e != nil {
					t.Fatal(e)
				}
				t.Logf("retain=%d restored generation=%d verified all current roots=%d", retain, i, len(g.objects))
			}
		})
	}
}

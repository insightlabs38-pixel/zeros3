package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

type ma615Manifest struct {
	key, disk string
	sha       [32]byte
	raw       []byte
}

func TestMA615ExportNativeSeeds(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, n := range []int{512, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			seed, source := df49LooseStore(t)
			var batch [][]byte
			for i := range n {
				raw := b4Body(298000+i, 4096)
				_, err := seed.PutObject("b", fmt.Sprintf("k-%05d", i), raw, "application/octet-stream", nil)
				mustOK(t, err)
				batch = append(batch, raw)
				if len(batch) == 64 {
					fb07AddRawPack(t, seed, batch...)
					batch = batch[:0]
				}
			}
			mustOK(t, seed.Close())
			order := []string{"loose", "arrival", "stripe"}
			if os.Getenv("LR298_REVERSE") == "1" {
				slices.Reverse(order)
			}
			for _, kind := range order {
				t.Run(kind, func(t *testing.T) {
					dir := t.TempDir()
					mustOK(t, os.CopyFS(dir, os.DirFS(source)))
					s, err := openStoreWith(dir, true, true, true)
					mustOK(t, err)
					closed := false
					defer func() {
						if !closed {
							s.Close()
						}
					}()
					entries, err := s.captureSnapshotEntries("b", "")
					mustOK(t, err)
					if len(entries) != n {
						t.Fatal("wrong exact manifest population")
					}
					var m []ma615Manifest
					var looseSize, looseDisk int64
					for _, e := range entries {
						p := filepath.Join(dir, "manifests", e.ManifestUUID+".json")
						raw, err := os.ReadFile(p)
						mustOK(t, err)
						st, err := os.Stat(p)
						mustOK(t, err)
						h, err := decodeHexSHA256(e.ManifestSHA256)
						mustOK(t, err)
						if sha256.Sum256(raw) != h {
							t.Fatal("manifest was not recorded exactly")
						}
						m = append(m, ma615Manifest{e.Key, p, h, raw})
						looseSize += st.Size()
						looseDisk += st.Sys().(*syscall.Stat_t).Blocks * 512
					}

					if kind != "loose" {
						stripe := func(e ma615Manifest) int { return int(e.sha[0]) % max(markMemoRotation, 1) }
						if kind == "stripe" {
							slices.SortStableFunc(m, func(a, b ma615Manifest) int { return cmp.Compare(stripe(a), stripe(b)) })
						}
						for from := 0; from < len(m); {
							to := min(len(m), from+128)
							if kind == "stripe" {
								for j := from + 1; j < to; j++ {
									if stripe(m[j]) != stripe(m[from]) {
										to = j
										break
									}
								}
							}
							var p [][]byte
							for _, row := range m[from:to] {
								p = append(p, row.raw)
							}
							fb07AddRawPack(t, s, p...)

							from = to
						}
						backup := t.TempDir()
						for _, row := range m {
							got, ok, e := s.loadManifestBytesV(strings.TrimSuffix(filepath.Base(row.disk), ".json"), row.sha, nil)
							mustOK(t, e)
							if !ok || !bytes.Equal(got, row.raw) {
								t.Fatalf("packed manifest was not exact for %s", row.key)
							}
							mustOK(t, os.Rename(row.disk, filepath.Join(backup, filepath.Base(row.disk))))
						}
					}
					rr, _ := df49Mark(t, s, true)
					if !rr.OK() || s.graph == nil || s.graph.mans.live != n {
						t.Fatal("native graph not installed")
					}
					rr, report := df49Mark(t, s, true)
					if !rr.OK() || report.GraphMark != "delta" {
						t.Fatal("native graph did not settle")
					}
					usage := s.packUsagesLive(rr.liveSet())
					man := 0
					for _, u := range usage {
						man += u.LiveManifestRecords
					}
					if kind == "loose" && man != 0 || kind != "loose" && man != n {
						t.Fatalf("native physical manifest census is %d", man)
					}
					out := os.Getenv("MA615_EXPORT")
					if out == "" {
						t.Fatal("owned seed output path required")
					}
					destination := filepath.Join(out, fmt.Sprintf("%d-%s", n, kind))
					if _, e := os.Stat(destination); !os.IsNotExist(e) {
						t.Fatalf("refuse seed overwrite: %v", e)
					}
					mustOK(t, s.Close())
					closed = true
					mustOK(t, os.CopyFS(destination, os.DirFS(dir)))
					t.Logf("MA615 seed n=%d kind=%s exported", n, kind)

				})
			}
		})
	}
}

//go:build linux

package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestMA3131AppliedPacking(t *testing.T) {
	root := os.Getenv("MA3131_FIXTURES")
	if root == "" {
		t.Fatal("pinned fixtures required")
	}
	for _, fam := range []struct {
		name  string
		paths []string
	}{
		{"curl", []string{"lr735/fixture/curl-8.23.0.tar.gz", "lr735/fixture/curl-8.24.0.tar.gz"}},
		{"libarchive", []string{"lr803/fixture/libarchive-3.8.7.tar.gz", "lr803/fixture/libarchive-3.8.8.tar.gz", "lr803/fixture/libarchive-3.8.9.tar.gz"}},
	} {
		t.Run(fam.name, func(t *testing.T) {
			payloads := make([][]byte, len(fam.paths))
			for i, path := range fam.paths {
				f, e := os.Open(filepath.Join(root, path))
				mustOK(t, e)
				gr, e := gzip.NewReader(f)
				mustOK(t, e)
				payloads[i], e = io.ReadAll(io.LimitReader(gr, 64<<20))
				mustOK(t, e)
				if len(payloads[i]) == 0 || len(payloads[i]) >= 64<<20 {
					t.Fatal("unqualified fixture size")
				}
				mustOK(t, gr.Close())
				mustOK(t, f.Close())
			}
			for _, correct := range []bool{false, true} {
				t.Run(map[bool]string{false: "stock", true: "corrected"}[correct], func(t *testing.T) {
					ma3131CorrectTail = correct
					ma3131SamePlan = [4]int64{}
					defer func() { ma3131CorrectTail = false }()
					l := newAuthLab(t)
					l.s.writeBinaryManifests = true
					for i, path := range fam.paths {
						l.put(filepath.Base(path), payloads[i])
					}
					mustOK(t, l.s.ensureFeature(agFeature))
					p := df3Policy("joint-no-cohort")
					p.Oracle = false
					p.MigrationWeight = .20
					ctx, cancel := context.WithTimeout(t.Context(), 130*time.Second)
					defer cancel()
					report, e := l.s.AuthorityOptimize(ctx, p)
					mustOK(t, e)
					if report.Failed != 0 || report.Options == 0 || report.Planned.LayoutBytes == 0 {
						t.Fatal("no applied joint optimization", report.Failed, report.Options, report.Planned.LayoutBytes)
					}
					shadow := ma3131SamePlan
					price, rewrite := shadow[0], shadow[1]
					if correct {
						price, rewrite = shadow[2], shadow[3]
					}
					if price != report.Planned.LayoutBytes || rewrite != report.Planned.LayoutWriteBytes || shadow[0] > shadow[2] || shadow[1] > shadow[3] {
						t.Fatal("same-choice price accounting changed", shadow, report.Planned.LayoutBytes, report.Planned.LayoutWriteBytes)
					}
					var changeLines []string
					for _, ch := range report.Changes {
						enc, err := json.Marshal(ch)
						mustOK(t, err)
						changeLines = append(changeLines, string(enc))
					}
					slices.Sort(changeLines)
					decisions, err := json.Marshal(changeLines)
					mustOK(t, err)
					decisionSHA := sha256.Sum256(decisions)
					storedForm := sha256.Sum256([]byte(df39Outcome(t, l.s)))
					finish, e := l.s.finishAuthorityArchivePlacement(ctx, 0, p.PackSmall, p.MigrationWeight)
					mustOK(t, e)
					l.close()
					total, packs, manifests := fb13Allocation(t, l.dir)
					if packs == 0 || total < packs {
						t.Fatal("unqualified allocation accounting", total, packs)
					}
					loose := int64(0)
					root := filepath.Join(l.dir, "chunks")
					mustOK(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
						if path == root && os.IsNotExist(err) {
							return nil
						}
						if err != nil || !d.Type().IsRegular() {
							return err
						}
						st, err := d.Info()
						if err != nil {
							return err
						}
						loose += st.Sys().(*syscall.Stat_t).Blocks * 512
						return nil
					}))
					l.open()
					l.exact("MA3131 finalizer reopen")
					t.Logf("MA3131_LANE family=%s corrected=%v reads=%d options=%d applied=%d delta=%d rep=%d planned=%d planned_write=%d meta=%d physical=%d packs=%d manifest=%d rewrite=%d compact=%d loose=%d same_stock=%d same_corrected=%d same_stock_write=%d same_corrected_write=%d decisions_sha=%x stored_form_sha=%x", fam.name, correct, 5*len(fam.paths), report.Options, report.Applied, report.Planned.Deltas, report.Planned.Reps, report.Planned.LayoutBytes, report.Planned.LayoutWriteBytes, report.Planned.MetaBytes, total, packs, manifests, finish.Repack.BytesWritten, finish.Compact.PackBytes, loose, shadow[0], shadow[2], shadow[1], shadow[3], decisionSHA, storedForm)
				})
			}
		})
	}
}

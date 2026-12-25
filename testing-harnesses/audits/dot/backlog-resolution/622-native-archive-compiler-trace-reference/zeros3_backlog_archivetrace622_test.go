package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type archive622file struct {
	sha    [32]byte
	n      int64
	blocks []int
	sums   [][32]byte
}
type archive622event struct {
	File  string
	Bytes int64
}
type archive622trace struct {
	Status int
	Events []archive622event
}

func trace622(t *testing.T, ver, mode string) archive622trace {
	p := filepath.Join(os.Getenv("ZEROS3_BACKLOG_622_TRACES"), "receipt-"+ver+"-"+mode+".json")
	d, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	var r archive622trace
	if e = json.Unmarshal(d, &r); e != nil {
		t.Fatal(e)
	}
	return r
}
func physical622(a *archiveFile, priority []int) []int64 {
	// Physical-order data members only; leave metadata and prefix untouched.
	actual := make([]int64, len(a.blocks))
	var natural []int
	for i, r := range a.blocks {
		actual[i] = r.off
		if int(r.first) < a.content {
			natural = append(natural, i)
		}
	}
	if len(priority) == 0 || len(natural) == 0 {
		return actual
	}
	slices.SortFunc(natural, func(i, j int) int {
		if actual[i] < actual[j] {
			return -1
		}
		if actual[i] > actual[j] {
			return 1
		}
		return 0
	})
	at := actual[natural[0]]
	seen := make([]bool, len(a.blocks))
	for _, i := range append(slices.Clone(priority), natural...) {
		if seen[i] || int(a.blocks[i].first) >= a.content {
			continue
		}
		seen[i] = true
		actual[i] = at
		at += 512 + (a.blocks[i].stored+511)/512*512
	}
	return actual
}
func costs622(a *archiveFile, offset []int64, blocks []int, gap int64) (int, int64) {
	type interval struct{ lo, hi int64 }
	var spans []interval
	seen := map[int]bool{}
	for _, i := range blocks {
		if seen[i] {
			continue
		}
		seen[i] = true
		spans = append(spans, interval{offset[i], offset[i] + a.blocks[i].stored})
	}
	slices.SortFunc(spans, func(i, j interval) int {
		if i.lo < j.lo {
			return -1
		}
		if i.lo > j.lo {
			return 1
		}
		return 0
	})
	var runs int
	var total, lo, hi int64
	for _, x := range spans {
		if runs == 0 {
			lo, hi = x.lo, x.hi
			runs++
			continue
		}
		if x.lo-hi > gap {
			total += hi - lo
			lo, hi = x.lo, x.hi
			runs++
		} else {
			hi = max(hi, x.hi)
		}
	}
	if runs > 0 {
		total += hi - lo
	}
	return runs, total
}
func TestBacklogArchiveTrace622(t *testing.T) {
	for _, cohort := range [][]string{{"2.0.9", "2.1.4"}, {"3.9.10", "4.0.8", "4.3.3"}} {
		t.Run(strings.Join(cohort, "-"), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var roots []archiveRoot
			files := map[string]map[string]*archive622file{}
			var logical int64
			for _, v := range cohort {
				f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_622_TS"), v+".tgz"))
				if e != nil {
					t.Fatal(e)
				}
				gz, e := gzip.NewReader(f)
				if e != nil {
					t.Fatal(e)
				}
				r := tar.NewReader(gz)
				items := map[string]*archive622file{}
				files[v] = items
				prefix := "releases/" + v + "/"
				for {
					h, e := r.Next()
					if e == io.EOF {
						break
					}
					if e != nil {
						t.Fatal(e)
					}
					if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
						continue
					}
					if !strings.HasPrefix(h.Name, "package/") {
						t.Fatal("source package name")
					}
					name := strings.TrimPrefix(h.Name, "package/")
					body, e := io.ReadAll(r)
					if e != nil || int64(len(body)) != h.Size {
						t.Fatal("source body", e)
					}
					items[name] = &archive622file{sha: sha256.Sum256(body), n: h.Size}
					logical += h.Size
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: h.Size, overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", prefix+name, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				gz.Close()
				f.Close()
				entries, e := s.captureSnapshotEntries("b", strings.TrimSuffix(prefix, "/"))
				if e != nil || len(entries) != len(items) {
					t.Fatal("exact original files", e, len(entries), len(items))
				}
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: strings.TrimSuffix(prefix, "/"), Entries: entries}
				if e = s.publishSnapshot(d); e != nil {
					t.Fatal(e)
				}
				roots = append(roots, archiveRoot{Kind: "snapshot", ID: d.SnapshotID})
				for _, x := range entries {
					want := items[strings.TrimPrefix(x.Key, prefix)]
					if want == nil {
						t.Fatal("source manifest absent")
					}
					sha, e := decodeHexSHA256(x.ManifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					_, m, e := s.readBundleManifest(bundleManifestRef{x.ManifestUUID, sha})
					if e != nil {
						t.Fatal(e)
					}
					digest, e := decodeHexSHA256(m.ObjectSHA256)
					if e != nil || digest != want.sha || m.TotalLength != want.n {
						t.Fatal("exact original manifest", e)
					}
					for _, c := range m.Chunks {
						id, e := decodeHexSHA256(c.SHA256)
						if e != nil {
							t.Fatal(e)
						}
						want.sums = append(want.sums, id)
					}
				}
			}
			path := filepath.Join(t.TempDir(), "stock.tar")
			f, e := os.Create(path)
			if e != nil {
				t.Fatal(e)
			}
			st, e := writeArchive(s, nil, roots, f, archiveOptions{codec: archGzip, workers: 1})
			if e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			vr, e := verifyArchives([]string{path})
			if e != nil || len(vr) != 1 || vr[0].ID != st.ID {
				t.Fatal("native complete verification", e)
			}
			f, e = os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			fi, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			a, e := openArchive(f, fi.Size(), path)
			if e != nil {
				t.Fatal(e)
			}
			for _, items := range files {
				for _, v := range items {
					for _, id := range v.sums {
						ndx, ok := a.find(&id)
						if !ok {
							t.Fatal("native record missing")
						}
						v.blocks = append(v.blocks, a.blockOf(ndx))
					}
				}
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("native source deep", e, deep.Issues)
			}
			t.Logf("actual_native logical=%d archive_bytes=%d roots=%d data_and_meta_blocks=%d exact_id=%s", logical, st.ArchiveBytes, len(roots), len(a.blocks), st.ID)
			// Train only from first release's observed training mode. Analogue placement is allowed
			// to inspect target manifests (already part of archive), not holdout traces.
			train := trace622(t, cohort[0], "train")
			if train.Status != 0 || len(train.Events) == 0 {
				t.Fatal("training trace unavailable")
			}
			var prior, analogue []int
			for _, ev := range train.Events {
				v := files[cohort[0]][ev.File]
				if v == nil || v.n != ev.Bytes {
					t.Fatal("exact training file", ev.File, ev.Bytes)
				}
				prior = append(prior, v.blocks...)
				for _, ver := range cohort {
					if x := files[ver][ev.File]; x != nil {
						analogue = append(analogue, x.blocks...)
					}
				}
			}
			order := [][]int64{physical622(a, nil), physical622(a, prior), physical622(a, analogue)}
			// A dense range-coalescing calculation, not an implemented remote read path.
			for _, ver := range cohort {
				for _, mode := range []string{"train", "holdout-small", "holdout-wide", "holdout-default"} {
					if ver == cohort[0] && mode == "train" {
						continue
					}
					tr := trace622(t, ver, mode)
					if tr.Status != 0 || len(tr.Events) == 0 {
						t.Logf("excluded version=%s case=%s status=%d events=%d", ver, mode, tr.Status, len(tr.Events))
						continue
					}
					var blocks []int
					for _, ev := range tr.Events {
						v := files[ver][ev.File]
						if v == nil || v.n != ev.Bytes {
							t.Fatal("exact heldout file", ver, ev.File, ev.Bytes)
						}
						blocks = append(blocks, v.blocks...)
					}
					if len(blocks) == 0 {
						t.Fatal("empty file dependency")
					}
					for _, gap := range []int64{0, 64 << 10, 1 << 20} {
						for i, layout := range order {
							n, b := costs622(a, layout, blocks, gap)
							t.Logf("reference version=%s case=%s gap=%d arm=%d runs=%d stored_bytes=%d source_events=%d", ver, mode, gap, i, n, b, len(tr.Events))
						}
					}
				}
			}
		})
	}
}

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

var archiveCut618 int

type archive623file struct {
	name string
	v    []byte
}
type archive623want struct {
	key, root string
	size      int64
	sha       [32]byte
	sums      [][32]byte
}

func cpu623() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func files623(t *testing.T, family string, version int) []archive623file {
	switch family {
	case "typescript":
		versions := []string{"2.1.1", "2.1.4"}
		f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_623_TS"), versions[version]+".tgz"))
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		g, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		defer g.Close()
		r := tar.NewReader(g)
		var out []archive623file
		var total int64
		for {
			h, e := r.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA || h.Size < 1024 || h.Size > 8<<20 || total+h.Size > 14<<20 {
				continue
			}
			body, e := io.ReadAll(r)
			if e != nil || int64(len(body)) != h.Size {
				t.Fatal("source body", e)
			}
			out = append(out, archive623file{strings.TrimPrefix(h.Name, "package/"), body})
			total += h.Size
		}
		if total < 4<<20 {
			t.Fatal("native data volume")
		}
		return out
	case "sqlite":
		var out []archive623file
		for _, p := range []string{"4096", "16384"} {
			b, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_623_SQLITE"), fmt.Sprintf("p%s-%d.sqlite", p, version+1)))
			if e != nil {
				t.Fatal(e)
			}
			out = append(out, archive623file{"page-" + p + ".sqlite", b})
		}
		return out
	case "safetensors":
		v := []string{"base-subset.safetensors", "instruct-subset.safetensors"}[version]
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_623_TENSORS"), v))
		if e != nil {
			t.Fatal(e)
		}
		return []archive623file{{"model.safetensors", b}}
	}
	t.Fatal("unknown family")
	return nil
}
func read623(t *testing.T, a *archiveFile, w archive623want) {
	h := sha256.New()
	var total int64
	for _, digest := range w.sums {
		n, ok := a.find(&digest)
		if !ok {
			t.Fatal("native record missing")
		}
		b, e := a.record(n)
		if e != nil {
			t.Fatal(e)
		}
		h.Write(b)
		total += int64(len(b))
	}
	if total != w.size || [32]byte(h.Sum(nil)) != w.sha {
		t.Fatal("native whole file identity", w.key)
	}
}
func TestBacklogArchiveCutRead623(t *testing.T) {
	for _, case1 := range []struct {
		family string
		codec  uint8
	}{{"typescript", archGzip}, {"typescript", archLZMA}, {"sqlite", archGzip}, {"sqlite", archLZMA}, {"safetensors", archGzip}} {
		t.Run(fmt.Sprintf("%s-%d", case1.family, case1.codec), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var roots []archiveRoot
			var all []archive623want
			for version := 0; version < 2; version++ {
				prefix := fmt.Sprintf("release%d/", version)
				original := map[string][32]byte{}
				for _, f := range files623(t, case1.family, version) {
					key := prefix + f.name
					original[key] = sha256.Sum256(f.v)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(f.v), true, ingestOptions{size: int64(len(f.v)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				entries, e := s.captureSnapshotEntries("b", strings.TrimSuffix(prefix, "/"))
				if e != nil || len(entries) != len(original) {
					t.Fatal("source snapshot", e)
				}
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: strings.TrimSuffix(prefix, "/"), Entries: entries}
				if e = s.publishSnapshot(d); e != nil {
					t.Fatal(e)
				}
				roots = append(roots, archiveRoot{Kind: "snapshot", ID: d.SnapshotID})
				for _, x := range entries {
					sha, e := decodeHexSHA256(x.ManifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					_, m, e := s.readBundleManifest(bundleManifestRef{x.ManifestUUID, sha})
					if e != nil {
						t.Fatal(e)
					}
					id, e := decodeHexSHA256(m.ObjectSHA256)
					if e != nil || id != original[x.Key] {
						t.Fatal("source exact manifest")
					}
					w := archive623want{key: x.Key, root: d.SnapshotID, size: m.TotalLength, sha: id}
					for _, c := range m.Chunks {
						d, e := decodeHexSHA256(c.SHA256)
						if e != nil {
							t.Fatal(e)
						}
						w.sums = append(w.sums, d)
					}
					all = append(all, w)
				}
			}
			// Fixed deterministic size-spread sample before observing any candidate.
			sorts := slices.Clone(all)
			slices.SortFunc(sorts, func(a, b archive623want) int {
				if a.size < b.size {
					return -1
				}
				if a.size > b.size {
					return 1
				}
				return strings.Compare(a.key, b.key)
			})
			samples := min(12, len(sorts))
			var selected []archive623want
			for i := 0; i < samples; i++ {
				selected = append(selected, sorts[i*(len(sorts)-1)/max(1, samples-1)])
			}
			var recordGold, headerGold [32]byte
			for _, arm := range []int{0, 2} {
				t.Run(fmt.Sprint(arm), func(t *testing.T) {
					archiveCut618 = arm
					path := filepath.Join(t.TempDir(), "archive.tar")
					f, e := os.Create(path)
					if e != nil {
						t.Fatal(e)
					}
					st, e := writeArchive(s, nil, roots, f, archiveOptions{codec: case1.codec, workers: 1})
					archiveCut618 = 0
					if e != nil {
						t.Fatal(e)
					}
					if e = f.Close(); e != nil {
						t.Fatal(e)
					}
					v, e := verifyArchives([]string{path})
					if e != nil || len(v) != 1 || v[0].ID != st.ID {
						t.Fatal("native exact archive verification", e)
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
					r := sha256.Sum256(a.recs)
					header, e := json.Marshal(a.hdr)
					if e != nil {
						t.Fatal(e)
					}
					hd := sha256.Sum256(header)
					if arm == 0 {
						recordGold, headerGold = r, hd
					} else if r != recordGold || hd != headerGold {
						t.Fatal("canonical archive changed")
					}
					var cold, warm []int64
					var totalCPU time.Duration
					for _, w := range selected {
						a.cache = nil
						cpu, start := cpu623(), time.Now()
						read623(t, a, w)
						totalCPU += cpu623() - cpu
						cold = append(cold, time.Since(start).Nanoseconds())
						start = time.Now()
						read623(t, a, w)
						warm = append(warm, time.Since(start).Nanoseconds())
					}
					slices.Sort(cold)
					slices.Sort(warm)
					t.Logf("actual_native family=%s codec=%d arm=%d samples=%d archive_bytes=%d data_bytes=%d cold_p50_ns=%d cold_p95_ns=%d warm_p95_ns=%d cold_cpu=%s", case1.family, case1.codec, arm, len(selected), st.ArchiveBytes, st.StoredContent, cold[len(cold)/2], cold[len(cold)*95/100], warm[len(warm)*95/100], totalCPU)
					// Original embedded portable reader, unchanged. Complete verify and an exact whole read.
					script := filepath.Join(t.TempDir(), "zs3archive.py")
					if e = os.WriteFile(script, []byte(archiveReader), 0600); e != nil {
						t.Fatal(e)
					}
					cmd := exec.Command("python", script, "verify", path)
					if msg, e := cmd.CombinedOutput(); e != nil {
						t.Fatalf("stock portable verification %v %s", e, msg)
					}
					pick := selected[len(selected)/2]
					h := sha256.New()
					cmd = exec.Command("python", script, "cat", path, "-r", pick.root, "-k", pick.key)
					cmd.Stdout = h
					var errout bytes.Buffer
					cmd.Stderr = &errout
					if e = cmd.Run(); e != nil || [32]byte(h.Sum(nil)) != pick.sha {
						t.Fatal("portable exact selected file", e, errout.String())
					}
				})
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("native source deep", e, deep.Issues)
			}
		})
	}
}

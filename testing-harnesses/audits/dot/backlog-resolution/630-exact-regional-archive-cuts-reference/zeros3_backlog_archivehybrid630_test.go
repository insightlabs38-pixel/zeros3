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
	"strings"
	"syscall"
	"testing"
	"time"
)

var archiveCut618 int

type archive630file struct {
	name string
	v    []byte
}
type archive630want struct {
	key, root string
	size      int64
	sha       [32]byte
	sums      [][32]byte
}

func cpu630() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func files630(t *testing.T, family string, version int) []archive630file {
	switch family {
	case "typescript":
		versions := []string{"2.1.1", "2.1.4"}
		f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_630_TS"), versions[version]+".tgz"))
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
		var out []archive630file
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
			out = append(out, archive630file{strings.TrimPrefix(h.Name, "package/"), body})
			total += h.Size
		}
		if total < 4<<20 {
			t.Fatal("native data volume")
		}
		return out
	case "sqlite":
		var out []archive630file
		for _, p := range []string{"4096", "16384"} {
			b, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_630_SQLITE"), fmt.Sprintf("p%s-%d.sqlite", p, version+1)))
			if e != nil {
				t.Fatal(e)
			}
			out = append(out, archive630file{"page-" + p + ".sqlite", b})
		}
		return out
	case "safetensors":
		v := []string{"base-subset.safetensors", "instruct-subset.safetensors"}[version]
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_630_TENSORS"), v))
		if e != nil {
			t.Fatal(e)
		}
		return []archive630file{{"model.safetensors", b}}
	}
	t.Fatal("unknown family")
	return nil
}
func read630(t *testing.T, a *archiveFile, w archive630want) {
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

func cutCost630(rows []archiveRow) int64 {
	var total int64
	for _, r := range rows {
		total += 512 + (r.stored+511)/512*512 + archiveRowSize
	}
	return total
}
func rows630(a *archiveFile) []archiveRow {
	var out []archiveRow
	for _, r := range a.blocks {
		if int(r.first) < a.content {
			out = append(out, r)
		}
	}
	return out
}
func end630(r archiveRow) uint64 { return r.first + uint64(r.count) }
func TestBacklogArchiveHybrid630(t *testing.T) {
	for _, csv := range []struct {
		family string
		codec  uint8
	}{{"typescript", archGzip}, {"typescript", archLZMA}, {"sqlite", archGzip}, {"sqlite", archLZMA}, {"safetensors", archGzip}} {
		t.Run(fmt.Sprintf("%s-%d", csv.family, csv.codec), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var roots []archiveRoot
			var expected []archive630want
			for version := 0; version < 2; version++ {
				prefix := fmt.Sprintf("release%d/", version)
				original := map[string][32]byte{}
				for _, f := range files630(t, csv.family, version) {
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
						t.Fatal("original source identity")
					}
					w := archive630want{key: x.Key, root: d.SnapshotID, size: m.TotalLength, sha: id}
					for _, c := range m.Chunks {
						d, e := decodeHexSHA256(c.SHA256)
						if e != nil {
							t.Fatal(e)
						}
						w.sums = append(w.sums, d)
					}
					expected = append(expected, w)
				}
			}
			var a [2]*archiveFile
			var st [2]ArchiveStats
			var encodeCPU [2]time.Duration
			for j, arm := range []int{0, 2} {
				archiveCut618 = arm
				path := filepath.Join(t.TempDir(), "archive.tar")
				f, e := os.Create(path)
				if e != nil {
					t.Fatal(e)
				}
				cpu := cpu630()
				st[j], e = writeArchive(s, nil, roots, f, archiveOptions{codec: csv.codec, workers: 1})
				encodeCPU[j] = cpu630() - cpu
				archiveCut618 = 0
				if e != nil {
					t.Fatal(e)
				}
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
				v, e := verifyArchives([]string{path})
				if e != nil || len(v) != 1 || v[0].ID != st[j].ID {
					t.Fatal("actual source archive verify", e)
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
				a[j], e = openArchive(f, fi.Size(), path)
				if e != nil {
					t.Fatal(e)
				}
			}
			ha, e := json.Marshal(a[0].hdr)
			if e != nil {
				t.Fatal(e)
			}
			hb, e := json.Marshal(a[1].hdr)
			if e != nil || !bytes.Equal(ha, hb) || !bytes.Equal(a[0].recs, a[1].recs) {
				t.Fatal("native canonical source mismatch")
			}
			x, y := rows630(a[0]), rows630(a[1])
			if len(x) == 0 || len(y) == 0 {
				t.Fatal("missing native content block vectors")
			}
			path := filepath.Join(t.TempDir(), "hybrid.tar")
			f, e := os.Create(path)
			if e != nil {
				t.Fatal(e)
			}
			aw := newArchiveWriter(f)
			for _, r := range a[0].rows {
				if r.typ == archMemberBlock && int(r.first) < a[0].content {
					continue
				}
				b, e := a[0].member(&r)
				if e != nil {
					t.Fatal(e)
				}
				if e = aw.member(r, b); e != nil {
					t.Fatal(e)
				}
			}
			var regions, alternate, stock int
			var savings int64
			start := time.Now()
			for i, j := 0, 0; i < len(x) && j < len(y); {
				if x[i].first != y[j].first {
					t.Fatal("common region start")
				}
				p, q := i+1, j+1
				for end630(x[p-1]) != end630(y[q-1]) {
					if end630(x[p-1]) < end630(y[q-1]) {
						p++
						if p > len(x) {
							t.Fatal("stock ends early")
						}
					} else {
						q++
						if q > len(y) {
							t.Fatal("group ends early")
						}
					}
				}
				cx, cy := cutCost630(x[i:p]), cutCost630(y[j:q])
				chosen := x[i:p]
				from := a[0]
				stock++
				if cy < cx {
					chosen = y[j:q]
					from = a[1]
					stock--
					alternate++
					savings += cx - cy
				}
				for _, r := range chosen {
					b, e := from.member(&r)
					if e != nil {
						t.Fatal(e)
					}
					if e = aw.member(r, b); e != nil {
						t.Fatal(e)
					}
				}
				regions++
				i, j = p, q
				if (i == len(x)) != (j == len(y)) {
					t.Fatal("common region terminal")
				}
			}
			id, e := aw.finish()
			if e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			wall := time.Since(start)
			fi, e := os.Stat(path)
			if e != nil {
				t.Fatal(e)
			}
			v, e := verifyArchives([]string{path})
			if e != nil || len(v) != 1 || v[0].ID != fmt.Sprintf("%x", id) {
				t.Fatal("complete actual native hybrid archive", e)
			}
			f, e = os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			hy, e := openArchive(f, fi.Size(), path)
			if e != nil {
				t.Fatal(e)
			}
			hh, e := json.Marshal(hy.hdr)
			if e != nil || !bytes.Equal(hh, ha) || !bytes.Equal(hy.recs, a[0].recs) {
				t.Fatal("exact hybrid canonical list/header")
			}
			if fi.Size() > min(st[0].ArchiveBytes, st[1].ArchiveBytes)+512 {
				t.Fatal("exact paid byte selection", fi.Size(), st[0].ArchiveBytes, st[1].ArchiveBytes)
			}
			samples := min(12, len(expected))
			for i := 0; i < samples; i++ {
				read630(t, hy, expected[i*(len(expected)-1)/max(1, samples-1)])
			}
			script := filepath.Join(t.TempDir(), "zs3archive.py")
			if e = os.WriteFile(script, []byte(archiveReader), 0600); e != nil {
				t.Fatal(e)
			}
			cmd := exec.Command("python", script, "verify", path)
			if msg, e := cmd.CombinedOutput(); e != nil {
				t.Fatal("original portable verifier", e, string(msg))
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("original native store deep", e, deep.Issues)
			}
			t.Logf("actual_hybrid family=%s codec=%d stock_bytes=%d group_bytes=%d hybrid_bytes=%d regions=%d choose_stock=%d choose_group=%d priced_savings=%d encode_stock_cpu=%s encode_group_cpu=%s copy_wall=%s exact_id=%x", csv.family, csv.codec, st[0].ArchiveBytes, st[1].ArchiveBytes, fi.Size(), regions, stock, alternate, savings, encodeCPU[0], encodeCPU[1], wall, id)
		})
	}
}

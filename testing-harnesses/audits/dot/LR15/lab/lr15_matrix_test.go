package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func lr15Corpus(t testing.TB, name string) []snapshotEntryV1 {
	t.Helper()
	if name == "dev" || name == "reused" || name == "disjoint" {
		n := 8192
		if name == "dev" {
			n = 768
		}
		o := make([]snapshotEntryV1, n)
		for i := range o {
			k := fmt.Sprintf("scope/long-directory-%02d/source/%08d-α雪\u2028.txt", i%14, i)
			h := fmt.Sprintf("%x", sha256.Sum256([]byte(k)))
			if name == "disjoint" {
				k = h + "/file"
			}
			if name == "reused" {
				h = fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint("reused manifest fields:", i%32))))
			}
			etag := h[:32]
			if i%19 == 0 {
				etag = "quoted-tag-" + h[:19] + ";-2"
			}
			u := fmt.Sprintf("01900000-0000-7000-8000-%012x", i+1)
			o[i] = snapshotEntryV1{Key: k, ManifestUUID: u, ManifestSHA256: h, Size: int64(i % 10431), ETag: etag, ContentType: "application/fixture"}
		}
		slices.SortFunc(o, func(a, b snapshotEntryV1) int { return strings.Compare(a.Key, b.Key) })
		return o
	}
	f, e := os.Open(filepath.Join("input", name+".jsonl"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var rows []snapshotEntryV1
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 1<<20)
	for scan.Scan() {
		var row snapshotEntryV1
		if e := json.Unmarshal(scan.Bytes(), &row); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, row)
	}
	if e := scan.Err(); e != nil {
		t.Fatal(e)
	}
	return rows
}
func lr15Desc(rows []snapshotEntryV1) snapshotDescriptorV1 {
	return snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "01900000-0000-7000-8000-000000004917", CreatedAt: time.Unix(1800048812, 0).UTC(), SourceBucket: "portable", SourcePrefix: "prefix", Entries: rows}
}
func lr15Round(n int) int { return (n + 4095) &^ 4095 }
func lr15Sizes(p lr15Pages) (int, int) {
	a, b := 0, 0
	for _, x := range p {
		a += len(x)
		b += lr15Round(len(x))
	}
	return a, b
}

func lr15Points(rows []snapshotEntryV1, n int) []string {
	out := make([]string, n)
	rng := rand.New(rand.NewPCG(15, 53))
	for i := range out {
		out[i] = rows[rng.IntN(len(rows))].Key
		if i%7 == 0 {
			out[i] += "/unoccupied-lab-marker"
		}
	}
	return out
}

type lr15Candidate struct {
	name                         string
	logical, physical, openBytes int
	point                        func(key string) (snapshotEntryV1, bool, error)
	full                         func() ([]byte, error)
	t                            *lr15Tally
}

func lr15Candidates(t testing.TB, native lr15Snapshot) []lr15Candidate {
	t.Helper()
	levelSpeed, levelBest := lr15WrapPages(native.pages, gzip.BestSpeed), lr15WrapPages(native.pages, gzip.BestCompression)
	raw, rawPhys := lr15Sizes(native.pages)
	a, b := lr15Sizes(levelSpeed)
	c, d := lr15Sizes(levelBest)
	pg, pgzip := lr15Join(native.pages, false), lr15Join(levelBest, true)
	jc, e := lr15BuildJSON(native.desc, 256)
	if e != nil {
		t.Fatal(e)
	}
	wrappers := []struct {
		name          string
		p             lr15Pages
		wrapped       bool
		logical, phys int
	}{
		{"native", native.pages, false, raw, rawPhys}, {"speed", levelSpeed, true, a, b}, {"gzip", levelBest, true, c, d}}
	var result []lr15Candidate
	for _, x := range wrappers {
		q := &lr15Tally{}
		read := lr15PageReader(x.p, x.wrapped, q)
		idx := len(native.index)
		result = append(result, lr15Candidate{x.name, idx + x.logical, lr15Round(idx) + x.phys, idx,
			func(k string) (snapshotEntryV1, bool, error) { return lr15Point(native.root, []byte(k), read) },
			func() ([]byte, error) { return lr15Full(native.index, read) }, q})
	}
	for _, x := range []struct {
		name string
		p    lr15Packed
	}{{"packed-native", pg}, {"packed-gzip", pgzip}} {
		tally := &lr15Tally{}
		read, e := lr15OpenIndex(x.p.directory, x.p.root, bytes.NewReader(x.p.body), len(x.p.body), tally)
		if e != nil {
			t.Fatal(e)
		}
		// Layout stores original snapshot header, expected directory SHA, the
		// complete page directory and bodies in one actual packed artifact.
		head := len(native.index) + len(x.p.directory) + 32
		total := head + len(x.p.body)
		result = append(result, lr15Candidate{x.name, total, lr15Round(total), head,
			func(k string) (snapshotEntryV1, bool, error) { return lr15Point(native.root, []byte(k), read) },
			func() ([]byte, error) { return lr15Full(native.index, read) }, tally})
	}
	q := &lr15Tally{}
	result = append(result, lr15Candidate{"json-block", jc.bytes(), lr15Round(jc.bytes()), 0,
		func(k string) (snapshotEntryV1, bool, error) { return jc.point(k, q) }, func() ([]byte, error) { return jc.full(q) }, q})
	return result
}

func TestLR15Matrix(t *testing.T) {
	phase := os.Getenv("LR15_PHASE")
	families := []string{"dev"}
	if phase == "holdout" {
		families = []string{"go", "kube", "python", "reused", "disjoint"}
	}
	for _, fam := range families {
		rows := lr15Corpus(t, fam)
		sizes := []int{len(rows)}
		if phase == "holdout" && len(rows) > 4096 {
			sizes = append(sizes, 4096)
			if len(rows) > 16384 {
				sizes = append(sizes, 16384)
			}
		}
		for _, n := range sizes {
			t.Run(fmt.Sprintf("%s/%d", fam, n), func(t *testing.T) {
				d := lr15Desc(rows[:n])
				stock, e := lr15Build(d)
				if e != nil {
					t.Fatal(e)
				}
				expected := d.Entries
				whole := lr15Compress(stock.plain, gzip.BestCompression)
				check, e := lr15Uncompress(whole, maxSnapshotPayload+64)
				if e != nil || !bytes.Equal(check, stock.plain) {
					t.Fatal("whole gzip exactness", e)
				}
				t.Logf("CORPUS,%s,%d,%d,%d,%d,%d,%x", fam, n, len(stock.plain), len(whole), len(stock.pages), len(stock.index), sha256.Sum256(stock.plain))
				keys := lr15Points(expected, 257)
				arms := lr15Candidates(t, stock)
				for _, x := range arms {
					raw, e := x.full()
					if e != nil || !bytes.Equal(raw, stock.plain) {
						t.Fatalf("portable bytes differ %s: %v", x.name, e)
					}
					for _, q := range keys {
						want, wok, _ := lr15BSearch(expected, q)
						got, ok, e := x.point(q)
						if e != nil || ok != wok || got != want {
							t.Fatalf("query differs on %s: %v %t %t", x.name, e, ok, wok)
						}
					}
				}
				repeats := 3
				if phase == "holdout" {
					repeats = 5
				}
				for rep := 0; rep < repeats; rep++ {
					for i := range arms {
						if rep%2 == 1 {
							i = len(arms) - 1 - i
						}
						x := arms[i]
						*x.t = lr15Tally{}
						start := time.Now()
						for _, q := range keys {
							got, ok, e := x.point(q)
							if e != nil || ok && got.Key != q {
								t.Fatal("timed exact key differs", e)
							}
						}
						read := time.Since(start)
						looked := *x.t
						*x.t = lr15Tally{}
						start = time.Now()
						v, err := x.full()
						full := time.Since(start)
						if err != nil || !bytes.Equal(v, stock.plain) {
							t.Fatal("full again", err)
						}
						t.Logf("READ,%s,%d,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d", fam, n, x.name, rep, x.logical, x.physical, x.openBytes, looked.bytes, looked.reads, read.Nanoseconds(), full.Nanoseconds(), x.t.bytes)
					}
				}
			})
		}
	}
}

package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sort"
	"strings"
	"testing"
)

type lrZipEntry struct {
	name   string
	body   []byte
	digest [32]byte
}

func lrZipEntries(t *testing.T, archive, prefix string) []lrZipEntry {
	file, e := os.Open("../../ma849/archives/" + archive + ".tar.gz")
	mustOK(t, e)
	defer file.Close()
	z, e := gzip.NewReader(file)
	mustOK(t, e)
	defer z.Close()
	tr := tar.NewReader(z)
	var entries []lrZipEntry
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		_, rel, ok := strings.Cut(h.Name, "/")
		if !ok || !strings.HasPrefix(rel, prefix) || h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > 256<<10 {
			continue
		}
		b, e := io.ReadAll(tr)
		mustOK(t, e)
		if int64(len(b)) != h.Size {
			t.Fatal("short release input")
		}
		entries = append(entries, lrZipEntry{rel, b, sha256.Sum256(b)})
	}
	if len(entries) < 8 {
		t.Fatalf("insufficient subtree entries %d", len(entries))
	}
	return entries
}
func lrZipArchive(t *testing.T, entries []lrZipEntry) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, x := range entries {
		eout, e := w.CreateHeader(&zip.FileHeader{Name: x.name, Method: zip.Store})
		mustOK(t, e)
		_, e = eout.Write(x.body)
		mustOK(t, e)
	}
	mustOK(t, w.Close())
	return buf.Bytes()
}
func lrZipPrice(t *testing.T, b []byte, priced map[[32]byte]int64, all map[[32]byte]int64) {
	c := newCDCChunker(bytes.NewReader(b))
	defer c.release()
	for {
		x, e := c.nextView()
		if e == io.EOF {
			return
		}
		mustOK(t, e)
		id := sha256.Sum256(x)
		n := priced[id]
		if n == 0 {
			n = packPriceLen(x) + packRecordBytes
			priced[id] = n
		}
		all[id] = n
	}
}
func TestLRZipCanonicalOrder(t *testing.T) {
	benches := []struct {
		name, prefix string
		releases     []string
	}{
		{"curl", "lib/", []string{"curl-8_10_1", "curl-8_15_0", "curl-8_17_0"}},
		{"nginx", "src/", []string{"release-1.26.3", "release-1.28.0", "release-1.29.4"}},
		{"jq", "src/", []string{"jq-1.6", "jq-1.7", "jq-1.8.1"}},
	}
	for f, bench := range benches {
		for _, drift := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", bench.name, drift), func(t *testing.T) {
				prices := map[[32]byte]int64{}
				var cum [3][]map[[32]byte]int64
				for version, release := range bench.releases {
					entries := lrZipEntries(t, release, bench.prefix)
					if drift {
						r := rand.New(rand.NewSource(int64(843811 + version + f*89)))
						r.Shuffle(len(entries), func(i, j int) { entries[i], entries[j] = entries[j], entries[i] })
					}
					raw := lrZipArchive(t, entries)
					t.Run(release, func(t *testing.T) {
						l := newAuthLab(t)
						l.put("s.zip", raw)
						root, can, e := l.s.repConstructCanon(l.man("s.zip"), nil, 0, nil, false)
						mustOK(t, e)
						defer can.close()
						source := l.s.newRepSource(root.Descs, nil)
						defer source.close()
						env := &repEnv{Src: source, Limits: repProdLimits}
						c, e := env.open(root.Rep)
						mustOK(t, e)
						if c.Rep.Kind != repKindZip {
							t.Fatal("not native ZIP")
						}
						table, e := readTable(c, len(c.Rep.Members)-1, zipMaxTable+16)
						mustOK(t, e)
						segs, e := zipParse(c)
						mustOK(t, e)
						var stored []int
						for i, s := range segs {
							if s.kind == zipSegStored {
								stored = append(stored, i)
							} else if s.kind != zipSegRaw {
								t.Fatal("expected only stored plus raw")
							}
						}
						if len(stored) != len(entries) {
							t.Fatal("native segment/entry count differs")
						}
						envelope, e := root.marshal()
						mustOK(t, e)
						primary, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
						mustOK(t, e)
						for arm := range 3 {
							order := make([]int, len(entries))
							for i := range order {
								order[i] = i
							}
							switch arm {
							case 1:
								sort.SliceStable(order, func(i, j int) bool { return entries[order[i]].name < entries[order[j]].name })
							case 2:
								sort.SliceStable(order, func(i, j int) bool {
									return bytes.Compare(entries[order[i]].digest[:], entries[order[j]].digest[:]) < 0
								})
							}
							index := make([]int64, len(entries))
							body := make([]byte, 0, can.Size)
							for _, orig := range order {
								index[orig] = int64(len(body))
								body = append(body, entries[orig].body...)
							}
							if int64(len(body)) != can.Size || (arm == 0 && !bytes.Equal(body, primary)) {
								t.Fatal("native canonical stream differs")
							}
							shadow := append([]zipSeg(nil), segs...)
							var positions []byte
							for i, j := range stored {
								if shadow[j].plainLen != int64(len(entries[i].body)) {
									t.Fatal("entry association differs")
								}
								shadow[j].plain = index[i]
								if arm != 0 {
									positions = binary.AppendUvarint(positions, uint64(index[i]))
								}
							}
							dst := bytes.NewBuffer(make([]byte, 0, len(raw)))
							for i := range shadow {
								r := &shadow[i]
								mustOK(t, zipWrite(r, bytes.NewReader(body), 0, r.outLen, dst))
							}
							if !bytes.Equal(dst.Bytes(), raw) {
								t.Fatal("shadow exact ZIP replay differs")
							}
							costs := map[[32]byte]int64{}
							lrZipPrice(t, body, prices, costs)
							meta := append(append(append([]byte(nil), envelope...), table...), positions...)
							lrZipPrice(t, meta, prices, costs)
							cum[arm] = append(cum[arm], costs)
							t.Logf("LRZIP fixture=%s family=%s drift=%v entries=%d arm=%d plaintext=%d position=%d exact=%x", release, bench.name, drift, len(entries), arm, len(body), len(positions), sha256.Sum256(raw))
						}
					})
				}
				for _, k := range []int{1, 2, 3} {
					for arm := range 3 {
						if len(cum[arm]) != 3 {
							t.Fatal("incomplete exact history")
						}
						kept := map[[32]byte]int64{}
						for _, set := range cum[arm][3-k:] {
							for d, n := range set {
								kept[d] = n
							}
						}
						var paid int64
						for _, n := range kept {
							paid += n
						}
						t.Logf("LRZIP family=%s drift=%v keep=%d arm=%d estimated=%d unique=%d", bench.name, drift, k, arm, paid, len(kept))
					}
				}
			})
		}
	}
}

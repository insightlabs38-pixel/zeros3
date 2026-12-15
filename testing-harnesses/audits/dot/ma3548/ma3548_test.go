package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma3548Members(t *testing.T, archive string, cmake bool) map[string][]byte {
	t.Helper()
	f, e := os.Open(archive)
	mustOK(t, e)
	defer f.Close()
	gz, e := gzip.NewReader(f)
	mustOK(t, e)
	defer gz.Close()
	tr := tar.NewReader(gz)
	out := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		_, n, ok := strings.Cut(h.Name, "/")
		if !ok || h.Typeflag != tar.TypeReg || h.Size < 4096 || h.Size > (96<<10) {
			continue
		}
		if cmake {
			if !strings.HasPrefix(n, "Source/") || !strings.HasSuffix(n, ".cxx") {
				continue
			}
		} else if !strings.HasPrefix(n, "lib/") || !strings.HasSuffix(n, ".c") {
			continue
		}
		b, e := io.ReadAll(io.LimitReader(tr, h.Size+1))
		mustOK(t, e)
		if int64(len(b)) != h.Size {
			t.Fatal("archive member mismatch")
		}
		out[n] = b
	}
	return out
}

func TestMA3548NativeAgeStorageTradeoff(t *testing.T) {
	useLooseLayout(t, "actual loose physical block measurement")
	for _, cmake := range []bool{false, true} {
		t.Run(fmt.Sprint(cmake), func(t *testing.T) {
			var files []string
			folder := os.Getenv("MA3548_CURL")
			for i := 19; i <= 24; i++ {
				files = append(files, fmt.Sprintf("curl-8.%d.0.tar.gz", i))
			}
			if cmake {
				folder = os.Getenv("MA3548_CMAKE")
				files = []string{"cmake-4.2.3.tar.gz", "cmake-4.3.5.tar.gz", "cmake-4.3.6.tar.gz"}
			}
			var corpus []map[string][]byte
			for _, file := range files {
				corpus = append(corpus, ma3548Members(t, filepath.Join(folder, file), cmake))
			}
			var keys []string
			for k := range corpus[0] {
				good := true
				for _, rev := range corpus[1:] {
					if rev[k] == nil {
						good = false
						break
					}
				}
				if good {
					keys = append(keys, k)
				}
			}
			slices.Sort(keys)
			if len(keys) < 72 {
				t.Fatal("incomplete common release cohort")
			}
			sample := make([]string, 0, 72)
			for i := 0; i < 72; i++ {
				sample = append(sample, keys[i*len(keys)/72])
			}
			rounds := 3
			if os.Getenv("MA3548_RACE") == "1" {
				rounds = 1
			}
			for r := 0; r < rounds; r++ {
				for _, mode := range []int{r % 2, 1 - r%2} {
					t.Run(fmt.Sprintf("%d/%d", r, mode), func(t *testing.T) {
						dir := t.TempDir()
						s := b4OpenMaint(t, dir)
						defer func() {
							if s != nil {
								mustOK(t, s.Close())
							}
						}()
						mustOK(t, s.CreateBucket("active"))
						mustOK(t, s.CreateBucket("retained"))
						type row struct {
							bucket, key, id string
							release         int
							data            []byte
							sums            [][32]byte
						}
						var eligible, keep []row
						refs := map[[32]byte]int{}
						blocks := map[[32]byte]int64{}
						for ver, v := range corpus {
							reps := 1
							if ver == len(corpus)-2 {
								reps = 4
							}
							target := "active"
							if ver == len(corpus)-1 {
								target = "retained"
							}
							for rep := 0; rep < reps; rep++ {
								for i, p := range sample {
									key := fmt.Sprintf("history/%03d/%03d/%03d", ver, rep, i)
									id, e := s.CreateMultipartUpload(target, key, "application/octet-stream", nil)
									mustOK(t, e)
									_, e = s.UploadPart(target, key, id, 1, v[p])
									mustOK(t, e)
									parts, e := s.ListParts(target, key, id)
									mustOK(t, e)
									if len(parts) != 1 {
										t.Fatal("fixture did not persist one part")
									}
									x := row{bucket: target, key: key, id: id, release: ver, data: v[p]}
									for _, ref := range parts[0].chunks {
										id, e := decodeHexSHA256(ref.SHA256)
										mustOK(t, e)
										if blocks[id] == 0 {
											st, e := os.Stat(s.chunkPath(id))
											mustOK(t, e)
											blocks[id] = st.Sys().(*syscall.Stat_t).Blocks * 512
											if blocks[id] <= 0 {
												t.Fatal("fixture needs physically allocated loose chunks")
											}
										}
										refs[id]++
										x.sums = append(x.sums, id)
									}
									if target == "retained" {
										keep = append(keep, x)
									} else {
										eligible = append(eligible, x)
									}
								}
							}
						}
						rand.New(rand.NewPCG(uint64(354800+r), 94)).Shuffle(len(eligible), func(i, j int) { eligible[i], eligible[j] = eligible[j], eligible[i] })
						if mode == 1 {
							slices.SortStableFunc(eligible, func(a, b row) int { return a.release - b.release })
						}
						var predicted, logical int64
						chosenOldest := 0
						for _, x := range eligible[:128] {
							logical += int64(len(x.data))
							if x.release == 0 {
								chosenOldest++
							}
							for _, sum := range x.sums {
								refs[sum]--
							}
							mustOK(t, s.AbortMultipartUpload(x.bucket, x.key, x.id))
						}
						for sum, k := range refs {
							if k == 0 {
								predicted += blocks[sum]
							}
						}
						opt := b4Opts()
						opt.Repack = false
						rep, e := s.maintainOnline(t.Context(), opt)
						mustOK(t, e)
						if !rep.LiveSetOK {
							t.Fatal("maintenance did not produce a verified live set")
						}
						mustOK(t, s.Close())
						s = nil
						s = b4OpenMaint(t, dir)
						var actual int64
						for sum, k := range refs {
							_, e := os.Stat(s.chunkPath(sum))
							if os.IsNotExist(e) {
								actual += blocks[sum]
								if k != 0 {
									t.Fatal("retained part chunk was reclaimed")
								}
							} else {
								mustOK(t, e)
								if k == 0 {
									t.Fatal("unshared old part chunk was not reclaimed")
								}
							}
						}
						for _, x := range keep {
							parts, e := s.ListParts(x.bucket, x.key, x.id)
							mustOK(t, e)
							if len(parts) != 1 {
								t.Fatal("protected upload part missing")
							}
							var got []byte
							for _, sum := range x.sums {
								v, e := s.casRead(sum)
								mustOK(t, e)
								got = append(got, v...)
							}
							if !bytes.Equal(got, x.data) {
								t.Fatal("protected release part changed")
							}
						}
						if actual != predicted {
							t.Fatalf("physical vs last-reference accounting differs: %d %d", actual, predicted)
						}
						t.Logf("MA3548 price cmake=%t r=%d mode=%d eligible=%d protected=%d oldest=%d logical=%d allocatedFreed=%d", cmake, r, mode, len(eligible), len(keep), chosenOldest, logical, actual)
					})
				}
			}
		})
	}
	t.Log("MA3548 exact: actual part lifecycle, full-CAS last references and physically reclaimed loose blocks")
}

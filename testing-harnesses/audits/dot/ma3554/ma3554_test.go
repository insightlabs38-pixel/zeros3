package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func ma3550Members(t *testing.T, archive string, cmake bool) map[string][]byte {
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

func TestMA3554PhysicalExpiryComposition(t *testing.T) {
	useLooseLayout(t, "actual loose physical block measurement")
	defer ma3550Age.Store(false)
	defer ma3528ExpiryWidth.Store(0)
	for _, cmake := range []bool{false, true} {
		t.Run(fmt.Sprint(cmake), func(t *testing.T) {
			var files []string
			folder := os.Getenv("MA3554_CURL")
			for i := 19; i <= 24; i++ {
				files = append(files, fmt.Sprintf("curl-8.%d.0.tar.gz", i))
			}
			if cmake {
				folder = os.Getenv("MA3554_CMAKE")
				files = []string{"cmake-4.2.3.tar.gz", "cmake-4.3.5.tar.gz", "cmake-4.3.6.tar.gz"}
			}
			var corpus []map[string][]byte
			for _, file := range files {
				corpus = append(corpus, ma3550Members(t, filepath.Join(folder, file), cmake))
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
			rounds := 5
			if os.Getenv("MA3554_RACE") == "1" {
				rounds = 1
			}
			var freedByAge [5][2]int64
			for r := 0; r < rounds; r++ {
				for _, xmode := range []int{0, 1, 4, 2, 3} {
					mode := (r + xmode) % 5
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
						now := time.Now().UTC().Truncate(24 * time.Hour)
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
									id, e := s.createMultipartUpload(target, key, "application/octet-stream", nil, now.AddDate(0, 0, -20+ver).Add(time.Duration(rep*1000+i)*time.Nanosecond))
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
						age := mode == 1 || mode == 3
						ma3550Age.Store(age)
						width := int32(1)
						if mode == 2 || mode == 3 {
							width = 16
						}
						ma3528ExpiryWidth.Store(width)
						ma3550LockedNS.Store(0)
						ma3550Sorted.Store(0)
						opt := b4Opts()
						opt.Repack = false
						opt.MultipartExpiry = &multipartExpiryRule{Bucket: "active", Prefix: "history/", Days: 2}
						nowPass := time.Now()
						originalFault := testJournalFault
						defer func() { testJournalFault = originalFault }()
						var syncs atomic.Int64
						testJournalFault = func(point string, _ int) (int, error) {
							if point == faultJournalSync {
								syncs.Add(1)
							}
							return 0, nil
						}
						rep, e := s.maintainOnline(t.Context(), opt)
						testJournalFault = originalFault
						elapsed := time.Since(nowPass).Nanoseconds()
						mustOK(t, e)
						if !rep.LiveSetOK || rep.ExpiredUploads != 128 {
							t.Fatalf("real expiry did not publish exactly 128: %+v", rep)
						}
						var predicted, logical int64
						chosenOldest, n := 0, 0
						s.mu.Lock()
						for _, x := range eligible {
							if _, exists := s.uploads[x.id]; !exists {
								n++
								logical += int64(len(x.data))
								if x.release == 0 {
									chosenOldest++
								}
								for _, id := range x.sums {
									refs[id]--
								}
							}
						}
						s.mu.Unlock()
						if n != 128 || age && (chosenOldest != 72 || ma3550Sorted.Load() != 1) {
							t.Fatalf("bad selected roster: %d oldest=%d", n, chosenOldest)
						}
						for id, k := range refs {
							if k == 0 {
								predicted += blocks[id]
							}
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
						t.Logf("MA3554 price cmake=%t r=%d mode=%d eligible=%d protected=%d oldest=%d logical=%d allocatedFreed=%d elapsed=%d lockNS=%d syncs=%d", cmake, r, mode, len(eligible), len(keep), chosenOldest, logical, actual, elapsed, ma3550LockedNS.Load(), syncs.Load())
						if age {
							freedByAge[r][mode/2] = actual
						}
					})
				}
			}
			for r := 0; r < rounds; r++ {
				if freedByAge[r][0] != freedByAge[r][1] {
					t.Fatalf("grouped append changed age cohort's actual physical result: %v", freedByAge[r])
				}
			}
		})
	}
	probe := &Store{uploads: map[string]*multipartUpload{}}
	for i := 0; i < 4100; i++ {
		id := fmt.Sprint(i)
		probe.uploads[id] = &multipartUpload{uploadID: id, bucket: "active", key: "history/q", createdAt: time.Unix(1735689600, 0)}
	}
	ma3550Age.Store(true)
	ma3550Sorted.Store(0)
	if all := probe.eligibleMultipartExpiry(&multipartExpiryRule{Bucket: "active", Prefix: "history/", Days: 2}, time.Unix(1760000000, 0), 128); len(all) != 128 || ma3550Sorted.Load() != 0 {
		t.Fatal("wide guard must not rank a large roster")
	}
	t.Log("MA3554 exact: identical physical reclaim under both age arms and all expiry/last-reference checks")
}

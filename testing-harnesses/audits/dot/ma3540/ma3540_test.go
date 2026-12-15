package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func ma3528Fixture(t *testing.T, s *Store, now time.Time, n int) (map[string]string, *multipartExpiryRule) {
	t.Helper()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("outside"))
	ids := map[string]string{}
	put := func(bucket, key string, at time.Time) {
		id, e := s.createMultipartUpload(bucket, key, "application/octet-stream", nil, at)
		mustOK(t, e)
		ids[bucket+"/"+key] = id
	}
	cutoff := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -2)
	for i := 0; i < n; i++ {
		put("b", fmt.Sprintf("tmp/old-%04d", i), cutoff.Add(-time.Minute))
	}
	put("b", "tmp/boundary", cutoff)
	put("b", "tmp/young", cutoff.Add(time.Second))
	put("b", "keep/old", cutoff.Add(-time.Minute))
	put("outside", "tmp/old", cutoff.Add(-time.Minute))
	return ids, &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}
}

func TestMA3540ExpiryAndWholeGC(t *testing.T) {
	useLooseLayout(t, "price real loose-part reclamation")
	defer ma3528ExpiryWidth.Store(0)
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			var results [2][4]int
			for arm, width := range []int32{1, 16} {
				t.Run(fmt.Sprint(width), func(t *testing.T) {
					ma3528ExpiryWidth.Store(width)
					dir := t.TempDir()
					s := b4OpenMaint(t, dir)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					now := time.Now().UTC().Truncate(24 * time.Hour)
					ids, rule := ma3528Fixture(t, s, now, 130)
					keys := make([]string, 0, len(ids))
					for name := range ids {
						keys = append(keys, name)
					}
					slices.Sort(keys)
					retained := map[string][]byte{}
					protected := map[[32]byte]bool{}
					refs := map[string][][32]byte{}
					shared := genRandomBytes(354099, 20<<10)
					for i, key := range keys {
						bucket, name, _ := strings.Cut(key, "/")
						data := genRandomBytes(int64(354000+i), 20<<10)
						if i%17 == 0 || key == "b/tmp/young" {
							data = shared
						}
						_, e := s.UploadPart(bucket, name, ids[key], 1, data)
						mustOK(t, e)
						ls, e := s.ListParts(bucket, name, ids[key])
						mustOK(t, e)
						if len(ls) != 1 {
							t.Fatal("fixture must contain a real part")
						}
						alive := !strings.HasPrefix(key, "b/tmp/old-")
						if alive {
							retained[key] = data
						}
						for _, ref := range ls[0].chunks {
							sum, e := decodeHexSHA256(ref.SHA256)
							mustOK(t, e)
							refs[key] = append(refs[key], sum)
							if alive {
								protected[sum] = true
							}
						}
					}
					opt := b4Opts()
					opt.MultipartExpiry = rule
					opt.Repack = false
					var elapsed int64
					for _, want := range []int{128, 2} {
						st := time.Now()
						got, e := s.maintainOnline(t.Context(), opt)
						elapsed += time.Since(st).Nanoseconds()
						mustOK(t, e)
						if got.ExpiredUploads != want || !got.LiveSetOK {
							t.Fatalf("whole maintenance outcome: %+v", got)
						}
					}
					mustOK(t, s.Close())
					s = nil
					s = b4OpenMaint(t, dir)
					old := map[[32]byte]bool{}
					absent := 0
					for key, bodies := range refs {
						bucket, name, _ := strings.Cut(key, "/")
						if data, ok := retained[key]; ok {
							p, e := s.ListParts(bucket, name, ids[key])
							mustOK(t, e)
							if len(p) != 1 {
								t.Fatal("protected part missing")
							}
							var observed []byte
							for _, id := range bodies {
								x, e := s.casRead(id)
								mustOK(t, e)
								observed = append(observed, x...)
							}
							if !bytes.Equal(observed, data) {
								t.Fatal("protected shared part changed")
							}
						} else {
							if _, e := s.ListParts(bucket, name, ids[key]); !errors.Is(e, errNoSuchUpload) {
								t.Fatal("expired part still addressable")
							}
							for _, id := range bodies {
								if old[id] || protected[id] {
									continue
								}
								old[id] = true
								if _, e := s.casStat(id); os.IsNotExist(e) {
									absent++
								} else {
									mustOK(t, e)
								}
							}
						}
					}
					results[arm] = [4]int{absent, len(old), len(protected), len(retained)}
					t.Logf("MA3540 price j2=%t width=%d ns=%d deadChunks=%d examined=%d keptChunks=%d keptUploads=%d", layout == "j2", width, elapsed, absent, len(old), len(protected), len(retained))
				})
			}
			if results[0] != results[1] || results[0][0] == 0 {
				t.Fatalf("real reclamation differs or was unexercised: %v", results)
			}
		})
	}
	t.Log("MA3540 exact: whole maintenance expiry and reclaimed loose chunks with protected shared data")
}

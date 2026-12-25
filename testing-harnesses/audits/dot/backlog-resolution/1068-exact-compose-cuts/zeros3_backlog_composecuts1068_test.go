package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogComposeCuts1068(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1068_ROOT")
	corp := [][]string{{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"}, {"elf116-corpus/zstd-1.5.5.elf", "elf116-corpus/zstd-1.5.6.elf", "elf116-corpus/zstd-1.5.7.elf"}, {"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}}
	for fi, files := range corp {
		t.Run(fmt.Sprint(fi), func(t *testing.T) {
			ds := make(map[string][]byte)
			keys := make(map[string]string)
			for i, p := range files {
				b, e := os.ReadFile(filepath.Join(w, p))
				if e != nil {
					t.Fatal(e)
				}
				id := fmt.Sprintf("%x", sha256.Sum256(b))
				ds[id] = b
				keys[id] = fmt.Sprint(i)
				t.Logf("source %s sha=%s bytes=%d", p, id, len(b))
			}
			put := func(dir string) *Store {
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				for i := range files {
					key := fmt.Sprint(i)
					for id, k := range keys {
						if k == key {
							if _, e = s.PutObject("b", k, ds[id], "", nil); e != nil {
								t.Fatal(e)
							}
						}
					}
				}
				return s
			}
			dir := t.TempDir()
			ret := put(dir)
			defer func() {
				if ret != nil {
					ret.Close()
				}
			}()
			ctrlDir := t.TempDir()
			stock := put(ctrlDir)
			defer func() {
				if stock != nil {
					stock.Close()
				}
			}()
			type footprint struct{ total, payload int64 }
			measure := func(dir string) footprint {
				var f footprint
				err := filepath.WalkDir(dir, func(path string, ent fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					if ent.Type().IsRegular() {
						st, e := ent.Info()
						if e != nil {
							return e
						}
						f.total += st.Size()
						if rel, e := filepath.Rel(dir, path); e == nil && len(rel) > 7 && rel[:7] == "chunks/" {
							f.payload += st.Size()
						}
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				return f
			}
			settle := func(sp **Store, dir string) footprint {
				(*sp).Close()
				*sp = nil
				if _, e := gcCollect(dir, true); e != nil {
					t.Fatal(e)
				}
				if _, e := repackStore(dir, repackOptions{Tier: "all", TargetBytes: 16 << 20, MaxLivePercent: 100, Compress: true}); e != nil {
					t.Fatal(e)
				}
				if _, e := gcCollect(dir, true); e != nil {
					t.Fatal(e)
				}
				newStore, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				*sp = newStore
				v, e := newStore.Verify(true)
				if e != nil || !v.OK() {
					t.Fatalf("settled deep %+v %v", v, e)
				}
				return measure(dir)
			}

			p := AuthPolicy{Order: "oldest", AllowDelta: true, AllowRep: false, Strategy: "forced", NoZN7: true, MaxBases: 1, Candidates: 4, MaxDepth: 2, MinSaving: .05, Apply: true, Workers: 1}
			start := time.Now()
			rep, e := ret.AuthorityMigrate(p)
			if e != nil {
				t.Fatal(e)
			}
			st, e := ret.AuthorityStatus()
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("composecuts1068 migration family=%d admitted=%d records=%d byform=%v added=%d cdc=%d ns=%d", fi, rep.Admitted, st.Records, st.ByForm, rep.AddedBytes, rep.CDCBytes, time.Since(start))
			priorStock := settle(&stock, ctrlDir)
			priorRet := settle(&ret, dir)
			st, e = ret.AuthorityStatus()
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("settled baseline ordinary=%+v delta=%+v records=%d byform=%v", priorStock, priorRet, st.Records, st.ByForm)
			targets := 0
			views := map[string][]byte{}
			for _, plan := range rep.Plans {
				t.Logf("plan sha=%s form=%s bases=%v added=%d cdc=%d reason=%s", plan.SHA, plan.Form, plan.Bases, plan.AddedBytes, plan.CDCBytes, plan.Reason)
				if plan.Form != "delta" {
					continue
				}
				want, ok := ds[plan.SHA]
				if !ok {
					t.Fatal("unexpected target")
				}
				key := keys[plan.SHA]
				targets++
				// Exact recorded chunk boundaries from the conventional source, before retirement.
				_, man, e := stock.HeadObject("b", key)
				if e != nil {
					t.Fatal(e)
				}
				if len(man.Chunks) < 4 {
					t.Fatal("need multiple recorded ranges")
				}
				var rng []ComposeRange
				var ops []xdOp
				var expected []byte
				offset := int64(0)
				source := 0
				for j, c := range man.Chunks {
					n := c.Length
					if j%3 == 1 {
						length := n
						rng = append(rng, ComposeRange{Source: &source, Offset: offset, Length: &length})
						ops = append(ops, xdOp{tpos: int64(len(expected)), n: n, base: 0, off: offset})
						expected = append(expected, want[offset:offset+n]...)
					}
					offset += n
				}
				if len(expected) == 0 || offset != int64(len(want)) {
					t.Fatal("range geometry")
				}
				for _, arm := range []struct {
					name  string
					sp    **Store
					dir   string
					prior *footprint
				}{{"ordinary", &stock, ctrlDir, &priorStock}, {"delta", &ret, dir, &priorRet}} {
					dest := "view-" + key
					size := int64(len(expected))
					sha := fmt.Sprintf("%x", sha256.Sum256(expected))
					req := ComposeRequest{Bucket: "b", Key: dest, Sources: []ComposeSource{{Bucket: "b", Key: key}}, Ranges: rng, Size: &size, SHA256: sha, CutAtRanges: true}
					start = time.Now()
					var r ComposeResult
					mode := "ordinary"
					if arm.name == "delta" {
						store := *arm.sp
						srcSHA, targetSHA := sha256.Sum256(want), sha256.Sum256(expected)
						src, e := store.authLoad(srcSHA)
						if e != nil || src == nil {
							t.Fatalf("source record %v", e)
						}
						if src.Depth+1 <= 2 {
							if _, _, e := store.HeadObject("b", dest); !errors.Is(e, errNoSuchKey) {
								t.Fatal("destination not empty")
							}
							blob, refs, e := xdEncodeOps([]xdSrc{{sha: srcSHA, data: want}}, ops, expected, 128<<10)
							if e != nil {
								t.Fatal(e)
							}
							if len(refs) != 1 || refs[0].SHA != srcSHA {
								t.Fatal("immutable source identity")
							}
							opDone := store.beginOp()
							rec := &authRecord{SHA: targetSHA, Size: int64(len(expected)), Gen: 1, Form: authFormDelta, Depth: src.Depth + 1, Bases: refs, Sketch: authFeatures(expected, 16)}
							rec.Pieces, e = store.authWritePieces(context.Background(), blob)
							if e != nil {
								opDone()
								t.Fatal(e)
							}
							// Existing native declared-source proof/price sink computes exact whole
							// content and the manifest's conventional list without publishing payload.
							var obj declaredObject
							obj.size = rec.Size
							wire, e := rec.marshal()
							if e != nil {
								opDone()
								t.Fatal(e)
							}
							cost := int64(len(blob)+len(wire)) + int64(len(rec.Pieces))*packRecordBytes
							price := &priceSink{need: (cost + srcMinSaving) * 10 / 9, seen: map[[32]byte]struct{}{}}
							// Each source piece here is exactly one source manifest chunk. Its
							// native source end therefore coincides with the piece end.
							cutReader := &composeReader{}
							for _, op := range ops {
								cutReader.pieces = append(cutReader.pieces, composePiece{at: op.tpos, n: op.n})
							}
							if e = store.proveIntoCuts1068(context.Background(), rec, nil, price, &obj, cutReader.cut); e != nil {
								opDone()
								t.Fatal("existing virtual whole proof", e)
							}
							if e = store.authCheckClosure(rec); e != nil {
								opDone()
								t.Fatal(e)
							}
							if price.sum > price.need {
								if e = store.authPublish(rec); e != nil {
									opDone()
									t.Fatal(e)
								}
								// Identical existing source-handler's normal conditional journal publication
								// helper, invoked locally on the already independently proved body.
								man := buildManifestV1FromRefs(obj.chunks, obj.size, targetSHA, hex.EncodeToString(obj.md5[:]), "application/octet-stream", nil)
								_, stockMan, e := stock.HeadObject("b", dest)
								if e != nil || !slices.Equal(man.Chunks, stockMan.Chunks) || man.ETag != stockMan.ETag || man.ObjectSHA256 != stockMan.ObjectSHA256 || man.TotalLength != stockMan.TotalLength || man.ContentType != stockMan.ContentType {
									opDone()
									t.Fatalf("exact cut manifest %v chunks=%d/%d ETag %s/%s", e, len(man.Chunks), len(stockMan.Chunks), man.ETag, stockMan.ETag)
								}
								t.Logf("composecuts1068 exact_cut_manifest family=%d key=%s chunks=%d etag=%s", fi, key, len(man.Chunks), man.ETag)
								srv := &Server{store: store}
								w := httptest.NewRecorder()
								ack, ok := srv.commitSyncManifest(w, syncCommitRequest{Bucket: "b", Key: dest, ExpectAbsent: true}, man, true)
								if !ok || ack.Size != size {
									opDone()
									t.Fatalf("native root publication %d %s", w.Code, w.Body.String())
								}
								mode = "direct-archive-reference"
								r.Size = ack.Size
								t.Logf("composecuts1068 direct source=%s target_len=%d envelope=%d record=%d source_depth=%d prospective_price_lowerbound=%d need=%d", key, len(expected), len(blob), len(wire), src.Depth, price.sum, price.need)
							}
							opDone()
						} else {
							mode = "held-depth"
						}
					}
					if mode != "direct-archive-reference" {
						r, e = (*arm.sp).Compose(context.Background(), req)
						if e != nil {
							t.Fatal(e)
						}
					}
					t.Logf("composecuts1068 actual_path family=%d key=%s arm=%s path=%s", fi, key, arm.name, mode)
					_, actual, e := (*arm.sp).GetObject("b", dest)
					if e != nil || !bytes.Equal(actual, expected) {
						t.Fatalf("view %s exact read %v", arm.name, e)
					}
					_, view, e := (*arm.sp).HeadObject("b", dest)
					if e != nil {
						t.Fatal(e)
					}
					var referenced int64
					orig := map[string]bool{}
					for _, c := range man.Chunks {
						orig[c.SHA256] = true
					}
					for _, c := range view.Chunks {
						if orig[c.SHA256] {
							referenced += c.Length
						}
					}
					t.Logf("composecuts1068 family=%d source=%s form=%s chunks=%d view_%s bytes=%d reused=%d original_chunk_bytes=%d new_chunk_identity_bytes=%d ns=%d", fi, key, plan.Form, len(rng), arm.name, len(expected), r.Reused, referenced, int64(len(expected))-referenced, time.Since(start))
					v, e := (*arm.sp).Verify(true)
					if e != nil || !v.OK() {
						t.Fatalf("deep %s %+v %v", arm.name, v, e)
					}
					before := *arm.prior
					after := settle(arm.sp, arm.dir)
					*arm.prior = after
					_, reopened, e := (*arm.sp).GetObject("b", dest)
					if e != nil || !bytes.Equal(reopened, expected) {
						t.Fatalf("settled view %s %v", arm.name, e)
					}
					t.Logf("settled physical family=%d key=%s mode=%s before_total=%d after_total=%d added_total=%d before_chunkfiles=%d after_chunkfiles=%d added_chunkfiles=%d", fi, key, arm.name, before.total, after.total, after.total-before.total, before.payload, after.payload, after.payload-before.payload)

				}

				views["view-"+key] = append([]byte(nil), expected...)
			}
			// Delete only our local current source keys; historical roots are untouched.
			for _, arm := range []struct {
				sp  **Store
				dir string
			}{{&stock, ctrlDir}, {&ret, dir}} {
				for name := range views {
					key := name[len("view-"):]
					if e := (*arm.sp).DeleteObject("b", key); e != nil {
						t.Fatal(e)
					}
				}
				_ = settle(arm.sp, arm.dir)
				for name, expected := range views {
					_, got, e := (*arm.sp).GetObject("b", name)
					if e != nil || !bytes.Equal(got, expected) {
						t.Fatalf("after delete %s %v", name, e)
					}
				}
			}
			t.Logf("composecuts1068 family=%d delta_targets=%d", fi, targets)
			// Preserve non-admission as evidence; do not fabricate a successful delta.
		})
	}
}

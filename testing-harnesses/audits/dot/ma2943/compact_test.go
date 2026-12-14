package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma2943Body(i int) []byte {
	var p [256]byte
	binary.LittleEndian.PutUint64(p[:8], uint64(i))
	for j := 8; j < len(p); j++ {
		p[j] = byte((j*29 + i*37) & 255)
	}
	return p[:]
}
func TestMA2943NoRows(t *testing.T) {
	const keys = 64
	const generations = 384
	for _, lane := range []string{"history", "unrelated"} {
		t.Run(lane, func(t *testing.T) {
			parent, e := os.MkdirTemp(filepath.Join("..", "tmp"), "zero-rows-clean-ext4.")
			mustOK(t, e)
			defer os.RemoveAll(parent)
			var fs syscall.Statfs_t
			mustOK(t, syscall.Statfs(parent, &fs))
			if fs.Type != 0xef53 {
				t.Fatal("ext4 required")
			}
			root := filepath.Join(parent, "seed")
			st, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, st.CreateBucket("audit"))
			ids := make([][32]byte, keys)
			records := make([]authRecord, keys)
			for i := range keys {
				key := fmt.Sprintf("k/%04d", i)
				body := ma2943Body(i)
				ids[i] = sha256.Sum256(body)
				_, e := st.PutObject("audit", key, body, "application/octet-stream", nil)
				mustOK(t, e)
				r, _, e := st.HeadObject("audit", key)
				mustOK(t, e)
				m, e := st.readVerifiedManifest(r.manifestUUID, r.manifestSHA256)
				mustOK(t, e)
				pieces, e := chunkPieces(m)
				mustOK(t, e)
				records[i] = authRecord{SHA: ids[i], Size: m.TotalLength, Form: authFormPin, Pieces: pieces}
			}
			for gen := 1; gen <= generations; gen++ {
				for i := range records {
					next := records[i]
					next.Gen = uint64(gen)
					mustOK(t, st.authPublish(&next))
				}
			}
			if lane == "unrelated" {
				for i := range 4096 {
					b := ma2943Body(10000 + i)
					key := fmt.Sprintf("u/%04d", i)
					_, e := st.PutObject("audit", key, b, "application/octet-stream", nil)
					mustOK(t, e)
					obj, _, e := st.HeadObject("audit", key)
					mustOK(t, e)
					m, e := st.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
					mustOK(t, e)
					ps, e := chunkPieces(m)
					mustOK(t, e)
					mustOK(t, st.authPublish(&authRecord{SHA: sha256.Sum256(b), Size: m.TotalLength, Gen: 1, Form: authFormPin, Pieces: ps}))
				}
			}
			dir := st.agDir()
			mustOK(t, st.authRetireMany(ids[:16], false))
			mustOK(t, st.Close())
			backup := filepath.Join(parent, "groups-copy")
			mustOK(t, os.CopyFS(backup, os.DirFS(dir)))
			source := hashTree(t, dir)
			var expected AGReport
			var wantTree string
			signed := 0
			for pair := range 1 {
				for order := range 1 {
					mustOK(t, os.RemoveAll(dir))
					mustOK(t, os.CopyFS(dir, os.DirFS(backup)))
					if hashTree(t, dir) != source {
						t.Fatal("mismatched victim trees")
					}
					v, e := OpenStore(root)
					mustOK(t, e)
					mustOK(t, v.agRefresh())
					z := &v.auth.ag
					eligible := 0
					func() {
						z.mu.RLock()
						defer z.mu.RUnlock()
						for _, g := range z.groups {
							if g.live == 0 && g.sealed && len(g.damaged) == 0 {
								b, e := io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
								mustOK(t, e)
								if !agValidateSealedVictim(b, g.frameBytes) || agValidateSealedVictim(b[:len(b)-1], g.frameBytes) || agValidateSealedVictim(b, g.frameBytes+1) {
									t.Fatal("ordinary CRC/sealed-bounds control differed", lane, g.seq)
								}
								eligible++
							}
						}
					}()
					if eligible == 0 {
						t.Fatal("no complete, sealed zero-current-frame victims", lane)
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := df72CPU(), time.Now()
					rep, e := v.agCompact(false)
					cpu, wall := df72CPU()-c, time.Since(w)
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if rep.Compacted == 0 {
						t.Fatal("no native compacted groups", lane)
					}
					tree := hashTree(t, dir)
					if pair == 0 && order == 0 {
						expected, wantTree = rep, tree
					} else if !reflect.DeepEqual(expected, rep) || wantTree != tree {
						t.Fatal("changed actual compaction result", rep, expected, tree)
					}
					if pair < 2 {
						for _, k := range ids[:16] {
							r, e := v.authLoad(k)
							mustOK(t, e)
							if r != nil {
								t.Fatal("retirement changed", r.Gen)
							}
						}
						svr, signer := newTestServerAndSignerFor(t, v)
						for j := range 24 {
							i := 16 + (j*11+7)%(keys-16)
							p, r, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/k/%04d", i), nil)
							p.Header.Set("Range", "bytes=7-70")
							signTestRequest(t, p, signer, r, q, nil, time.Now(), nil)
							dst := httptest.NewRecorder()
							svr.ServeHTTP(dst, p)
							if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2943Body(i)[7:71]) {
								t.Fatal("signed survivor changed", i)
							}
							signed++
						}
					}
					if pair < 2 && lane == "unrelated" {
						svr, signer := newTestServerAndSignerFor(t, v)
						for j := range 12 {
							i := (j*683 + 72) % 4096
							p, r, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/u/%04d", i), nil)
							p.Header.Set("Range", "bytes=7-70")
							signTestRequest(t, p, signer, r, q, nil, time.Now(), nil)
							dst := httptest.NewRecorder()
							svr.ServeHTTP(dst, p)
							if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2943Body(10000 + i)[7:71]) {
								t.Fatal("signed unrelated survivor changed", i)
							}
							signed++
						}
					}

					mustOK(t, v.Close())
					t.Logf("MA2943 lane=%s eligible=%d cpu=%d wall=%d alloc=%d", lane, eligible, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			t.Logf("MA2943 exact lane=%s signed=%d groups=%d tree=%s", lane, signed, expected.Compacted, wantTree)
		})
	}
}

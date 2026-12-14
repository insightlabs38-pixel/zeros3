package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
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

func ma2906Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2906SpotlessCompaction(t *testing.T) {
	const n = 24000
	if !agWanted || agTargetBytes != 1<<20 {
		t.Fatal("expected native grouping defaults", agWanted, agTargetBytes)
	}
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "authority-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatalf("ext4 fixture required, magic=%x", fs.Type)
	}
	t.Logf("MA2906 fixture filesystem magic=%x", fs.Type)
	live, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, live.CreateBucket("audit"))
	ids := make([][32]byte, n)
	for i := range n {
		body := ma2906Body(i)
		ids[i] = sha256.Sum256(body)
		key := fmt.Sprintf("o/%07d", i)
		_, e := live.PutObject("audit", key, body, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := live.HeadObject("audit", key)
		mustOK(t, e)
		m, e := live.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		chunks, e := chunkPieces(m)
		mustOK(t, e)
		mustOK(t, live.authPublish(&authRecord{SHA: ids[i], Size: m.TotalLength, Gen: 1, Form: authFormPin, Pieces: chunks}))
	}

	groupDir := live.agDir()
	mustOK(t, live.Close())
	original := hashTree(t, groupDir)
	backup, e := os.MkdirTemp(filepath.Join("..", "tmp"), "ma2906-seed.")
	mustOK(t, e)
	defer os.RemoveAll(backup)
	mustOK(t, os.CopyFS(backup, os.DirFS(groupDir)))
	var retired string
	var retiredRep AGReport
	var checks int
	for _, retire := range []bool{false, true} {
		for _, candidate := range []bool{false, true} {
			ma2906SkipSpotless.Store(candidate)
			mustOK(t, os.RemoveAll(groupDir))
			mustOK(t, os.CopyFS(groupDir, os.DirFS(backup)))
			if hashTree(t, groupDir) != original {
				t.Fatal("restored grouped seed changed")
			}
			v, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, v.agRefresh())
			if retire {
				var drop [][32]byte
				for i, k := range ids {
					if i%10 != 0 {
						drop = append(drop, k)
					}
				}
				mustOK(t, v.authRetireMany(drop, false))
			}
			if !retire {
				x := &v.auth.ag
				x.mu.RLock()
				spotless := 0
				for _, g := range x.groups {
					if g.sealed && g.live == g.ma2906Frames && !g.ma2906HasTomb && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {
						spotless++
						t.Logf("MA2906 spotless candidate=%t seq=%d total=%d frames=%d live=%d", candidate, g.seq, g.end, g.ma2906Frames, g.live)
					}
				}
				x.mu.RUnlock()
				if spotless < 2 {
					t.Fatal("fixture lacks native all-live threshold crossing", spotless)
				}
			}
			arm := "stock"
			if candidate {
				arm = "skip"
			}
			var cumulative int64
			passes := 3
			if retire {
				passes = 1
			}
			for pass := range passes {
				before := ma2906Allocated(t, groupDir)
				runtime.GC()
				c, w := df72CPU(), time.Now()
				rep, e := v.agCompact(false)
				cpu, wall := df72CPU()-c, time.Since(w)
				mustOK(t, e)
				after := ma2906Allocated(t, groupDir)
				cumulative += rep.BytesCopied
				tree := hashTree(t, groupDir)
				if !retire && candidate && (rep.Compacted != 0 || rep.BytesCopied != 0 || tree != original || after != before) {
					t.Fatal("spotless candidate wrote or changed files", rep, tree, after, before)
				}
				if retire {
					if rep.Compacted == 0 || rep.BytesReclaimed <= rep.BytesCopied {
						t.Fatal("did not reclaim naturally stale groups", rep)
					}
					if !candidate {
						retired, retiredRep = tree, rep
					} else if retired != tree || !reflect.DeepEqual(rep, retiredRep) {
						t.Fatal("damaged retirement semantics", retired, tree, retiredRep, rep)
					}
				}
				svr, signer := newTestServerAndSignerFor(t, v)
				for j := range 24 {
					i := (j*499 + pass*641 + 53) % n
					if retire {
						i = i / 10 * 10
					}
					req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", i), nil)
					req.Header.Set("Range", "bytes=7-70")
					signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
					dst := httptest.NewRecorder()
					svr.ServeHTTP(dst, req)
					if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), ma2906Body(i)[7:71]) {
						t.Fatal("signed response changed", i, arm, dst.Code)
					}
					checks++
				}
				t.Logf("MA2906 arm=%s retired=%t pass=%d groups=%d compacted=%d copied=%d reclaimed=%d allocated_before=%d allocated_after=%d cpu=%d wall=%d tree=%s", arm, retire, pass, rep.Groups, rep.Compacted, rep.BytesCopied, rep.BytesReclaimed, before, after, cpu.Nanoseconds(), wall.Nanoseconds(), tree)
			}
			if !retire && !candidate && cumulative < 2<<20 {
				t.Fatal("native stock maintenance did not reproduce rewriting spotless groups", cumulative)
			}
			e = v.Close()
			mustOK(t, e)
		}
	}
	ma2906SkipSpotless.Store(false)
	t.Logf("MA2906 complete signed=%d all physically retired groups exact", checks)
}

func ma2906Allocated(t *testing.T, dir string) int64 {
	files, e := os.ReadDir(dir)
	mustOK(t, e)
	var sum int64
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		st, e := f.Info()
		mustOK(t, e)
		sum += st.Sys().(*syscall.Stat_t).Blocks * 512
	}
	return sum
}

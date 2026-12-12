//go:build linux

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1913OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1913CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1913OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1913VerifiedWidePackStageHoldout(t *testing.T) {
	defer func() { ma1913Mode = 0 }()
	base, e := os.ReadFile(os.Getenv("MA1913_CORPUS"))
	ma1913OK(t, e)
	for _, shape := range []struct {
		name     string
		n, width int
	}{
		{"wide-packed", 7, 2600 << 10},
	} {
		t.Run(shape.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ma1913OK(t, e)
			defer func() { s.Close() }()
			ma1913OK(t, s.CreateBucket("b"))
			s.setRepMode(repModeOff)
			for i := range shape.n {
				off := (i * 439391) % (len(base) - shape.width)
				b := bytes.Clone(base[off : off+shape.width])
				binary.LittleEndian.PutUint64(b[:8], uint64(i))
				const chunksize = 65536
				builder, e := s.newPackBuilder(tierHot, newPackCompressor(), (len(b)+chunksize-1)/chunksize)
				ma1913OK(t, e)
				var ing ingestResult
				for at := 0; at < len(b); at += chunksize {
					chunk := b[at:min(len(b), at+chunksize)]
					binary.LittleEndian.PutUint64(chunk[:8], uint64(i*16384+at/chunksize))
					sha := sha256.Sum256(chunk)
					builder.Add(sha, chunk)
					ing.chunks = append(ing.chunks, chunkRef{SHA256: hex.EncodeToString(sha[:]), Length: int64(len(chunk))})
				}
				stage, entries, e := builder.Finish()
				ma1913OK(t, e)
				_, e = s.publishPack(tierHot, stage, entries)
				ma1913OK(t, e)
				ing.size = int64(len(b))
				ing.objSHA256 = sha256.Sum256(b)
				ing.etagMD5 = md5.Sum(b)
				_, e = s.commitIngested("b", fmt.Sprintf("f-%06d", i), ing, "application/octet-stream", nil, putCondition{})
				ma1913OK(t, e)
			}
			ma1913OK(t, s.Close())
			s, e = OpenStore(dir)
			ma1913OK(t, e)
			var compressed int
			for _, p := range s.packSnap().packs {
				if p.open {
					continue
				}
				_, ents, e := loadPackFile(p.path)
				ma1913OK(t, e)
				for _, v := range ents {
					if v.codec != packCodecRaw && !isPackDict(v.codec) {
						compressed++
					}
				}
			}
			if compressed == 0 {
				t.Fatal("holdout generated no compressed records")
			}
			fence, snap, e := s.authSimilarityFence()
			ma1913OK(t, e)
			fence.Generation = 79004
			roots, e := s.authSimilarityRoots(snap)
			ma1913OK(t, e)
			var want []byte
			for rep := range 4 {
				for step := range 3 {
					mode := [...]int{0, 2, 3}[(rep+step)%3]
					ma1913Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1913CPU(t)
					start := time.Now()
					got, e := s.writeAuthSimilarityStage(fence, roots, nil, nil, false)
					ma1913OK(t, e)
					wall := time.Since(start).Nanoseconds()
					cpu = ma1913CPU(t) - cpu
					runtime.ReadMemStats(&b)
					if int(got.Objects) != shape.n || len(got.Runs) == 0 || got.Generation != fence.Generation {
						t.Fatal("stage did not represent full cohort", got)
					}
					for i, r := range got.Runs {
						path := filepath.Join(got.Directory, r.Name)
						f, e := os.Open(path)
						ma1913OK(t, e)
						st, e := f.Stat()
						ma1913OK(t, e)
						proof, e := openAuthSimilarityRun(f, st.Size())
						ma1913OK(t, e)
						ma1913OK(t, f.Close())
						if fmt.Sprintf("%x", proof.digest) != r.SHA256 {
							t.Fatal("run wire digest changed")
						}
						got.Runs[i].Name = ""
					}
					stage := got.Directory
					c, e := os.ReadFile(filepath.Join(stage, "catalog.zsc"))
					ma1913OK(t, e)
					if fmt.Sprintf("%x", sha256.Sum256(c)) != got.CatalogSHA {
						t.Fatal("catalog wire digest changed")
					}
					got.Directory = ""
					v, e := json.Marshal(got)
					ma1913OK(t, e)
					if want == nil {
						want = v
					} else if !bytes.Equal(v, want) {
						t.Fatal("stage catalog or run changed")
					}
					if filepath.Dir(stage) != filepath.Join(s.root, "similarity-index") {
						t.Fatal("unexpected stage directory")
					}
					ma1913OK(t, os.RemoveAll(stage))
					t.Logf("MA1913 row shape=%s mode=%d rep=%d objects=%d runs=%d compressed=%d alloc=%d cpu_ns=%d wall_ns=%d", shape.name, mode, rep, got.Objects, len(got.Runs), compressed, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}

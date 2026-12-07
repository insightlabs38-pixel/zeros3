package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type sink275 struct{ n, bytes int64 }

func (s *sink275) Put(_ [32]byte, b []byte) error { s.n++; s.bytes += int64(len(b)); return nil }
func (s *sink275) Flush() error                   { return nil }
func (s *sink275) Abort()                         {}
func TestMA275CombineWholeBodyDigestWorkers(t *testing.T) {
	defer func() { pipeJoinDigests275 = false }()
	saved := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(saved)
	s := new(Store)
	for _, size := range []int{4 << 20, 32 << 20} {
		b := make([]byte, size)
		r := rand.New(rand.NewPCG(uint64(size), 42))
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		obj, etag := sha256.Sum256(b), md5.Sum(b)
		for _, procs := range []int{1, 2, 4} {
			runtime.GOMAXPROCS(procs)
			opt := ingestOptions{size: int64(size)}
			pipeJoinDigests275 = false
			ref, e := s.ingestPipelinedTo(bytes.NewReader(b), true, opt, &sink275{})
			if e != nil || ref.objSHA256 != obj || ref.etagMD5 != etag || ref.size != int64(size) {
				t.Fatal(size, e)
			}
			for rep := range 7 {
				for j := range 3 {
					arm := (rep + j) % 3
					pipeJoinDigests275 = arm == 1
					var sk sink275
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					got, e := s.ingestPipelinedTo(bytes.NewReader(b), true, opt, &sk)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					if e != nil || !reflect.DeepEqual(got, ref) || got.size != sk.bytes || int64(len(got.chunks)) != sk.n {
						t.Fatal(size, procs, arm, e)
					}
					fmt.Printf("MA275 %d %d %d %d %d %d %d\n", size, procs, rep, arm, sk.n, y.TotalAlloc-x.TotalAlloc, ns)
				}
			}
		}
	}
}

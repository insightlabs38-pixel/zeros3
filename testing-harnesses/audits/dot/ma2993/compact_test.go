package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"syscall"
	"testing"
)

func TestMA2993GuardedPackedQuery(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df93-clean-guard.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("native ext4 required")
	}
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	for _, x := range []string{"b", "side"} {
		mustOK(t, s.CreateBucket(x))
	}
	const n = 4096
	key := func(i int) string { return fmt.Sprintf("k/%07d", i) }
	shared := genRandomBytes(993002, 480)
	perm := rand.New(rand.NewPCG(9933004, 9933400)).Perm(n)
	for p, i := range perm {
		x := genRandomBytes(int64(993010+i), 480)
		if i%23 == 0 {
			x = shared
		}
		_, e := s.PutObject("b", key(i), x, "application/octet-stream", nil)
		mustOK(t, e)
		if p%128 == 127 {
			s.sealSegments()
		}
	}
	s.sealSegments()
	objs, e := s.snapshotNamespace()
	mustOK(t, e)
	if !membershipPackChurn(s.packSnap(), len(objs), func(i int) [32]byte { return objs[i].entry.manifestSHA256 }) {
		t.Fatal("interleaved packed store did not enter guard")
	}
	ref := df93OracleRows(t, s, "b", key(0))
	cfg := df93Server(t, s)("b", key(0))
	x, e := fetchReachability(cfg)
	mustOK(t, e)
	if !slices.Equal(ref, x.Chunks) {
		t.Fatal("fresh guarded query differs from oracle")
	}
	start := make(chan struct{})
	errs := make(chan error, 4)
	var wg sync.WaitGroup
	for client := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := range 6 {
				got, e := fetchReachability(cfg)
				if e != nil {
					errs <- e
					return
				}
				if !reflect.DeepEqual(x, got) {
					errs <- fmt.Errorf("client %d query %d changed", client, j)
					return
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := range 32 {
			_, e := s.PutObject("side", fmt.Sprintf("unrelated/%03d", i), genRandomBytes(int64(995000+i), 1024), "application/octet-stream", nil)
			if e != nil {
				errs <- e
				return
			}
			if i%8 == 7 {
				s.sealSegments()
			}
		}
	}()
	close(start)
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
	t.Log("MA2993 exact signed=19")
}

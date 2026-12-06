package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func build159(t *testing.T, n int) {
	root := os.Getenv("MA159_STORE")
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	old, pub := nsOverlayFloor, nsPublishFloor
	nsOverlayFloor, nsPublishFloor = 999999, 1
	defer func() { nsOverlayFloor, nsPublishFloor = old, pub }()
	for i := 0; i < 5; i++ {
		if e = s.CreateBucket(fmt.Sprintf("b%02d", i)); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("artifact/sequence/pipeline/open-history/file-%08d", i)
		if _, e = s.PutObject(fmt.Sprintf("b%02d", i%5), key, []byte(fmt.Sprintf("row:%08d", i)), "text/plain", nil); e != nil {
			t.Fatal(e)
		}
	}
	s.nsKick()
	s.ns.wg.Wait()
	if s.ns.gen == nil || !s.ns.gen.meta.Published {
		t.Fatal("generation not published")
	}
}
func n160(t *testing.T) int {
	n, e := strconv.Atoi(os.Getenv("MA159_OPEN_N"))
	if e != nil || n < 40 {
		t.Fatal("invalid fixture count")
	}
	return n
}
func TestMA159PrepareOpen(t *testing.T) { build159(t, n160(t)) }
func TestMA159WarmOpen(t *testing.T) {
	root := os.Getenv("MA159_STORE")
	p := filepath.Join(root, "journal", nsGenName)
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	digest := sha256.Sum256(b)
	for rep := 0; rep < 45; rep++ {
		mode99.Store(int32((rep+rep/3)%3))
		var a, z runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&a)
		now := time.Now()
		s, e := OpenStoreShared(root)
		ns := time.Since(now).Nanoseconds()
		runtime.ReadMemStats(&z)
		if e != nil {
			t.Fatal(e)
		}
		if s.ns.gen == nil || s.CheckpointFallback() != nil || s.ns.gen.meta.Obj.Rows != n160(t) {
			t.Fatal("published namespace state not adopted")
		}
		guess := 20
		if n160(t) > 420 {
			guess = 420
		}
		_, v, e := s.GetObject("b00", fmt.Sprintf("artifact/sequence/pipeline/open-history/file-%08d", guess))
		if e != nil || !bytes.Equal(v, []byte(fmt.Sprintf("row:%08d", guess))) {
			t.Fatalf("checkpoint read %v", e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		fmt.Printf("LR99OPEN %d %d %d %d %x %d\n", rep, mode99.Load(), ns, z.TotalAlloc-a.TotalAlloc, digest, len(b))
	}
}

// These benchmark wrappers match the engine suite's ordinary in-process
// PutObject/GetObject helpers and do not bypass durability or validation.
func (s *Store) PutObject(bucket, key string, body []byte, contentType string, metadata map[string]string) (*objectEntry, error) {
	defer s.beginOp()()
	if err := s.HeadBucket(bucket); err != nil {
		return nil, err
	}
	ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if err != nil {
		return nil, err
	}
	return s.commitIngested(bucket, key, ing, contentType, metadata, putCondition{})
}
func (s *Store) GetObject(bucket, key string) (*objectEntry, []byte, error) {
	defer s.beginRead()()
	entry, man, err := s.HeadObject(bucket, key)
	if err != nil {
		return nil, nil, err
	}
	data, err := s.readManifestRange(man, byteRange{start: 0, end: entry.size - 1})
	if err != nil {
		return nil, nil, err
	}
	return entry, data, nil
}
func (s *Store) readManifestRange(man manifestV1, rng byteRange) ([]byte, error) {
	var out []byte
	rd := s.openObjectReader(man, rng)
	defer rd.close()
	for {
		data, e := rd.next()
		if e == io.EOF {
			return out, nil
		}
		if e != nil {
			return nil, e
		}
		out = append(out, data...)
	}
}

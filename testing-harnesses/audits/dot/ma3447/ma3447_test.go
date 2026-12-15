package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma3442BadTail struct{}

func (ma3442BadTail) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func ma3442Digest(t *testing.T, r io.Reader) [32]byte {
	t.Helper()
	h := sha256.New()
	_, e := io.Copy(h, r)
	mustOK(t, e)
	return [32]byte(h.Sum(nil))
}
func ma3442FileDigest(t *testing.T, p string) [32]byte {
	t.Helper()
	f, e := os.Open(p)
	mustOK(t, e)
	defer f.Close()
	return ma3442Digest(t, f)
}
func TestMA3447OwnerExtentBudget(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	defer ma3438Stream.Store(false)
	defer ma3442Sparse.Store(false)
	defer ma3442NoSeek.Store(false)
	defer ma3447Bounded.Store(false)
	root, durable, want, s := df56Populate(t, 3438)
	orig := df56Image(t, root, -1)
	mustOK(t, s.Close())
	original := df56Read(t, filepath.Join(orig, "journal", "visibility.log"))
	sizes, rounds := []int64{1 << 20, 8 << 20, 32 << 20}, 3
	if os.Getenv("MA3447_RACE") == "1" {
		sizes, rounds = []int64{1 << 20, 8 << 20}, 1
	}
	for _, shape := range []string{"sparse", "fragmented"} {
		for _, size := range sizes {
			for round := 0; round < rounds; round++ {
				for offset := 0; offset < 3; offset++ {
					arm := (round + offset) % 3
					t.Run(fmt.Sprintf("%s/%d/%d/%d", shape, size, round, arm), func(t *testing.T) {
						d := df56Image(t, orig, durable)
						p := filepath.Join(d, "journal", "visibility.log")
						f, e := os.OpenFile(p, os.O_RDWR, 0)
						mustOK(t, e)
						mustOK(t, f.Truncate(durable+size))
						if shape == "fragmented" {
							page := genRandomBytes(3447, 4096)
							for at := int64(16384); at+4096 < size; at += 64 << 10 {
								_, e = f.WriteAt(page, durable+at)
								mustOK(t, e)
							}
						}
						payload := genRandomBytes(int64(343800+size), min(int(size), 4096))
						_, e = f.WriteAt(payload, durable+size-int64(len(payload)))
						mustOK(t, e)
						mustOK(t, f.Sync())
						digest := ma3442Digest(t, io.NewSectionReader(f, durable, size))
						input, e := f.Stat()
						mustOK(t, e)
						srcBlocks := input.Sys().(*syscall.Stat_t).Blocks * 512
						mustOK(t, f.Close())
						ma3438Stream.Store(true)
						ma3442Sparse.Store(arm != 0)
						ma3442NoSeek.Store(false)
						ma3447Bounded.Store(arm == 2)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						begin := time.Now()
						o, e := OpenStore(d)
						mustOK(t, e)
						ns := time.Since(begin).Nanoseconds()
						runtime.ReadMemStats(&b)
						defer o.Close()
						if o.txnRedone == 0 {
							t.Fatal("needed an actual owner redo")
						}
						if got := df56Read(t, p); !bytes.Equal(got, original) {
							t.Fatal("journal differs from exact original")
						}
						paths, e := filepath.Glob(filepath.Join(d, "journal", "quarantine", "txn-redo-*", "visibility.tail"))
						mustOK(t, e)
						if len(paths) != 1 {
							t.Fatalf("want one retained immutable tail, got %v", paths)
						}
						st, e := os.Stat(paths[0])
						mustOK(t, e)
						if st.Size() != size || ma3442FileDigest(t, paths[0]) != digest {
							t.Fatal("quarantined suffix bytes or length differ")
						}
						for k, body := range want {
							_, got, e := o.GetObject("b", k)
							if body == nil {
								if e == nil {
									t.Fatal("restored deleted object")
								}
								continue
							}
							mustOK(t, e)
							if !bytes.Equal(got, body) {
								t.Fatal("returned content differs")
							}
						}
						if v, e := o.Verify(true); e != nil || !v.OK() {
							t.Fatalf("deep verify: %v %v", e, v.Issues)
						}
						temp, e := filepath.Glob(filepath.Join(filepath.Dir(paths[0]), "zs3-*.tmp"))
						mustOK(t, e)
						if len(temp) != 0 {
							t.Fatal("orphaned quarantine temp")
						}
						alloc := st.Sys().(*syscall.Stat_t).Blocks * 512
						wantSparse := arm == 1 || (arm == 2 && shape == "sparse" && size >= 4<<20)
						if wantSparse && alloc >= size/4 {
							t.Fatalf("sparse control densified: %d/%d", alloc, size)
						}
						if !wantSparse && alloc < size {
							t.Fatalf("reference stream or bounded fallback not dense: %d/%d", alloc, size)
						}
						t.Logf("MA3447 sample shape=%s tail=%d round=%d mode=%d ns=%d bytes=%d allocs=%d srcBlocks=%d quarantineBlocks=%d", shape, size, round, arm, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, srcBlocks, st.Sys().(*syscall.Stat_t).Blocks*512)
					})
				}
			}
		}
	}
	t.Log("MA3447 exact: restored visibility, all object bodies and same quarantine bytes")
}

func TestMA3447ExtentFallbackControls(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "visibility.tail")
	err := ma3438WriteQuarantine(d, p, io.MultiReader(bytes.NewReader([]byte("prefix")), ma3442BadTail{}))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("read cause lost: %v", err)
	}
	files, e := os.ReadDir(d)
	mustOK(t, e)
	if len(files) != 0 {
		t.Fatal("failed copy published or leaked temp data")
	}
	ma3447Bounded.Store(false)
	src, e := os.Create(filepath.Join(d, "source"))
	mustOK(t, e)
	defer src.Close()
	const first, n = 71, 1 << 20
	mustOK(t, src.Truncate(2<<20))
	_, e = src.WriteAt([]byte("real extent"), 98307)
	mustOK(t, e)
	mustOK(t, src.Sync())
	_, e = src.Seek(113, io.SeekStart)
	mustOK(t, e)
	ma3442NoSeek.Store(false)
	defer ma3442NoSeek.Store(false)
	handled, e := ma3442CopySparseTail(src, d, p, first, n)
	mustOK(t, e)
	if !handled || ma3442FileDigest(t, p) != ma3442Digest(t, io.NewSectionReader(src, first, n)) {
		t.Fatal("independent sparse descriptor changed exact bounded bytes")
	}
	pos, e := src.Seek(0, io.SeekCurrent)
	mustOK(t, e)
	if pos != 113 {
		t.Fatal("extent walk moved the original journal descriptor")
	}
	mustOK(t, os.Remove(p))
	ma3442NoSeek.Store(true)
	handled, e = ma3442CopySparseTail(src, d, p, first, n)
	mustOK(t, e)
	files, e = os.ReadDir(d)
	mustOK(t, e)
	if handled || len(files) != 1 || files[0].Name() != "source" {
		t.Fatal("unsupported extent fallback leaked staged data")
	}
	pos, e = src.Seek(0, io.SeekCurrent)
	mustOK(t, e)
	if pos != 113 {
		t.Fatal("forced fallback moved the original descriptor")
	}
	t.Log("MA3447 exact: corrupt read publishes nothing, sparse descriptor and fallback preserve original position")
}

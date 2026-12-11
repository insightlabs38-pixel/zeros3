package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type ma1249At struct {
	io.ReaderAt
	n atomic.Int64
}

func (a *ma1249At) ReadAt(b []byte, off int64) (int, error) {
	n, e := a.ReaderAt.ReadAt(b, off)
	a.n.Add(int64(n))
	return n, e
}

type ma1249Transport struct {
	base        http.RoundTripper
	calls, size atomic.Int64
}

func (tr *ma1249Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodPut {
		tr.calls.Add(1)
		tr.size.Add(req.ContentLength)
	}
	return tr.base.RoundTrip(req)
}
func TestMA1249SinglePackPasses(t *testing.T) {
	src, e := os.ReadFile("../../lr430/inputs/nginx-1.28.0.tar.gz")
	mustOK(t, e)
	for _, count := range []int{7, 40, 127} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			local, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer local.Close()
			builder, e := local.newPackBuilder(tierCold, nil, count)
			mustOK(t, e)
			block := make([]byte, 128<<10)
			for i := range count {
				off := i * 175733 % (len(src) - len(block))
				copy(block, src[off:])
				binary.LittleEndian.PutUint64(block, uint64(count*4096+i))
				builder.Add(sha256.Sum256(block), block)
			}
			path, records, e := builder.Finish()
			mustOK(t, e)
			sealed := filepath.Join(t.TempDir(), fmt.Sprintf("%x%s", builder.sum, packFileSuffix))
			mustOK(t, os.Rename(path, sealed))
			path = sealed
			_, parsed, e := loadPackFile(path)
			mustOK(t, e)
			if len(parsed) != len(records) || len(records) != count {
				t.Fatal("invalid native pack fixture")
			}
			f, e := os.Open(path)
			mustOK(t, e)
			defer f.Close()
			info, e := f.Stat()
			mustOK(t, e)
			n := info.Size()
			if n >= remotePartBytes || n < 512<<10 {
				t.Fatal("single upload range not covered", n)
			}
			key := fmt.Sprintf("packs/%x%s", builder.sum, packFileSuffix)
			truth := sha256.New()
			nn, e := io.Copy(truth, io.NewSectionReader(f, 0, n))
			mustOK(t, e)
			if nn != n {
				t.Fatal("pack proof incomplete")
			}
			native := truth.Sum(nil)
			for pair := range 5 {
				for arm := range 3 {
					mode := (pair + arm) % 3
					t.Run(fmt.Sprintf("%d/%d", pair, mode), func(t *testing.T) {
						backend := newDF22Remote(t)
						root := t.TempDir()
						df22Init(t, root, backend, "ma1249")
						rs, e := remoteStoreFor(root)
						mustOK(t, e)
						defer closeRemoteStore(root)
						tr := &ma1249Transport{base: rs.http.Transport}
						if tr.base == nil {
							tr.base = http.DefaultTransport
						}
						orig := rs.http
						copyClient := *orig
						copyClient.Transport = tr
						copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
						rs.http = &copyClient
						defer func() { rs.http = orig }()
						ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
						defer cancel()
						source := &ma1249At{ReaderAt: f}
						var view ma1232View
						view.add(source, n)
						var a, z runtime.MemStats
						runtime.GC()
						runtime.ReadMemStats(&a)
						start := time.Now()
						expectedReads := 2 * n
						var want []byte
						if mode != 2 {
							h := sha256.New()
							nn, e := io.Copy(h, io.NewSectionReader(&view, 0, n))
							mustOK(t, e)
							if nn != n {
								t.Fatal("short hash pass")
							}
							want = h.Sum(nil)
							if mode == 0 {
								mustOK(t, rs.upload(ctx, key, io.NewSectionReader(&view, 0, n), n))
							} else {
								ma1232PutPart(t, ctx, rs, key, "", &view, 0, n, hex.EncodeToString(want))
							}
						} else {
							body := make([]byte, n)
							_, e := io.ReadFull(io.NewSectionReader(&view, 0, n), body)
							mustOK(t, e)
							hash := sha256.Sum256(body)
							want = hash[:]
							expectedReads = n
							mustOK(t, rs.once(ctx, http.MethodPut, rs.objectURL(key, ""), body, hex.EncodeToString(want), nil, func(resp *http.Response) error {
								if resp.StatusCode != http.StatusOK || resp.Header.Get("Etag") == "" {
									return remoteStatusError(resp)
								}
								return nil
							}))
						}
						wall := time.Since(start)
						runtime.ReadMemStats(&z)
						got, e := rs.head(ctx, key)
						mustOK(t, e)
						if n != got {
							t.Fatal("signed HEAD differs", n, got)
						}
						out := sha256.New()
						mustOK(t, rs.stream(ctx, key, n, func() io.Writer { return out }))
						if !bytes.Equal(want, native) || !bytes.Equal(native, out.Sum(nil)) || tr.calls.Load() != 1 || tr.size.Load() != n || source.n.Load() != expectedReads {
							t.Fatal("transfer accounting or digest differs")
						}
						t.Logf("records=%d pair=%d mode=%d bytes=%d requests=1 source=%d alloc=%d wall_ns=%d sha=%x", count, pair, mode, n, source.n.Load(), z.TotalAlloc-a.TotalAlloc, wall.Nanoseconds(), want)
					})
				}
			}
		})
	}
}

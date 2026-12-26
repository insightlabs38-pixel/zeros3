//go:build ignore

// lab ENDPOINT PID STORE ARM DIR: loads the releases in DIR (sorted) at the same keys and then does what a user of old states does.
// ARM is keys (the client keeps versions as keys of its own), versions (S3's) or plain. One JSON line per step: wall, requests, the
// server's CPU and written bytes, its peak memory. Every byte read is compared with the files. Build it in testing-harnesses.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

const bucket = "set"

var (
	ctx      = context.Background()
	requests atomic.Int64
	client   *s3.Client
)

type counted struct{ http.RoundTripper }

func (c counted) RoundTrip(r *http.Request) (*http.Response, error) {
	requests.Add(1)
	return c.RoundTripper.RoundTrip(r)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func proc(pid, file, field string) int64 {
	for _, l := range strings.Split(string(must(os.ReadFile("/proc/"+pid+"/"+file))), "\n") {
		if v, ok := strings.CutPrefix(l, field+":"); ok {
			return must(strconv.ParseInt(strings.Fields(v)[0], 10, 64))
		}
	}
	return 0
}

func cpu(pid string) float64 {
	b := string(must(os.ReadFile("/proc/" + pid + "/stat")))
	f := strings.Fields(b[strings.LastIndexByte(b, ')')+2:])
	return float64(must(strconv.Atoi(f[11]))+must(strconv.Atoi(f[12]))) / 100
}

// each runs fn for every key by 16 workers and returns the latencies.
func each(keys []string, fn func(k string)) []time.Duration {
	ch, lat := make(chan int), make([]time.Duration, len(keys))
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				t := time.Now()
				fn(keys[i])
				lat[i] = time.Since(t)
			}
		}()
	}
	for i := range keys {
		ch <- i
	}
	close(ch)
	wg.Wait()
	slices.Sort(lat)
	return lat
}

type release struct {
	dir   string
	files map[string][32]byte
}

func main() {
	endpoint, pid, store, arm, dir := os.Args[1], os.Args[2], os.Args[3], os.Args[4], os.Args[5]
	client = s3.New(s3.Options{Region: "us-east-1", BaseEndpoint: &endpoint, UsePathStyle: true, Credentials: credentials.NewStaticCredentialsProvider("AKIATEST", "secretsecret", ""),
		HTTPClient: &http.Client{Transport: counted{&http.Transport{MaxIdleConnsPerHost: 32}}}, RetryMaxAttempts: 1})
	step := func(name string, fn func() []time.Duration) {
		c, w, r, t := cpu(pid), proc(pid, "io", "write_bytes"), requests.Load(), time.Now()
		lat := fn()
		m := map[string]any{"arm": arm, "step": name, "wall_ms": time.Since(t).Milliseconds(), "requests": requests.Load() - r,
			"cpu_s": cpu(pid) - c, "written": proc(pid, "io", "write_bytes") - w, "hwm_kb": proc(pid, "status", "VmHWM")}
		if len(lat) > 0 {
			m["p50_us"], m["p99_us"] = lat[len(lat)/2].Microseconds(), lat[len(lat)*99/100].Microseconds()
		}
		fmt.Println(string(must(json.Marshal(m))))
	}
	var rels []release
	for _, d := range must(filepath.Glob(dir + "/*")) {
		r := release{d, map[string][32]byte{}}
		if err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err == nil && e.Type().IsRegular() {
				r.files[p[len(d)+1:]] = sha256.Sum256(must(os.ReadFile(p)))
			}
			return err
		}); err != nil {
			panic(err)
		}
		rels = append(rels, r)
	}
	must(client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucket)}))
	if arm == "versions" {
		must(client.PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{Bucket: aws.String(bucket), VersioningConfiguration: &types.VersioningConfiguration{Status: types.BucketVersioningStatusEnabled}}))
	}
	old := func(k, rel string) string { return ".v/" + k + "/" + rel }

	// Where each release's file is: the version, or the release that wrote it.
	at := make([]map[string]string, len(rels))
	marker := map[string]string{} // of the files that are gone
	var mu sync.Mutex
	if os.Getenv("LAB_DELETES") != "" { // beyond HOLDOUT.md: what a delete costs that leaves a marker
		var keys []string
		for k := range rels[0].files {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		put := func(k string) {
			must(client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(bucket), Key: &k, Body: bytes.NewReader(must(os.ReadFile(filepath.Join(rels[0].dir, k))))}))
		}
		step("put-all", func() []time.Duration { return each(keys, put) })
		step("delete-all", func() []time.Duration {
			return each(keys, func(k string) {
				must(client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: &k}))
			})
		})
		step("put-again", func() []time.Duration { return each(keys, put) })
		step("delete-by-1000", func() []time.Duration {
			for c := range slices.Chunk(keys, 1000) {
				ids := make([]types.ObjectIdentifier, len(c))
				for i := range c {
					ids[i].Key = &c[i]
				}
				must(client.DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: aws.String(bucket), Delete: &types.Delete{Objects: ids, Quiet: aws.Bool(true)}}))
			}
			return nil
		})
		return
	}
	step("load", func() (lat []time.Duration) {
		now := map[string][32]byte{}
		pos := map[string]string{}
		for i, r := range rels {
			var put, del []string
			for k, sum := range r.files {
				if h, ok := now[k]; !ok || h != sum {
					put = append(put, k)
				}
			}
			for k := range now {
				if _, ok := r.files[k]; !ok {
					del = append(del, k)
				}
			}
			slices.Sort(put)
			slices.Sort(del)
			tag := filepath.Base(r.dir)
			lat = append(lat, each(put, func(k string) {
				body := must(os.ReadFile(filepath.Join(r.dir, k)))
				o := must(client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(bucket), Key: &k, Body: bytes.NewReader(body)}))
				id := tag
				switch arm {
				case "versions":
					id = *o.VersionId
				case "keys":
					must(client.CopyObject(ctx, &s3.CopyObjectInput{Bucket: aws.String(bucket), Key: aws.String(old(k, tag)), CopySource: aws.String(source(k))}))
				}
				mu.Lock()
				pos[k] = id
				mu.Unlock()
			})...)
			clear(marker)
			lat = append(lat, each(del, func(k string) {
				o := must(client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: &k}))
				if arm == "keys" {
					must(client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(bucket), Key: aws.String(old(k, tag) + ".gone"), Body: bytes.NewReader(nil)}))
				}
				mu.Lock()
				delete(pos, k)
				if marker[k] = "x"; o.VersionId != nil {
					marker[k] = *o.VersionId
				}
				mu.Unlock()
			})...)
			now = r.files
			at[i] = map[string]string{}
			for k, v := range pos {
				at[i][k] = v
			}
		}
		slices.Sort(lat)
		return lat
	})
	read := func(i int, current bool) []time.Duration {
		r := rels[i]
		keys := make([]string, 0, len(r.files))
		for k := range r.files {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		return each(keys, func(k string) {
			in := &s3.GetObjectInput{Bucket: aws.String(bucket), Key: &k}
			if !current {
				if arm == "versions" {
					in.VersionId = aws.String(at[i][k])
				} else {
					in.Key = aws.String(old(k, at[i][k]))
				}
			}
			o := must(client.GetObject(ctx, in))
			b := must(io.ReadAll(o.Body))
			o.Body.Close()
			if sha256.Sum256(b) != r.files[k] {
				panic("other bytes: " + k)
			}
		})
	}
	last := len(rels) - 1
	step("read-current", func() []time.Duration { return read(last, true) })
	if arm == "plain" {
		return
	}
	step("read-old", func() []time.Duration { return read(1, false) })
	n := 0
	step("list", func() []time.Duration {
		if arm == "versions" {
			for p := s3.NewListObjectVersionsPaginator(client, &s3.ListObjectVersionsInput{Bucket: aws.String(bucket)}); p.HasMorePages(); {
				o := must(p.NextPage(ctx))
				n += len(o.Versions) + len(o.DeleteMarkers)
			}
			return nil
		}
		for p := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{Bucket: aws.String(bucket), Prefix: aws.String(".v/")}); p.HasMorePages(); {
			n += len(must(p.NextPage(ctx)).Contents)
		}
		return nil
	})
	fmt.Fprintln(os.Stderr, arm, n, "versions and markers")
	gone := []string{}
	for k := range marker {
		gone = append(gone, k)
	}
	slices.Sort(gone)
	step(fmt.Sprintf("undelete-%d", len(gone)), func() []time.Duration {
		return each(gone, func(k string) {
			if arm == "versions" {
				must(client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: &k, VersionId: aws.String(marker[k])}))
			} else {
				must(client.CopyObject(ctx, &s3.CopyObjectInput{Bucket: aws.String(bucket), Key: &k, CopySource: aws.String(source(old(k, at[last-1][k])))}))
			}
		})
	})
	step("rollback", func() []time.Duration {
		var change []string
		for k, sum := range rels[1].files {
			if s, ok := rels[last].files[k]; !ok || s != sum {
				change = append(change, k)
			}
		}
		slices.Sort(change)
		return each(change, func(k string) {
			src := source(old(k, at[1][k]))
			if arm == "versions" {
				src = source(k) + "?versionId=" + at[1][k]
			}
			must(client.CopyObject(ctx, &s3.CopyObjectInput{Bucket: aws.String(bucket), Key: &k, CopySource: &src}))
		})
	})
	step("read-rolled-back", func() []time.Duration { return read(1, true) })
	step("expire", func() []time.Duration { // all but the newest three of each key
		var ids []types.ObjectIdentifier
		drop := func(all bool) {
			for len(ids) >= 1000 || all && len(ids) > 0 {
				m := min(1000, len(ids))
				o := must(client.DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: aws.String(bucket), Delete: &types.Delete{Objects: ids[:m], Quiet: aws.Bool(true)}}))
				if len(o.Errors) > 0 {
					panic(*o.Errors[0].Message)
				}
				ids = ids[m:]
			}
		}
		if arm == "versions" {
			key, seen := "", 0
			for p := s3.NewListObjectVersionsPaginator(client, &s3.ListObjectVersionsInput{Bucket: aws.String(bucket)}); p.HasMorePages(); {
				o := must(p.NextPage(ctx))
				type row struct {
					key, id string
					at      time.Time
				}
				var rows []row
				for _, v := range o.Versions {
					rows = append(rows, row{*v.Key, *v.VersionId, *v.LastModified})
				}
				for _, v := range o.DeleteMarkers {
					rows = append(rows, row{*v.Key, *v.VersionId, *v.LastModified})
				}
				slices.SortStableFunc(rows, func(a, b row) int { return cmpOr(strings.Compare(a.key, b.key), b.at.Compare(a.at)) })
				for _, r := range rows {
					if r.key != key {
						key, seen = r.key, 0
					}
					if seen++; seen > 3 {
						ids = append(ids, types.ObjectIdentifier{Key: &r.key, VersionId: &r.id})
					}
				}
				drop(false)
			}
		} else {
			var keys []string
			for p := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{Bucket: aws.String(bucket), Prefix: aws.String(".v/")}); p.HasMorePages(); {
				for _, o := range must(p.NextPage(ctx)).Contents {
					keys = append(keys, *o.Key)
				}
			}
			dir, seen := "", 0
			for _, k := range slices.Backward(keys) {
				if d := k[:strings.LastIndexByte(k, '/')]; d != dir {
					dir, seen = d, 0
				}
				if seen++; seen > 3 {
					ids = append(ids, types.ObjectIdentifier{Key: &k})
				}
			}
		}
		drop(true)
		return nil
	})
	step("read-after", func() []time.Duration { return read(1, true) })
	var nf *types.NoSuchKey
	if _, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String("never")}); !errors.As(err, &nf) {
		panic(err)
	}
	_ = store
}

// source names an object as x-amz-copy-source wants it: Django has files called %2F.txt.
func source(k string) string { return bucket + "/" + (&url.URL{Path: k}).EscapedPath() }

func cmpOr(a, b int) int {
	if a != 0 {
		return a
	}
	return b
}

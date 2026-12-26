//go:build ignore

// reaper reap ENDPOINT PID BUCKET DAYS NEWER: what a client does to let old versions go: list all, decide, delete by ID.
// reaper rules ENDPOINT PID BUCKET DAYS NEWER: hands the same rule to the store and waits until it has nothing left to do.
// reaper list ENDPOINT BUCKET: every version, one a line.  reaper probe ENDPOINT MS: latency of 4 KiB PUTs and GETs, four workers.
// Build it in testing-harnesses. One JSON line: wall, requests, the server's CPU and written bytes.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

var (
	ctx      = context.Background()
	requests atomic.Int64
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

func cpu(pid string) float64 {
	b := string(must(os.ReadFile("/proc/" + pid + "/stat")))
	f := strings.Fields(b[strings.LastIndexByte(b, ')')+1:])
	return float64(must(strconv.Atoi(f[11]))+must(strconv.Atoi(f[12]))) * 10
}

func written(pid string) int64 {
	for _, l := range strings.Split(string(must(os.ReadFile("/proc/"+pid+"/io"))), "\n") {
		if v, ok := strings.CutPrefix(l, "write_bytes: "); ok {
			return must(strconv.ParseInt(v, 10, 64))
		}
	}
	panic("no io")
}

type version struct {
	key, id  string
	marker   bool
	latest   bool
	modified time.Time
}

func versions(c *s3.Client, bucket string) (out []version) {
	p := s3.NewListObjectVersionsPaginator(c, &s3.ListObjectVersionsInput{Bucket: &bucket})
	for p.HasMorePages() {
		pg := must(p.NextPage(ctx))
		for _, v := range pg.Versions {
			out = append(out, version{*v.Key, *v.VersionId, false, *v.IsLatest, *v.LastModified})
		}
		for _, v := range pg.DeleteMarkers {
			out = append(out, version{*v.Key, *v.VersionId, true, *v.IsLatest, *v.LastModified})
		}
	}
	slices.SortStableFunc(out, func(a, b version) int { // IDs begin with their time
		if d := strings.Compare(a.key, b.key); d != 0 {
			return d
		}
		return strings.Compare(b.id, a.id)
	})
	return out
}

func main() {
	mode, ep := os.Args[1], os.Args[2]
	c := s3.New(s3.Options{BaseEndpoint: &ep, Region: "us-east-1", UsePathStyle: true, Credentials: credentials.NewStaticCredentialsProvider("AKIATEST", "secretsecret", ""),
		HTTPClient: &http.Client{Transport: counted{&http.Transport{MaxIdleConnsPerHost: 16}}}})
	switch mode {
	case "list":
		for _, v := range versions(c, os.Args[3]) {
			fmt.Println(v.key, v.id, v.marker, v.latest)
		}
		return
	case "probe":
		probe(c, time.Duration(must(strconv.Atoi(os.Args[3])))*time.Millisecond)
		return
	}
	pid, bucket, days, newer := os.Args[3], os.Args[4], must(strconv.Atoi(os.Args[5])), must(strconv.Atoi(os.Args[6]))
	c0, w0, t0 := cpu(pid), written(pid), time.Now()
	gone := 0
	switch mode {
	case "reap":
		vs := versions(c, bucket)
		over := func(t time.Time) bool {
			return !time.Now().Before(t.UTC().Truncate(24*time.Hour).AddDate(0, 0, days+1))
		}
		var ids []types.ObjectIdentifier
		for i := 0; i < len(vs); {
			j := i
			for j < len(vs) && vs[j].key == vs[i].key {
				j++
			}
			kept, stay := 0, 0
			for k := i + 1; k < j; k++ { // noncurrent since the version above was made
				if over(vs[k-1].modified) && kept >= newer {
					ids = append(ids, types.ObjectIdentifier{Key: &vs[k].key, VersionId: &vs[k].id})
					continue
				}
				if stay++; !vs[k].marker {
					kept++
				}
			}
			if vs[i].marker && stay == 0 {
				ids = append(ids, types.ObjectIdentifier{Key: &vs[i].key, VersionId: &vs[i].id})
			}
			i = j
		}
		gone = len(ids)
		for part := range slices.Chunk(ids, 1000) {
			// Markers go last: without its marker a version that is still there would be the object again.
			o := must(c.DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: &bucket, Delete: &types.Delete{Objects: part, Quiet: aws.Bool(true)}}))
			if len(o.Errors) > 0 {
				panic(*o.Errors[0].Message)
			}
		}
	case "rules":
		must(c.PutBucketLifecycleConfiguration(ctx, &s3.PutBucketLifecycleConfigurationInput{Bucket: &bucket, LifecycleConfiguration: &types.BucketLifecycleConfiguration{Rules: []types.LifecycleRule{
			{ID: aws.String("old"), Status: "Enabled", Filter: &types.LifecycleRuleFilter{Prefix: aws.String("")},
				NoncurrentVersionExpiration: &types.NoncurrentVersionExpiration{NoncurrentDays: aws.Int32(int32(days)), NewerNoncurrentVersions: aws.Int32(int32(newer))},
				Expiration:                  &types.LifecycleExpiration{ExpiredObjectDeleteMarker: aws.Bool(true)}}}}}))
		for {
			var st struct {
				Passes  int
				Buckets []struct {
					Due  bool
					Last struct {
						Rules []struct {
							Versions int
							Markers  int `json:"delete_markers"`
						}
					}
				}
			}
			r := must(http.NewRequest("GET", ep+"/_zeros3/v1/lifecycle", nil))
			sum := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
			r.Header.Set("x-amz-content-sha256", sum)
			if err := v4.NewSigner().SignHTTP(ctx, aws.Credentials{AccessKeyID: "AKIATEST", SecretAccessKey: "secretsecret"}, r, sum, "s3", "us-east-1", time.Now()); err != nil {
				panic(err)
			}
			resp := must(http.DefaultClient.Do(r))
			b := must(io.ReadAll(resp.Body))
			resp.Body.Close()
			if err := json.Unmarshal(b, &st); err != nil {
				panic(string(b))
			}
			if st.Passes > 0 && !st.Buckets[0].Due {
				gone = st.Buckets[0].Last.Rules[0].Versions + st.Buckets[0].Last.Rules[0].Markers
				break
			}
			time.Sleep(2 * time.Millisecond)
		}
	}
	wall := time.Since(t0)
	fmt.Printf(`{"arm":%q,"wall_ms":%.1f,"requests":%d,"gone":%d,"server_cpu_ms":%.0f,"written":%d}`+"\n", mode, float64(wall.Microseconds())/1e3, requests.Load(), gone, cpu(pid)-c0, written(pid)-w0)
}

func probe(c *s3.Client, d time.Duration) {
	bucket := "other"
	var mu sync.Mutex
	var puts, gets []float64
	var wg sync.WaitGroup
	end := time.Now().Add(d)
	for w := range 4 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(1, uint64(w)))
			b := make([]byte, 4096)
			for i := 0; time.Now().Before(end); i++ {
				for j := range b {
					b[j] = byte(r.Uint32())
				}
				key := fmt.Sprintf("probe/%d/%d", w, i%64)
				t0 := time.Now()
				must(c.PutObject(ctx, &s3.PutObjectInput{Bucket: &bucket, Key: &key, Body: bytes.NewReader(b)}))
				t1 := time.Now()
				g := must(c.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key}))
				if !bytes.Equal(must(io.ReadAll(g.Body)), b) {
					panic("another body")
				}
				g.Body.Close()
				t2 := time.Now()
				mu.Lock()
				puts, gets = append(puts, t1.Sub(t0).Seconds()*1e3), append(gets, t2.Sub(t1).Seconds()*1e3)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	slices.Sort(puts)
	slices.Sort(gets)
	q := func(v []float64, p float64) float64 { return v[int(p*float64(len(v)-1))] }
	fmt.Printf(`{"arm":"probe","n":%d,"put_p50":%.3f,"put_p99":%.3f,"put_max":%.3f,"get_p50":%.3f,"get_p99":%.3f,"get_max":%.3f}`+"\n", len(puts), q(puts, .5), q(puts, .99), q(puts, 1), q(gets, .5), q(gets, .99), q(gets, 1))
}

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type lr180Answer struct {
	missing map[string]bool
	err     error
}

// Fixed small waves reuse actual signed request, response bound and
// decoding logic. On failure later requests in this wave can be in flight;
// only the first logical error is returned, and no upload phase starts.
func lr180Waves(cfg syncClientConfig, d syncDiscoveryResponse, rows []syncChunkDescriptor, width int) (map[string]bool, error) {
	if width == 1 {
		return negotiateSyncMissing(cfg, d, rows)
	}
	maxRows := d.MaxHashesPerBatch
	if maxRows <= 0 || maxRows > maxSyncBatchDescriptors {
		maxRows = maxSyncBatchDescriptors
	}
	out := make(map[string]bool)
	for start := 0; start < len(rows); start += maxRows * width {
		var wg sync.WaitGroup
		var wave [4]lr180Answer
		count := 0
		for i := 0; i < width && start+i*maxRows < len(rows); i++ {
			count++
			wg.Add(1)
			go func() {
				defer wg.Done()
				lo := start + i*maxRows
				v, e := negotiateSyncMissing(cfg, d, rows[lo:min(lo+maxRows, len(rows))])
				wave[i] = lr180Answer{v, e}
			}()
		}
		wg.Wait()
		for i := 0; i < count; i++ {
			if wave[i].err != nil {
				return nil, wave[i].err
			}
			for k, v := range wave[i].missing {
				out[k] = v
			}
		}
	}
	return out, nil
}

func lr180CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestLR180NegotiationWaves(t *testing.T) {
	st, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	if e = st.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	impl := NewServer(st, creds, "us-east-1")
	var delay, requests atomic.Int64
	var failures atomic.Pointer[map[string]string]
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == zeros3SyncNegotiatePath {
			requests.Add(1)
			time.Sleep(time.Duration(delay.Load()))
			if fails := failures.Load(); fails != nil {
				raw, e := io.ReadAll(r.Body)
				r.Body.Close()
				r.Body = io.NopCloser(bytes.NewReader(raw))
				var initial syncNegotiateRequest
				if e == nil && json.Unmarshal(raw, &initial) == nil && len(initial.Chunks) > 0 {
					if reason := (*fails)[initial.Chunks[0].SHA256]; reason != "" {
						http.Error(w, reason, 503)
						return
					}
				}
			}
		}
		impl.ServeHTTP(w, r)
	}))
	defer host.Close()
	cfg := syncClientConfig{Endpoint: host.URL, Creds: creds, Region: "us-east-1", Bucket: "b", Key: "x"}
	var rows []syncChunkDescriptor
	want := map[string]bool{}
	for i := 0; i < 1024; i++ {
		buf := []byte(fmt.Sprintf("descriptor cohort %08d", i))
		sum := sha256.Sum256(buf)
		name := hex.EncodeToString(sum[:])
		rows = append(rows, syncChunkDescriptor{SHA256: name, Length: int64(len(buf))})
		if i%8 == 0 {
			if e := putSyncChunk(context.Background(), cfg, name, buf); e != nil {
				t.Fatal(i, e)
			}
		} else {
			want[name] = true
		}
	}
	for _, width := range []int{32, 128} {
		discovery := syncDiscoveryResponse{MaxHashesPerBatch: width}
		for _, ms := range []int{0, 2, 12} {
			delay.Store(int64(time.Duration(ms) * time.Millisecond))
			for round := 0; round < 5; round++ {
				for i := 0; i < 4; i++ {
					arm := (i + round) % 4
					w := []int{1, 2, 1, 4}[arm]
					b := requests.Load()
					cpu := lr180CPU()
					at := time.Now()
					got, e := lr180Waves(cfg, discovery, rows, w)
					wall := time.Since(at).Nanoseconds()
					cpu = lr180CPU() - cpu
					sent := requests.Load() - b
					if e != nil || !reflect.DeepEqual(got, want) || sent != int64(len(rows)/width) {
						t.Fatal(width, ms, arm, e, sent)
					}
					fmt.Printf("LR180 %d %d %d %d %d %d %d\n", width, ms, round, arm, wall, cpu, sent)
				}
			}
		}
	}
	delay.Store(0)
	fails := map[string]string{rows[32].SHA256: "first", rows[64].SHA256: "later"}
	failures.Store(&fails)
	for _, w := range []int{1, 2, 4} {
		b := requests.Load()
		got, e := lr180Waves(cfg, syncDiscoveryResponse{MaxHashesPerBatch: 32}, rows, w)
		if got != nil || e == nil || !strings.Contains(e.Error(), "first") {
			t.Fatal(w, e, len(got))
		}
		fmt.Printf("LR180_FAILURE %d %d %v\n", w, requests.Load()-b, e)
	}
}

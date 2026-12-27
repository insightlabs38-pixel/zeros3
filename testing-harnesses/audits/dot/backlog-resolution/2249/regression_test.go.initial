package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativeSplitConsumerShardLoad2249(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(source, []byte{10})
	mk := func(i, id, key, when int, del bool) []byte {
		v := map[string]any{"key": fmt.Sprintf("line-%08d", key), "id": fmt.Sprintf("operation-%08d", id), "t": when, "body": string(lines[i%len(lines)])}
		if del {
			v["op"] = "delete"
		}
		b, e := json.Marshal(v)
		must(e)
		return b
	}
	var init bytes.Buffer
	var initial [][]byte
	for i := 0; i < 20000; i++ {
		b := mk(i, i, i, 100000+i, false)
		initial = append(initial, b)
		init.Write(b)
		init.WriteByte(10)
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("consume2249"))
	cred := Credentials{AccessKeyID: "LOCAL2249", SecretAccessKey: "NativeConsumerShardSelect"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cc := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	uri := "s3://consume2249/actual"
	sc, e := newStreamClient(cc, uri)
	must(e)
	_, e = sc.append(ctx, bytes.NewReader(init.Bytes()), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix_ms"}, At: -1})
	must(e)
	cfg := ConsumeConfig{Source: uri, Tree: newUUIDv7(), Rule: ConsumeRule{Key: "key", ID: "id", Time: "t", TimeFormat: "unix_ms", Order: "time", Delete: "op=delete"}, Shards: 256}
	r, e := Consume(ctx, cc, cfg)
	must(e)
	if r.Counts.Keys != 20000 {
		t.Fatal("initial actual native state", r.Counts)
	}
	cfgNoID := cfg
	cfgNoID.Tree = newUUIDv7()
	cfgNoID.Rule.ID = ""
	n, e := Consume(ctx, cc, cfgNoID)
	must(e)
	if n.Counts.Keys != 20000 {
		t.Fatal("no-ID native state")
	}
	var dup, narrow, mixed [][]byte
	for i := 0; i < 2000; i++ {
		dup = append(dup, initial[(i*97)%len(initial)])
		narrow = append(narrow, mk(i+40000, i+40000, i%4, 300000+i, false))
		if i%3 == 0 {
			mixed = append(mixed, dup[i])
		} else {
			mixed = append(mixed, mk(i+80000, i+80000, i%17, 50000+i, i%31 == 0))
		}
	}
	for _, x := range []struct {
		name, tree string
		events     [][]byte
	}{{"duplicate", cfg.Tree, dup}, {"narrow", cfg.Tree, narrow}, {"mixed", cfg.Tree, mixed}, {"noid-narrow", cfgNoID.Tree, narrow}} {
		t.Run(x.name, func(t *testing.T) {
			var p0 ConsumeProgress
			var put0, add0 map[string][]byte
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 2; j++ {
					arm := (rep + j) % 2
					h, e := openConsumer(cc, x.tree, 0)
					must(e)
					base := h.read
					var calls, stateCalls, idCalls int
					combined := func(i int) ([]byte, []byte, error) { calls += 2; stateCalls++; idCalls++; return h.shard(i) }
					split := func(i int, ids bool) ([]byte, error) {
						calls++
						if ids {
							idCalls++
							return h.file(fmt.Sprintf("ids/%02x.txt", i))
						}
						stateCalls++
						return h.file(fmt.Sprintf("state/%02x.jsonl", i))
					}
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					peak := before.HeapAlloc
					stop := make(chan struct{})
					var wg sync.WaitGroup
					wg.Add(1)
					go func() {
						defer wg.Done()
						tk := time.NewTicker(time.Millisecond)
						defer tk.Stop()
						for {
							select {
							case <-stop:
								return
							case <-tk.C:
								var z runtime.MemStats
								runtime.ReadMemStats(&z)
								peak = max(peak, z.HeapAlloc)
							}
						}
					}()
					start := time.Now()
					var p ConsumeProgress
					var put, add map[string][]byte
					off := h.p.Offset
					if arm == 0 {
						st, e := newStockConsume2249(h.p, combined)
						must(e)
						for _, b := range x.events {
							must(st.apply(off, b))
							off += int64(len(b) + 1)
						}
						put, add, e = st.files(false)
						must(e)
						p = st.p
					} else {
						st, e := newConsumeState(h.p, nil)
						must(e)
						st.loadPart = split
						for _, b := range x.events {
							must(st.apply(off, b))
							off += int64(len(b) + 1)
						}
						put, add, e = st.files(false)
						must(e)
						p = st.p
					}
					elapsed := time.Since(start)
					close(stop)
					wg.Wait()
					runtime.ReadMemStats(&after)
					peak = max(peak, after.HeapAlloc)
					if rep == 0 && j == 0 {
						p0, put0, add0 = p, put, add
					} else if !reflect.DeepEqual(p, p0) || !reflect.DeepEqual(put, put0) || !reflect.DeepEqual(add, add0) {
						t.Fatal("exact consumer state/ID append/progress", x.name, arm, p.Counts, p0.Counts)
					}
					t.Logf("actual %s arm=%d rep=%d calls=%d state_calls=%d id_calls=%d shard_bytes=%d dirty=%d add=%d peak_extra=%d alloc=%d wall=%s", x.name, arm, rep, calls, stateCalls, idCalls, h.read-base, len(put), len(add), peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
					h.close()
				}
			}
		})
	}
	h, e := openConsumer(cc, cfg.Tree, 0)
	must(e)
	st, e := newConsumeState(h.p, nil)
	must(e)
	tries := 0
	st.loadPart = func(i int, ids bool) ([]byte, error) {
		tries++
		if tries == 1 {
			return nil, fmt.Errorf("transient")
		}
		return []byte("operation-test\n"), nil
	}
	if st.getIDs(0) == nil || st.idsLoaded[0] {
		t.Fatal("failed id read marked loaded")
	}
	must(st.getIDs(0))
	if !st.ids[0]["operation-test"] {
		t.Fatal("retry lost state")
	}
	// Actual native stream continuation through independently loaded head.
	var suffix bytes.Buffer
	for _, b := range dup {
		suffix.Write(b)
		suffix.WriteByte(10)
	}
	_, e = sc.append(ctx, bytes.NewReader(suffix.Bytes()), StreamAppendConfig{At: -1})
	must(e)
	resumed, e := Consume(ctx, cc, cfg)
	must(e)
	if resumed.Counts.Duplicates != int64(len(dup)) || resumed.Counts.Keys != 20000 {
		t.Fatal("native resumed duplicates", resumed.Counts)
	}
	checked, e := CheckConsumer(ctx, cc, cfg.Tree, resumed.Generation)
	must(e)
	if !checked.Equal {
		t.Fatal("native stream check", checked)
	}
	// Actual store feed snapshot and subsequent updates (no ID state).
	must(s.CreateBucket("feed2249"))
	for i := 0; i < 8; i++ {
		_, e = s.PutObject("feed2249", fmt.Sprintf("key-%d", i), lines[i+100], "application/octet-stream", nil)
		must(e)
	}
	feed := ConsumeConfig{Source: "changes:feed2249/", Tree: newUUIDv7(), Shards: 16}
	fr, e := Consume(ctx, cc, feed)
	must(e)
	_, e = s.PutObject("feed2249", "key-4", lines[500], "application/octet-stream", nil)
	must(e)
	fr2, e := Consume(ctx, cc, feed)
	must(e)
	if fr2.Generation <= fr.Generation {
		t.Fatal("native feed did not advance")
	}
	fc, e := CheckConsumer(ctx, cc, feed.Tree, fr2.Generation)
	must(e)
	if !fc.Equal {
		t.Fatal("native feed exact", fc)
	}

	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeScopedFeedIdle2279(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	for _, kind := range []string{"bucket", "prefix", "whole"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("feed2279"))
			must(s.CreateBucket("other2279"))
			_, e = s.PutObject("feed2279", "in/actual", raw[5000:8000], "application/octet-stream", nil)
			must(e)
			cred := Credentials{AccessKeyID: "LOCAL2279", SecretAccessKey: "ScopedNativeFeedIdle"}
			srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			defer srv.Close()
			cc := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
			scope := "changes:s3://feed2279/"
			if kind == "prefix" {
				scope += "in/"
			}
			if kind == "whole" {
				scope = "changes:s3://"
			}
			cfg := ConsumeConfig{Source: scope, Tree: newUUIDv7(), Shards: 16}
			run := func() ConsumeResult {
				r, e := Consume(ctx, cc, cfg)
				must(e)
				h, e := openConsumer(cc, cfg.Tree, r.Generation)
				must(e)
				defer h.close()
				if r.Offset != h.p.Offset || r.Counts != h.p.Counts || r.Generation != h.gen {
					t.Fatal("return not durable", r, h.p)
				}
				return r
			}
			value := func(gen uint64, key string) *consumeEntry {
				h, e := openConsumer(cc, cfg.Tree, gen)
				must(e)
				defer h.close()
				st, e := newConsumeState(h.p, h.shard)
				must(e)
				i := st.shard(key)
				must(st.get(i))
				return st.shards[i][key]
			}
			result := run()
			key := "in/actual"
			if kind == "whole" {
				key = "feed2279/" + key
			}
			if v := value(result.Generation, key); v == nil || v.D {
				t.Fatal("source missing")
			}
			initial := result
			for i := 0; i < 5; i++ {
				result = run()
				if kind != "whole" && (result.Generation != initial.Generation || result.Offset != initial.Offset || result.Generations != 0 || result.Sent != 0) {
					t.Fatal("scoped idle advanced", result, initial)
				}
			}
			if kind == "whole" {
				if result.Generation != initial.Generation+5 || value(result.Generation, "/tree/"+cfg.Tree) == nil {
					t.Fatal("whole root behavior changed", result)
				}
			}
			// Two genuinely unrelated commits require a progress checkpoint for scoped feeds.
			prior := result
			for i := 0; i < 2; i++ {
				bucket, name := "other2279", fmt.Sprintf("key%d", i)
				if kind == "prefix" {
					bucket, name = "feed2279", fmt.Sprintf("out/key%d", i)
				}
				_, e = s.PutObject(bucket, name, raw[10000+i*100:11000+i*100], "application/octet-stream", nil)
				must(e)
			}
			result = run()
			if result.Generation <= prior.Generation || result.Offset <= prior.Offset {
				t.Fatal("unrelated commit checkpoint not advanced", result)
			}
			if kind != "whole" {
				durable := result
				result = run()
				if result.Generation != durable.Generation || result.Generations != 0 || result.Offset != durable.Offset {
					t.Fatal("after unrelated, idle repeats", result)
				}
			}
			// Matching source update and external typed-root transaction.
			old := result
			_, e = s.PutObject("feed2279", "in/actual", raw[15000:20000], "application/octet-stream", nil)
			must(e)
			external := newUUIDv7()
			tx, e := postTransaction(cc, &TransactionRequest{Roots: []TransactionRoot{{Tree: external, Create: true, Do: []FileTreeOp{{Op: "put", Path: "payload", Data: raw[20000:22000], Mtime: "@0.000000000"}}}}}, "")
			must(e)
			result = run()
			if result.Generation <= old.Generation {
				t.Fatal("matching update lost")
			}
			v := value(result.Generation, key)
			if v == nil || v.D {
				t.Fatal("new object missing")
			}
			var obj ChangeObject
			must(json.Unmarshal(v.V, &obj))
			if obj.Size != 5000 {
				t.Fatal("matching state", obj)
			}
			er := value(result.Generation, "/tree/"+external)
			if kind == "whole" {
				if er == nil {
					t.Fatal("external typed root lost")
				}
				var r ChangeRoot
				must(json.Unmarshal(er.V, &r))
				if r.Commitment != tx.Roots[0].Commitment {
					t.Fatal("external proof")
				}
			} else if er != nil {
				t.Fatal("scope widened")
			}
			check, e := CheckConsumer(ctx, cc, cfg.Tree, result.Generation)
			must(e)
			if !check.Equal {
				t.Fatal("exact consumer check", check)
			}
			if strings.Contains(scope, "feed2279") {
				stable := result
				result = run()
				if result.Generation != stable.Generation || result.Offset != stable.Offset {
					t.Fatal("steady idle after source update", result)
				}
			}
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
			t.Logf("actual %s: initial=%d durable=%d offset=%d matching and unrelated events exact", kind, initial.Generation, result.Generation, result.Offset)
		})
	}
}

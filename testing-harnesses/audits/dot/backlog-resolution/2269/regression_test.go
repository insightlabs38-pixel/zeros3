package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeFeedIdle2269(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	for _, kind := range []string{"bucket", "whole"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("feed2269"))
			_, e = s.PutObject("feed2269", "actual", raw[5000:8000], "application/octet-stream", nil)
			must(e)
			cred := Credentials{AccessKeyID: "LOCAL2269", SecretAccessKey: "NativeFeedIdle"}
			srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			defer srv.Close()
			cc := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
			ext := newUUIDv7()
			makeRoot := func(create bool, gen uint64, body []byte) TransactionRooted {
				root := TransactionRoot{Tree: ext, Create: create, Expect: gen, Do: []FileTreeOp{{Op: "put", Path: "actual", Data: body, Mtime: "@0.000000000"}}}
				r, e := postTransaction(cc, &TransactionRequest{Roots: []TransactionRoot{root}}, "")
				must(e)
				if len(r.Roots) != 1 {
					t.Fatal("external root")
				}
				return r.Roots[0]
			}
			first := makeRoot(true, 0, raw[9000:11000])
			if first.Generation != 1 {
				t.Fatal("first external root")
			}
			scope := "changes:s3://feed2269/"
			if kind == "whole" {
				scope = "changes:s3://"
			}
			cfg := ConsumeConfig{Source: scope, Tree: newUUIDv7(), Shards: 16}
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
			consumer, e := Consume(ctx, cc, cfg)
			must(e)
			initial := consumer.Generation
			objectKey := "actual"
			if kind == "whole" {
				objectKey = "feed2269/actual"
			}
			if v := value(consumer.Generation, objectKey); v == nil || v.D {
				t.Fatal("actual source object missing")
			}
			if v := value(consumer.Generation, "/tree/"+ext); v != nil {
				t.Fatal("documented snapshot scope changed")
			}
			second := makeRoot(false, first.Generation, raw[11000:15000])
			consumer, e = Consume(ctx, cc, cfg)
			must(e)
			if kind == "whole" {
				v := value(consumer.Generation, "/tree/"+ext)
				if v == nil || v.D {
					t.Fatal("actual external root event missing")
				}
				var root ChangeRoot
				must(json.Unmarshal(v.V, &root))
				if root.Generation != second.Generation || root.Commitment != second.Commitment {
					t.Fatal("exact root event", root, second)
				}
			} else if value(consumer.Generation, "/tree/"+ext) != nil {
				t.Fatal("bucket scope included root")
			}
			begin := consumer.Generation
			var made int
			var sent int64
			for i := 0; i < 5; i++ {
				before := consumer.Generation
				consumer, e = Consume(ctx, cc, cfg)
				must(e)
				made += consumer.Generations
				sent += consumer.Sent
				t.Logf("actual %s idle invocation %d generation %d->%d committed offset %d source events=%+v", kind, i, before, consumer.Generation, consumer.Offset, consumer.Feed)
			}
			if consumer.Generation <= begin || made == 0 {
				t.Fatal("expected current cursor feedback reference to observe generations")
			}
			chk, e := CheckConsumer(ctx, cc, cfg.Tree, consumer.Generation)
			must(e)
			if !chk.Equal {
				t.Fatal("documented object scope check", chk)
			}
			if kind == "whole" && value(consumer.Generation, "/tree/"+cfg.Tree) == nil {
				t.Fatal("expected current own root event")
			}
			t.Logf("%s no application data changes: initial generation %d, five idle calls made %d generations, sent %d bytes, final generation %d; object check equal; typed roots from post-snapshot transactions only", kind, initial, made, sent, consumer.Generation)
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}

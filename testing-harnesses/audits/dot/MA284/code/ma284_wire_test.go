package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMA284NativeWireProof(t *testing.T) {
	type item struct {
		body  []byte
		proof imageObject
		fail  string
	}
	cases := map[string]item{}
	rng := rand.New(rand.NewPCG(8284, 39))
	for _, n := range []int{2, 64, 128, 256, 1024, 2048} {
		for shape := range 4 {
			have := makeMembers284(n, rng)
			length := have[n-1].Offset + have[n-1].Size
			need := slices.Clone(have)
			rng.Shuffle(n, func(i, j int) { need[i], need[j] = need[j], need[i] })
			fail := ""
			switch shape {
			case 1:
				need = need[:max(n/8, 1)]
			case 2:
				rng.Shuffle(n, func(i, j int) { have[i], have[j] = have[j], have[i] })
			case 3:
				need[n-1].ID += "-missing"
				fail = need[n-1].ID
			}
			body := make([]byte, length)
			for i := range body {
				body[i] = byte(i/113 + i*23)
			}
			tr, e := json.Marshal(remoteBundleTrailer{Members: have})
			if e != nil {
				t.Fatal(e)
			}
			body = append(body, tr...)
			body = binary.LittleEndian.AppendUint64(body, uint64(len(tr)))
			body = append(body, remoteBundleMagic...)
			key := fmt.Sprintf("%d-%d", n, shape)
			cases[key] = item{body: body, proof: imageObject{members: need, entry: remoteRootEntry{Kind: 2, Size: int64(len(body)), SHA256: sha256.Sum256(body)}}, fail: fail}
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/test/test/")
		it, ok := cases[key]
		if !ok || r.Method != "GET" || r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(it.body)))
		w.Write(it.body)
	}))
	defer srv.Close()
	rs := newRemoteStore(remoteConfig{Endpoint: srv.URL, Bucket: "test", StoreID: "test", Region: "us-east-1"})
	defer rs.close()
	rs.creds = Credentials{AccessKeyID: "MA284_LOCAL_TEST", SecretAccessKey: "ma284-local-test-only"}
	ctx := context.Background()
	for key, it := range cases {
		a, b := ma284StockVerifyRemoteObject(ctx, rs, key, &it.proof), verifyRemoteObject(ctx, rs, key, &it.proof)
		if fmt.Sprint(a) != fmt.Sprint(b) || ((a == nil) != (it.fail == "")) || (a != nil && !strings.Contains(a.Error(), it.fail)) {
			t.Fatal(key, a, b, it.fail)
		}
	}
	if testing.Short() {
		return
	}
	for _, key := range []string{"2-0", "64-0", "128-0", "256-0", "256-1", "1024-0", "1024-2", "2048-0"} {
		it := cases[key]
		count := max(3, min(20, (24<<20)/len(it.body)))
		for r := range 7 {
			for q := range 3 {
				arm := (r + q) % 3
				f := ma284StockVerifyRemoteObject
				if arm == 1 {
					f = verifyRemoteObject
				}
				start := time.Now()
				for range count {
					if err := f(ctx, rs, key, &it.proof); err != nil {
						t.Fatal(err)
					}
				}
				fmt.Printf("WIRE284 %s %d %d %d %d %d\n", key, r, arm, count, len(it.body), time.Since(start).Nanoseconds())
			}
		}
	}
}

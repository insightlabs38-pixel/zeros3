package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMA4748PricedReadSpans(t *testing.T) {
	mount := os.Getenv("MA4748_FS")
	if mount == "" {
		t.Fatal("missing fixture filesystem")
	}
	for _, survivors := range []int{1, 8, 24} {
		for _, price := range []int64{0, 4 << 10, 16 << 10, 64 << 10} {
			for _, geometry := range []string{"contiguous", "spread"} {
				t.Run(fmt.Sprintf("live%d/%d/%s", survivors, price, geometry), func(t *testing.T) {

					must := func(e error) {
						t.Helper()
						if e != nil {
							t.Fatal(e)
						}
					}
					r, wire, gets := remoteMA4748(t)
					root, e := os.MkdirTemp(mount, "ma4748-")
					must(e)
					defer os.RemoveAll(root)
					defer closeRemoteStore(root)
					s, e := OpenStore(root)
					must(e)
					defer func() {
						if s != nil {
							s.Close()
						}
					}()
					reopen := func() { s, e = OpenStore(root); must(e) }
					closeStore := func() { s.Close(); s = nil }
					must(s.CreateBucket("b"))
					const n = 32
					b, e := s.newPackBuilder(tierCold, nil, n)
					must(e)
					bodies := map[string][]byte{}
					for i := range n {
						p := df121Rand(uint64(i+1), 6144)
						sum := sha256.Sum256(p)
						key := fmt.Sprintf("k%02d", i)
						bodies[key] = p
						b.addEncoded(sum, len(p), p, packCodecRaw)
					}
					path, ent, e := b.Finish()
					must(e)
					if len(ent) != n {
						t.Fatal("missing initial pack rows", len(ent))
					}
					_, e = s.publishPack(tierCold, path, ent)
					must(e)
					for i := range n {
						key := fmt.Sprintf("k%02d", i)
						p := bodies[key]
						sum, md := sha256.Sum256(p), md5.Sum(p)

						refs := []chunkRef{{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(p))}}
						m := buildManifestV1FromRefs(refs, int64(len(p)), sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
						_, _, e = s.publish(publicationIntent{bucket: "b", key: key, man: m})
						must(e)
					}
					closeStore()
					df22Init(t, root, r, fmt.Sprintf("ma4748/%d/%d/%s", survivors, price, geometry))
					reopen()
					opt := DefaultRemoteOffloadOptions()
					opt.Apply = true
					old, e := s.remoteOffload(opt)
					must(e)
					if old.Objects != 1 || old.VerifyBytes != old.ObjectBytes || old.ObjectBytes <= 0 {
						t.Fatalf("invalid initial offload %+v", old)
					}
					for i := range n {
						keep := i < survivors
						if geometry == "spread" {
							keep = (i+1)*survivors/n > i*survivors/n
						}
						if keep {
							continue
						}
						k := fmt.Sprintf("k%02d", i)
						must(s.DeleteObject("b", k))
						delete(bodies, k)
					}
					s.maintPruneHistory(0)
					closeStore()
					gc, e := gcCollect(root, true)
					must(e)
					if !gc.LiveSetOK {
						t.Fatal("incomplete live set")
					}
					reopen()
					rs, e := remoteStoreFor(root)
					must(e)
					list := func() (int, int64) {
						rows, e := rs.list(context.Background(), "")
						must(e)
						count := 0
						var size int64
						for _, row := range rows {
							if remoteObjectKeyOK(row.Key) {
								count++
								size += row.Size
							}
						}
						return count, size
					}
					beforeCount, before := list()
					if beforeCount != 1 || before != old.ObjectBytes {
						t.Fatal("initial retention differs", beforeCount, before)
					}
					state := s.packSnap()
					var spans []spanMA4748
					for _, p := range bodies {
						digest := sha256.Sum256(p)
						loc, ok := state.lookup(digest)
						if !ok || loc.codec != packCodecRaw {
							t.Fatal("not raw or missing")
						}
						entry := state.locEntry(digest, loc)
						body := remoteBodyAt(state.packs[loc.pack].path)
						if body == nil {
							t.Fatal("missing remote source")
						}
						start := body.side.Offset + int64(entry.off) - entry.recHdr()
						stop := body.side.Offset + int64(entry.off) + int64(entry.stored)
						spans = append(spans, spanMA4748{start, stop, entry, p, body})
					}
					slices.SortFunc(spans, func(a, b spanMA4748) int { return cmp.Compare(a.start, b.start) })
					groups, pred, wantCost := planMA4748(spans, price)
					// An independent bounded enumeration validates the optimizer
					// exactly on small cells; larger cells still run all ranges.
					if len(spans) <= 8 && bruteMA4748(spans, price) != wantCost {
						t.Fatal("shortest path disagrees with independent cut masks")
					}
					bytes0, gets0 := wire.Load(), gets.Load()
					for _, g := range groups {
						lo, hi := spans[g[0]].start, spans[g[1]-1].stop
						side := spans[g[0]].body.side
						buf := make([]byte, hi-lo)
						must(rs.readAt(side.Key, side.ObjectSize, buf, lo, false))
						for _, r := range spans[g[0]:g[1]] {
							pos := r.start - lo
							if !packRecordHeaderOK(buf[pos:pos+r.e.recHdr()], r.e) {
								t.Fatalf("invalid record header at %d", r.start)
							}
							payload := buf[pos+r.e.recHdr() : r.stop-lo]
							if sha256.Sum256(payload) != r.e.sha || !bytes.Equal(payload, r.bodyBytes) {
								t.Fatal("authenticated payload differs")
							}
						}
					}
					observed, reqs := wire.Load()-bytes0, gets.Load()-gets0
					if int(reqs) != len(groups) || observed != pred || observed+price*reqs != wantCost {
						t.Fatalf("wire read differs from plan %d/%d, %d/%d", observed, pred, reqs, len(groups))
					}
					t.Logf("MA4748 geometry=%s live=%d price=%d source_read=%d gets=%d cost=%d", geometry, survivors, price, observed, reqs, wantCost)
				})
			}
		}
	}
}

type spanMA4748 struct {
	start, stop int64
	e           packEntry
	bodyBytes   []byte
	body        *remoteBody
}

const capMA4748 int64 = 128 << 10

func planMA4748(rs []spanMA4748, price int64) ([][2]int, int64, int64) {
	n := len(rs)
	cost := make([]int64, n+1)
	next := make([]int, n)
	for i := n - 1; i >= 0; i-- {
		cost[i] = math.MaxInt64
		for j := i + 1; j <= n; j++ {
			length := rs[j-1].stop - rs[i].start
			if length > capMA4748 || rs[j-1].body.side.Key != rs[i].body.side.Key {
				break
			}
			if q := length + price + cost[j]; q < cost[i] {
				cost[i] = q
				next[i] = j
			}
		}
	}
	var out [][2]int
	var sum int64
	for i := 0; i < n; {
		j := next[i]
		if j <= i {
			panic("no legal range")
		}
		out = append(out, [2]int{i, j})
		sum += rs[j-1].stop - rs[i].start
		i = j
	}
	return out, sum, cost[0]
}

func bruteMA4748(rs []spanMA4748, price int64) int64 {
	result := int64(math.MaxInt64)
	for m := 0; m < 1<<(len(rs)-1); m++ {
		var value int64
		start := 0
		for j := range rs {
			if j == len(rs)-1 || m&(1<<j) != 0 {
				length := rs[j].stop - rs[start].start
				if length > capMA4748 || rs[j].body.side.Key != rs[start].body.side.Key {
					value = math.MaxInt64
					break
				}
				value += length + price
				start = j + 1
			}
		}
		result = min(result, value)
	}
	return result
}

type countMA4748 struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w countMA4748) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w countMA4748) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.n.Add(int64(n))
	return n, e
}

func remoteMA4748(t *testing.T) (*df22Remote, *atomic.Int64, *atomic.Int64) {
	t.Helper()
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	t.Cleanup(func() { remoteDiskCacheBytes = oldDisk })
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	if e = s.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	c := Credentials{AccessKeyID: "AKIAMA4748REMOTEACCESS", SecretAccessKey: "MA4748LocalFixtureSecret01234567890"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", c.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", c.SecretAccessKey)
	handler := NewServer(s, c, "us-east-1")
	var n, gets atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && (strings.Contains(r.URL.Path, "/packs/") || strings.Contains(r.URL.Path, "/bundles/")) {
			gets.Add(1)
			w = countMA4748{w, &n}
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return &df22Remote{url: srv.URL, store: s, bucket: "remote-packs"}, &n, &gets
}

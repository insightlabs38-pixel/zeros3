package main

import (
	"bytes"
	"compress/gzip"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

type meter1190 struct {
	req, raw, modeled, branchRaw, branchSent, mac int64
	calls                                         [6]int64
}

func (m *meter1190) plus(a meter1190) {
	m.req += a.req
	m.raw += a.raw
	m.modeled += a.modeled
	m.branchRaw += a.branchRaw
	m.branchSent += a.branchSent
	m.mac += a.mac
	for i, x := range a.calls {
		m.calls[i] += x
	}
}
func peer1190(t *testing.T, tree *projectionTree, arm int, side byte) (projectionPeer, *meter1190) {
	t.Helper()
	var tok [16]byte
	tok[0] = side
	ent := &projectionCacheEntry{tree: tree, token: tok, bucketExists: true}
	sc := projectionScope{bucket: "owned-local-fixture", prefix: "scope", boundary: tree.boundary}
	secret := fmt.Sprintf("disposable-local-test-%d", side)
	m := &meter1190{}
	var buf bytes.Buffer
	z, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	var bm, back []byte
	ex := func(op byte, token [16]byte, data []byte) ([]byte, error) {
		if op != projectionRootRequest && token != tok {
			return nil, errProjectionStale
		}
		body := projectionRequestBody(sc, op, token, data)
		raw, e := projectionQuery(ent, op, data)
		if e != nil {
			return nil, e
		}
		tag := projectionWireMAC(secret, body, raw)
		decoded := raw
		size := len(raw)
		if op == projectionBranchesRequest {
			m.branchRaw += int64(len(raw))
			if arm != 0 {
				// Reference framing charges a one-byte selector even on raw fallback.
				size++
				if len(data) < 2 {
					return nil, fmt.Errorf("known branch request")
				}
				width := int(data[1])
				if arm == 1 {
					bm = bitmap1188(bm, raw, width)
					if len(bm) < len(raw) {
						size = len(bm) + 1
						back = unbitmap1188(back, bm, len(raw)/width, width)
						decoded = back
					}
				} else {
					buf.Reset()
					z.Reset(&buf)
					if _, e = z.Write(raw); e != nil {
						return nil, e
					}
					if e = z.Close(); e != nil {
						return nil, e
					}
					if buf.Len() < len(raw) {
						size = buf.Len() + 1
						r, e := gzip.NewReader(bytes.NewReader(buf.Bytes()))
						if e != nil {
							return nil, e
						}
						decoded, e = io.ReadAll(r)
						r.Close()
						if e != nil {
							return nil, e
						}
					}
				}
			}
			m.branchSent += int64(size)
		}
		if !bytes.Equal(raw, decoded) {
			return nil, fmt.Errorf("exact decoded wire reference")
		}
		check := projectionWireMAC(secret, body, decoded)
		if !hmac.Equal(check[:], tag[:]) {
			return nil, fmt.Errorf("exact existing response MAC")
		}
		m.req += int64(len(body))
		m.raw += int64(len(raw))
		m.modeled += int64(size)
		m.mac += 32
		m.calls[op]++
		return bytes.Clone(decoded), nil
	}
	return projectionPeer{boundary: tree.boundary, exchange: ex}, m
}
func TestBacklogProjectionFull1190(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1190_ROOT")
	files := []string{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-25.dex", "clr112-corpus/newtonsoft.json-13.0.2.dll", "clr112-corpus/newtonsoft.json-13.0.4.dll", "ckshard700-native/base-qkv.safetensors", "ckshard700-native/instruct-qkv.safetensors", "pq245-study/fixtures/wide-1024-stats.parquet", "pq245-study/fixtures/wide-1024-nostats.parquet"}
	var sums [][32]byte
	for _, p := range files {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		s := sha256.Sum256(b)
		v, e := projectionIdentity(syncIdentity{sha: s, known: true, size: int64(len(b)), contentType: "application/octet-stream"})
		if e != nil {
			t.Fatal(e)
		}
		sums = append(sums, v)
		t.Logf("input1190 %s %x", p, s)
	}
	boundary := sha256.Sum256([]byte("owned-projection-full-1190"))
	for _, n := range []int{256, 4096, 65536, 131072} {
		rows := make([]projectionRow, n)
		for i := range rows {
			rows[i] = newProjectionRow(boundary, fmt.Sprintf("path/%08d", i), sums[i%len(sums)])
		}
		a, e := newProjectionTree(boundary, rows)
		if e != nil {
			t.Fatal(e)
		}
		for _, changes := range []int{1, 16, 128, min(n, 1024)} {
			rng := rand.New(rand.NewPCG(uint64(n), uint64(changes)))
			edited := slices.Clone(rows)
			for i, k := range rng.Perm(n)[:changes] {
				key := rows[k].key
				if i%3 == 1 {
					key = fmt.Sprintf("new/%08d", k)
				}
				edited[k] = newProjectionRow(boundary, key, sums[(k+1)%len(sums)])
			}
			b, e := newProjectionTree(boundary, edited)
			if e != nil {
				t.Fatal(e)
			}
			for _, strict := range []bool{false, true} {
				var oracle projectionPlan
				for rot := 0; rot < 3; rot++ {
					for j := 0; j < 3; j++ {
						arm := (rot + j) % 3
						pa, ma := peer1190(t, a, arm, 1)
						pb, mb := peer1190(t, b, arm, 2)
						st := time.Now()
						cpu := cpu1188()
						var p projectionPlan
						if strict {
							if e = projectionOpenPair(&pa, &pb); e == nil {
								p, e = projectionTraverse(&pa, &pb, false, true)
							}
						} else {
							p, e = projectionCompare(&pa, &pb, false)
						}
						elapsed, cp := time.Since(st), cpu1188()-cpu
						if e != nil {
							t.Fatal("native full comparison", e)
						}
						if rot == 0 && j == 0 {
							oracle = p
						} else if !reflect.DeepEqual(oracle, p) {
							t.Fatal("exact full plan")
						}
						if pa.root != a.root() || pb.root != b.root() {
							t.Fatal("exact full roots")
						}
						ma.plus(*mb)
						t.Logf("projfull1190 rows=%d changed=%d strict=%t rot=%d arm=%d rounds=%d edits=%d req=%d raw=%d modeled=%d mac=%d branch_raw=%d branch_sent=%d calls=%v cpu_ns=%d wall_ns=%d", n, changes, strict, rot, arm, p.rounds, len(p.edits), ma.req, ma.raw, ma.modeled, ma.mac, ma.branchRaw, ma.branchSent, ma.calls, cp, elapsed.Nanoseconds())
					}
				}
			}
		}
	}
}

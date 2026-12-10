package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func ma951Archive(t *testing.T, name string) []byte {
	t.Helper()
	raw, e := os.ReadFile("../../ma849/archives/curl-8_17_0.tar.gz")
	mustOK(t, e)
	gz, e := gzip.NewReader(bytes.NewReader(raw))
	mustOK(t, e)
	plain := make([]byte, 4<<20)
	_, e = io.ReadFull(gz, plain)
	mustOK(t, e)
	mustOK(t, gz.Close())
	var output bytes.Buffer
	z := zip.NewWriter(&output)
	add := func(name string, mode uint16, data []byte) {
		w, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: mode})
		mustOK(t, e)
		_, e = w.Write(data)
		mustOK(t, e)
	}
	switch name {
	case "small-mixed":
		add("stored", zip.Store, raw[:24<<10])
		add("deflated", zip.Deflate, plain[:64<<10])
	case "entry-fanout":
		for i := 0; i < 128; i++ {
			data := plain[i*32768 : (i+1)*32768]
			mode := uint16(zip.Deflate)
			if i%9 == 0 {
				mode = zip.Store
			}
			add(fmt.Sprintf("entry/%03d", i), mode, data)
		}
	case "wide-deflate":
		add("large", zip.Deflate, plain)
		add("tail", zip.Store, raw[:33<<10])
	}
	mustOK(t, z.Close())
	return output.Bytes()
}

var ma951Exact atomic.Bool
var ma951Owned sync.Map

func TestMA951ZipRetainedBudget(t *testing.T) {
	l := newAuthLab(t)
	wide := ma951Archive(t, "wide-deflate")
	small := ma951Archive(t, "small-mixed")
	type archive struct {
		key  string
		wire []byte
		kind string
	}
	list := []archive{}
	published := map[[32]byte]bool{}
	for i := range 20 {
		in := wide
		group := "wide"
		if i >= 18 {
			in = small
			group = "peer"
		}
		if !bytes.Equal(in[len(in)-22:len(in)-18], []byte{'P', 'K', 5, 6}) || binary.LittleEndian.Uint16(in[len(in)-2:]) != 0 {
			t.Fatal("test archive needs an empty ZIP comment")
		}
		comment := fmt.Sprintf("zeroS3-fixture-%02d", i)
		data := append(binary.LittleEndian.AppendUint16(append([]byte(nil), in[:len(in)-2]...), uint16(len(comment))), []byte(comment)...)
		key := fmt.Sprintf("r-%02d.zip", i)
		l.put(key, data)
		root, can, e := l.s.repConstructCanon(l.man(key), nil, 0, nil, false)
		mustOK(t, e)
		if !published[can.SHA] {
			plain, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
			mustOK(t, e)
			h, e := g1Pin(l.s, plain)
			mustOK(t, e)
			if h != can.SHA {
				t.Fatal("canonical body digest differs")
			}
			published[can.SHA] = true
		}
		mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(data), Size: int64(len(data)), Gen: 1, Depth: 1, Form: authFormRep, Root: root, Bases: []xdBaseRef{{SHA: can.SHA, Size: can.Size}}, Sketch: make([]uint64, 16)}))
		can.close()
		list = append(list, archive{key, data, group})
	}
	if len(published) != 2 {
		t.Fatal("fixture variants should share both canonical bodies")
	}
	cr := Credentials{AccessKeyID: "MA951_LOCAL", SecretAccessKey: "local-fixture-only"}
	sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
	srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
	defer srv.Close()
	for _, budget := range []int64{2 << 20, 4 << 20} {
		for round := range 5 {
			for j := range 2 {
				exact := (round+j)%2 == 1
				ma951Exact.Store(exact)
				rc := newRepReadCache(budget)
				l.s.rep.rc.Store(rc)
				routes := l.s.rep.rangeReads.Load()
				var peer []int64
				for k := range 5 {
					for i := range list {
						x := list[(i+3*k)%len(list)]
						lo, n := len(x.wire)-43, 41
						w := time.Now()
						res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/"+x.key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+n-1)})
						b, e := io.ReadAll(res.Body)
						res.Body.Close()
						mustOK(t, e)
						if res.StatusCode != 206 || !bytes.Equal(b, x.wire[lo:lo+n]) {
							t.Fatal("wrong signed raw ZIP bytes")
						}
						if x.kind == "peer" && k > 0 {
							peer = append(peer, time.Since(w).Nanoseconds())
						}
					}
				}
				if l.s.rep.rangeReads.Load()-routes != int64(5*len(list)) {
					t.Fatal("did not route all ZIP ranges natively")
				}
				rc.mu.Lock()
				var actual, charged int64
				var count int
				for id, e := range rc.derived {
					if _, ok := e.v.([]zipSeg); !ok {
						continue
					}
					x, ok := ma951Owned.Load(id)
					if !ok {
						t.Fatal("ZIP capacity observation missing")
					}
					v := x.(int64)
					if exact && v != e.cost {
						t.Fatal("precise estimator diverged")
					}
					actual += v
					charged += e.cost
					count++
				}
				reported := rc.cost
				rc.mu.Unlock()
				if exact && (actual > budget || reported > budget) {
					t.Fatal("reported ZIP budget exceeded")
				}
				sort.Slice(peer, func(i, j int) bool { return peer[i] < peer[j] })
				t.Logf("MA951 budget=%d round=%d exact=%v retained=%d lower=%d charged=%d reported=%d peerp95=%d", budget, round, exact, count, actual, charged, reported, peer[(len(peer)*95-1)/100])
			}
		}
	}
	ma951Exact.Store(false)
}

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
	"testing"
	"time"
	"unsafe"
)

func ma960Archive(t *testing.T, name string) []byte {
	t.Helper()
	raw, e := os.ReadFile("../../ma808/inputs/git.tar.gz")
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

func TestMA960ZipRetainedBudget(t *testing.T) {
	l := newAuthLab(t)
	wide := ma960Archive(t, "wide-deflate")
	small := ma960Archive(t, "small-mixed")
	type archive struct {
		key  string
		wire []byte
		kind string
	}
	list := []archive{}
	published := map[[32]byte]bool{}
	charges := map[[32]byte]int64{}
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

		src := l.s.newRepSource(root.Descs, nil)
		check := &repEnv{Src: src, Limits: repProdLimits}
		parsed, e := check.open(root.Rep)
		mustOK(t, e)
		table, e := readTable(parsed, len(parsed.Rep.Members)-1, zipMaxTable+16)
		mustOK(t, e)
		segs, e := zipParse(parsed)
		mustOK(t, e)
		if unsafe.Sizeof(zipSeg{}) > 120 || unsafe.Sizeof([]byte(nil)) > 24 {
			t.Fatal("architecture exceeds conservative cache estimate")
		}
		lower := int64(cap(table)) + int64(cap(segs))*int64(unsafe.Sizeof(zipSeg{}))
		for _, seg := range segs {
			lower += int64(cap(seg.units)) * int64(unsafe.Sizeof([]byte(nil)))
		}
		charges[root.Rep] = lower
		src.close()
		can.close()

		list = append(list, archive{key, data, group})
	}
	if len(published) != 2 {
		t.Fatal("fixture variants should share both canonical bodies")
	}
	l.offline(func() {})
	cr := Credentials{AccessKeyID: "MA960_LOCAL", SecretAccessKey: "local-fixture-only"}
	sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
	srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
	defer srv.Close()
	for _, ix := range []int{0, len(list) - 1} {
		x := list[ix]
		res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/"+x.key, nil, nil)
		got, e := io.ReadAll(res.Body)
		res.Body.Close()
		mustOK(t, e)
		if res.StatusCode != 200 || !bytes.Equal(got, x.wire) {
			t.Fatal("whole signed ZIP changed")
		}
	}

	for _, budget := range []int64{2 << 20, 4 << 20, repReadCacheBytes} {
		for round := range 2 {
			{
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
					v, ok := charges[id]
					if !ok || e.cost < v || e.cost-v > int64(len(e.v.([]zipSeg)))*16 {
						t.Fatal("unexpected ZIP backing charge", v, e.cost)
					}
					actual += v
					charged += e.cost
					count++
				}
				reported := rc.cost
				rc.mu.Unlock()
				if actual > budget || reported > budget {
					t.Fatal("reported ZIP budget exceeded")
				}
				sort.Slice(peer, func(i, j int) bool { return peer[i] < peer[j] })
				t.Logf("MA960 budget=%d round=%d retained=%d lower=%d charged=%d reported=%d peerp95=%d", budget, round, count, actual, charged, reported, peer[(len(peer)*95-1)/100])
			}
		}
	}
}

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma999Decoded atomic.Int64

type ma999Input struct {
	name string
	raw  []byte
	code exeRegion
}

func TestMA999CompactResidency(t *testing.T) {
	files := []string{"link-linux", "asm-windows.exe"}
	var inputs []ma999Input
	for _, f := range files {
		raw, e := os.ReadFile("../../ma992/data/" + f)
		mustOK(t, e)
		im, e := exeParse(raw)
		mustOK(t, e)
		var best exeRegion
		for _, r := range im.regions {
			if r.code && r.size > best.size {
				best = r
			}
		}
		if best.size < 2<<20 {
			t.Fatal("native wide range fixture too small")
		}
		inputs = append(inputs, ma999Input{f, raw, best})
	}
	l := newAuthLab(t)
	const count = 20
	ids := make(map[[32]byte]bool, count)
	keys := make([]string, count)
	for i := range count {
		in := inputs[i%len(inputs)]
		keys[i] = fmt.Sprintf("artifact-%02d", i)
		body := append(bytes.Clone(in.raw), []byte("ZeroS3 exact cache cohort")...)
		body = binary.LittleEndian.AppendUint64(body, uint64(i))
		l.put(keys[i], body)
		delete(l.want, keys[i])
		root, can, e := l.s.repConstructCanon(l.man(keys[i]), nil, 0, nil, true)
		mustOK(t, e)
		canonical, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
		mustOK(t, e)
		id, e := g1Pin(l.s, canonical)
		mustOK(t, e)
		if id != can.SHA || ids[root.Rep] {
			t.Fatal("native representation identity differs or repeats")
		}
		ids[root.Rep] = true
		mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(body), Size: int64(len(body)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: id, Size: can.Size}}, Sketch: make([]uint64, 16)}))
		can.close()
	}
	cr := Credentials{AccessKeyID: "MA999_LOCAL", SecretAccessKey: "local-fixture-only"}
	signer := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
	srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
	defer srv.Close()
	read := func(i int, off, n int64) {
		in := inputs[i%len(inputs)]
		exact := fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, len(in.raw)+len("ZeroS3 exact cache cohort")+8)
		h := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)}
		old := l.s.rep.rangeReads.Load()
		resp := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/"+keys[i], nil, h)
		got, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		mustOK(t, e)
		if resp.StatusCode != 206 || resp.Header.Get("Content-Range") != exact || !bytes.Equal(got, in.raw[off:off+n]) || l.s.rep.rangeReads.Load() != old+1 {
			t.Fatal("not an exact native signed range")
		}
	}
	modes := []int64{0, 1, 3, 8}
	defer ma997Mode.Store(0)
	for round := range 5 {
		for j := range modes {
			arm := modes[(j+round)%len(modes)]
			ma997Mode.Store(arm)
			for _, budget := range []int64{5 << 20, 20 << 20} {
				rc := newRepReadCache(budget)
				l.s.rep.rc.Store(rc)
				runtime.GC()
				var ma, mb, mc runtime.MemStats
				runtime.ReadMemStats(&ma)
				r0 := ma999Decoded.Load()
				begin := time.Now()
				for cycle := range 4 {
					for i := range count {
						src := inputs[i%len(inputs)]
						off := src.code.off + int64(103+(i*131+cycle*17)%4096)
						n := int64(4096)
						if (i+cycle)%5 == 0 {
							n = 65536
						}
						read(i, off, n)
					}
				}
				wall := time.Since(begin)
				r1 := ma999Decoded.Load()
				runtime.ReadMemStats(&mb)
				runtime.GC()
				runtime.ReadMemStats(&mc)
				rc.mu.Lock()
				occupied, n, executable, charge := len(rc.derived), 0, 0, rc.cost
                for _,x:=range rc.derived{
                 if unit,ok:=x.v.(*exeTables);ok{
                  executable++
                  if unit.compact!=nil{n++}
                 }
                }
                rc.mu.Unlock()
                t.Logf("MA999 mixed budget=%d round=%d arm=%d parse=%d entries=%d exe=%d flat=%d charge=%d B=%d heap=%d wall=%d",budget,round,arm,r1-r0,occupied,executable,n,charge,mb.TotalAlloc-ma.TotalAlloc,int64(mc.HeapAlloc)-int64(ma.HeapAlloc),wall.Nanoseconds())
                if charge>budget||n>occupied||((arm==1||arm==3)&&n==0)||((arm==0||arm==8)&&n!=0){t.Fatalf("unexpected cache admission/charge: %d of %d executable tables compact, %d total",n,executable,occupied)}
            }
			for j, in := range inputs {
				var reads [4]int64
				for k := range reads {
					l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
					start := time.Now()
					read(j, in.code.off+int64(9+3*k), 2<<20)
					reads[k] = time.Since(start).Nanoseconds()
				}
				t.Logf("MA999 wide file=%s round=%d arm=%d n0=%d n1=%d n2=%d n3=%d", in.name, round, arm, reads[0], reads[1], reads[2], reads[3])
			}
		}
	}
}

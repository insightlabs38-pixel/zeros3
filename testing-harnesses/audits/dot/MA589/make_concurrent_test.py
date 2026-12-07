#!/usr/bin/env python3
import pathlib, sys
p=pathlib.Path(sys.argv[1]).read_text()
p=p[:p.index('\t\t\tvar tiled')]
p=p.replace('TestMA583SignedStructuredBaseRecipe','TestMA589ConcurrentSignedRecipe')
p=p.replace('"runtime"','"runtime"\n "runtime/metrics"\n "slices"\n "sync"')
p+='''			creds := Credentials{AccessKeyID: "audit-fixture-key", SecretAccessKey: "ephemeral-local-test-only"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: defaultRegion}
			var calls, bytesRead, chunks atomic.Int64
			old := repSourceObserver
			repSourceObserver = func(st repReadStats, _ repCodecTrace) {
				calls.Add(1)
				bytesRead.Add(st.LogicalBytes)
				chunks.Add(st.Chunks)
			}
			defer func() { repSourceObserver = old }()
			l.put("alternate", alt)
			envelope, refs, e := xdEncode([]xdSrc{{h, a}}, alt, 64<<10)
			mustOK(t, e)
			if len(refs) != 1 {t.Fatal("expected one declared base")}
			pieces, e := l.s.authWritePieces(ctx, envelope)
			mustOK(t, e)
			sum := sha256.Sum256(alt)
			rr := &authRecord{SHA: sum, Size: int64(len(alt)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
			_, _, e = l.s.authProveContext(ctx, rr, nil, 0)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(rr))
			fallback := l.s.auth.fallbacks.Load()
			ts := httptest.NewServer(NewServer(l.s, creds, defaultRegion))
			defer ts.Close()
			client := ts.Client()
			tr := client.Transport.(*http.Transport)
			tr.MaxIdleConnsPerHost = 16
			tr.MaxConnsPerHost = 16
			const n = 4096
			const count = 96
			for _, workers := range []int{1,4,16} {
				tr.CloseIdleConnections()
				calls.Store(0)
				bytesRead.Store(0)
				chunks.Store(0)
				runtime.GC()
				var prior, post, ending runtime.MemStats
				runtime.ReadMemStats(&prior)
				stop := make(chan struct{})
				peak := make(chan uint64, 1)
				stat := []metrics.Sample{{Name:"/memory/classes/heap/objects:bytes"}}
				go func() {
					tick := time.NewTicker(2*time.Millisecond)
					defer tick.Stop()
					var highest uint64
					for {
						metrics.Read(stat)
						highest = max(highest, stat[0].Value.Uint64())
						select {case <-stop: peak <- highest;return;case <-tick.C:}
					}
				}()
				start := make(chan struct{})
				var wg sync.WaitGroup
				var exact atomic.Int64
				var latency [count]int64
				for w:=range workers { wg.Add(1);go func() {
					defer wg.Done()
					<-start
					for i:=w;i<count;i+=workers {
						off:=(i*104729)%(len(alt)-n+1)
						if i==1 {off=len(alt)-n}
						one:=time.Now()
						r:=doSignedRequest(t, client, ts.URL, signer, http.MethodGet, "/b/alternate", nil, map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+n-1)})
						got,e:=io.ReadAll(r.Body)
						r.Body.Close()
						if e!=nil || r.StatusCode!=http.StatusPartialContent || r.Header.Get("Content-Range")!=fmt.Sprintf("bytes %d-%d/%d",off,off+n-1,len(alt)) || !bytes.Equal(got,alt[off:off+n]) {t.Errorf("signed receipt did not match: off=%d size=%d err=%v",off,n,e);return}
						latency[i]=time.Since(one).Nanoseconds()
						exact.Add(1)
					}
				}() }
				cpu0,t0:=ma483CPU(t),time.Now()
				close(start)
				wg.Wait()
				cpu,wall:=ma483CPU(t)-cpu0,time.Since(t0)
				close(stop)
				highest:=<-peak
				runtime.ReadMemStats(&post)
				tr.CloseIdleConnections()
				runtime.GC()
				runtime.ReadMemStats(&ending)
				if exact.Load()!=count {t.Fatal("receipt count mismatch")}
				slices.Sort(latency[:])
				t.Logf("MA589 base=%s workers=%d n=%d receipts=%d sources=%d chunkReads=%d sourceBytes=%d root=%x sha=%x xdBytes=%d cpuNS=%d wallNS=%d p95NS=%d allocB=%d deltaSampleHeap=%d deltaEndLive=%d", filepath.Base(cfg.base),workers,n,count,calls.Load(),chunks.Load(),bytesRead.Load(),root.Rep,sum,len(envelope),cpu.Nanoseconds(),wall.Nanoseconds(),latency[(95*count+99)/100-1],post.TotalAlloc-prior.TotalAlloc,int64(highest)-int64(prior.HeapAlloc),int64(ending.HeapAlloc)-int64(prior.HeapAlloc))
			}
			ts.Close()
			if l.s.auth.fallbacks.Load()!=fallback {t.Fatal("unexpected authority probe fallback")}
		})
	}
}
'''
pathlib.Path(sys.argv[2]).write_text(p)

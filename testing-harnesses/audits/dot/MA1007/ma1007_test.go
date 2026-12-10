package main
import("bytes";"crypto/sha256";"encoding/binary";"fmt";"io";"net/http";"net/http/httptest";"os";"sync";"testing")
func TestMA1007Windows(t *testing.T) {
	for _, name := range []string{"go-linux", "gofmt-windows.exe"} {
		raw, e := os.ReadFile("../../ma990/data/" + name)
		mustOK(t, e)
		im, e := exeParse(raw)
		mustOK(t, e)
		var code exeRegion
		for _, r := range im.regions {
			if r.code && r.size > code.size {
				code = r
			}
		}
		if code.size < 4*winSize {
			t.Fatal("large enough validated executable text required")
		}
		l := newAuthLab(t)
		l.put("exe", raw)
		root, can, e := l.s.repConstructCanon(l.man("exe"), nil, 0, nil, true)
		mustOK(t, e)
		defer can.close()
		canonical, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
		mustOK(t, e)
		b, e := g1Pin(l.s, canonical)
		mustOK(t, e)
		if b != can.SHA {
			t.Fatal("canonical binding differs")
		}
		mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(raw), Size: int64(len(raw)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: b, Size: can.Size}}, Sketch: make([]uint64, 16)}))
		src := l.s.newRepSource(root.Descs, nil)
		defer src.close()
		env := &repEnv{Src: src, Limits: repProdLimits, Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
			if h != can.SHA || n != can.Size {
				return nil, errRepMissing
			}
			return can.File, nil
		}}
		var full bytes.Buffer
		n, h, e := env.reconstruct(root.Rep, &full)
		mustOK(t, e)
		if h != sha256.Sum256(raw) || n != int64(len(raw)) || !bytes.Equal(full.Bytes(), raw) {
			t.Fatal("whole reconstruction differs")
		}
		cr := Credentials{AccessKeyID: "MA1007_LOCAL", SecretAccessKey: "local-fixture-only"}
		signer := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
		srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
		defer srv.Close()
		read := func(off, n int64) {
			resp := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/exe", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)})
			b, e := io.ReadAll(resp.Body)
			resp.Body.Close()
			mustOK(t, e)
			if resp.StatusCode != 206 || resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, len(raw)) || !bytes.Equal(b, raw[off:off+n]) {
				t.Fatal("signed cached range differs")
			}
		}
		l.s.SetWindowCache(0)
		read(code.off+1024, 4096) // prewarm representation metadata outside the window-cache matrix
  l.s.SetWindowCache(8<<20)
  start:=l.s.rep.rangeReads.Load()
  for range 4{for i:=range 30{read(code.off+1024+int64(i%3)*winSize,4096)}}
  if l.s.rep.rangeReads.Load()!=start+120{t.Fatal("native cached range not used")}
  stats:=l.s.WindowCacheStats()
  if stats.Hits==0||stats.Bypass==0||stats.Misses==0||stats.Bytes==0||stats.Corrupt!=0{t.Fatalf("window cache not exercised: %+v",stats)}
  errs:=make(chan error,4)
  var wg sync.WaitGroup
  for g:=range 4{
   wg.Go(func(){
    for j:=range 24{
     off:=code.off+1024+int64((g+j)%3)*winSize
     _,_,got,e:=l.s.GetObjectRange("b","exe",byteRange{off,off+4095})
     if e!=nil{errs<-e;return}
     if !bytes.Equal(got,raw[off:off+4096]){errs<-fmt.Errorf("native concurrent bytes differed");return}
    }
   })
  }
  wg.Wait();close(errs)
  for e:=range errs{mustOK(t,e)}
 }
}
func TestMA1007GhostFIFO(t *testing.T){
 const count=196000
 c:=newWinCache(8<<20)
 type oldShard struct{q []winKey;set map[winKey]bool}
 var refs [winShards]oldShard
 for i:=range refs{refs[i].set=make(map[winKey]bool)}
 for i:=range count{
  var k winKey
  binary.LittleEndian.PutUint64(k.rep[:8],5)
  k.idx=int64(i)
  switch {case i>100&&i%7==0:k.idx-=97;case i>123000&&i%11==0:k.idx-=99000}
  idx:=((uint64(5)^uint64(k.idx))*0x9e3779b97f4a7c15)>>60
  ref:=&refs[idx]
  present:=ref.set[k]
  if !present{
   if len(ref.q)==winGhost{
    delete(ref.set,ref.q[0])
    ref.q=ref.q[1:]
   }
   ref.set[k]=true
   ref.q=append(ref.q,k)
  }
  if c.want(k)!=present{t.Fatalf("FIFO differs at request %d",i)}
 }
 for i:=range refs{
  sh:=&c.sh[i]
  if len(sh.ghostQ)!=winGhost||len(sh.ghost)!=winGhost{t.Fatal("bounded FIFO did not fill")}
  for j,k:=range refs[i].q{
   if sh.ghostQ[(sh.ghostHead+j)%winGhost]!=k{t.Fatal("queue order differs")}
  }
 }
}

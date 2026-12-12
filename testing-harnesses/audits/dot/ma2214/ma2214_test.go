//go:build linux

package main

import (
	"bytes"
	"fmt"
	"io"
	"compress/gzip"
 "crypto/sha256"
 "os"
 "path/filepath"
 "slices"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA2214SignedBundleReadGrouping(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	g1CDCSpecific(t,"layout")
 for _,cohort:=range []string{"nginx","zstd"}{t.Run(cohort,func(t *testing.T){
	r := newDF22Remote(t)
	oldAdaptive := remoteAdaptive
	remoteAdaptive = false
	defer func() { remoteAdaptive = oldAdaptive }()
	dir := t.TempDir()
	st, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, st.CreateBucket("b"))
	var raw []byte
  root:=os.Getenv("LR631_CORPUS")
  paths,e:=filepath.Glob(filepath.Join(root,cohort+"-*.tar.gz"));mustOK(t,e)
  slices.Sort(paths)
  if len(paths)<4{t.Fatal("missing pinned release histories",paths)}
  oldDigest:=map[[32]byte]int{}
  for _,p:=range paths{
   f,e:=os.Open(p);mustOK(t,e)
   zr,e:=gzip.NewReader(f);mustOK(t,e)
   raw,e=io.ReadAll(zr);mustOK(t,e);mustOK(t,zr.Close());mustOK(t,f.Close())
   oldDigest[sha256.Sum256(raw)]++
   _,e=st.PutObject("b","k",raw,"application/x-tar",nil);mustOK(t,e)
  }
  mustOK(t, st.Close())
	_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, e)
	mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
 st,e=OpenStore(dir);mustOK(t,e)
 opt:=DefaultRemoteOffloadOptions()
 opt.Apply=true;opt.BundleBelow=24<<20;opt.BundleTarget=28<<20
 _,e=st.remoteOffload(opt);mustOK(t,e)
	defer st.Close()
 for _,p:=range st.packSnap().packs {
  if b:=remoteBodyAt(p.path);b!=nil{t.Logf("MA2214 pack key=%s id=%s offset=%d size=%d object_size=%d",b.side.Key,b.side.ID,b.side.Offset,b.side.Size,b.side.ObjectSize)}
 }
 svc, signer := newTestServerAndSignerFor(t, st)
	srv := httptest.NewServer(svc)
	defer srv.Close()
	req := func(lo, hi int) {
		hdr := map[string]string{}
		want := raw
		status := http.StatusOK
		if hi > lo {
			hdr["Range"] = fmt.Sprintf("bytes=%d-%d", lo, hi-1)
			want = raw[lo:hi]
			status = http.StatusPartialContent
		}
		rsp := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/k", nil, hdr)
		got, e := io.ReadAll(rsp.Body)
		rsp.Body.Close()
		if e != nil || rsp.StatusCode != status || !bytes.Equal(got, want) {
			t.Fatal("exact signed bundled object response", e)
		}
	}
	 capture:=func(label string,fn func()){
  ma2214Plan.Lock();ma2214Plan.items=nil;ma2214Plan.Unlock()
  ma2214Track.Store(true);fn();ma2214Track.Store(false)
  ma2214Plan.Lock(); got:=slices.Clone(ma2214Plan.items);ma2214Plan.Unlock()
  if len(got)==0{t.Fatal("no actual whole-object prefetch intervals",label)}
  for _,v:=range got{t.Logf("MA2214 span read=%s key=%s id=%s lo=%d hi=%d",label,v.key,v.id,v.lo,v.hi)}
 }
 capture("latest",func(){req(0,0)})
 oldDigest[sha256.Sum256(raw)]--
 vs,_,e:=st.ListVersions("b","k");mustOK(t,e)
 for j,v:=range vs{
  capture(fmt.Sprintf("history%d",j),func(){
   sm,e:=st.servedManifest(v.manifestUUID,v.manifestSHA256);mustOK(t,e)
   rd:=st.openServedReader(sm,byteRange{0,v.size-1});defer rd.close()
   var n int64
   h:=sha256.New()
   for {d,e:=rd.next();if e==io.EOF{break};mustOK(t,e);n+=int64(len(d));_,_=h.Write(d)}
   digest:=[32]byte(h.Sum(nil))
   if n!=v.size||oldDigest[digest]==0{t.Fatal("history full range does not match a pinned release",n,v.size)}
   oldDigest[digest]--
  })
 }
 for _,n:=range oldDigest{if n!=0{t.Fatal("incomplete history corpus",n)}}
 }) }
}

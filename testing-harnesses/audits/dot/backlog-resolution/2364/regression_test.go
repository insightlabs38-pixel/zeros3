package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
 "time"
 "sync/atomic"
)

type amrRange2316 struct {
	Level, Box     int
	Field          string
	Offset, Length int64
	SHA            string
}
type amrFile2316 struct {
	Archive, ArchiveSHA, Member string
	Bytes                       int64
	SHA                         string
	Ranges                      []amrRange2316
}

func TestBacklogNativeAMRLiteralDirect2364(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2299/catalog.json")
	must(e)
	var cat []amrFile2316
	must(json.Unmarshal(raw, &cat))
	// JSON key is archive_sha, match through a separate exact archive receipt.
	archives := map[string][]byte{}
	members := map[string][]byte{}
	expected := map[string]string{"RT_particles.tar.gz": "69f7a96dbc8fad60defc03f1a2e864de4ffbf5d881d7cac2c8727ae317e0a24f", "castro_sedov_2d_cyl_in_cart_plt00150.tar.gz": "8b73a37a0503dba593af65f8bf16dfcc11ac825d671f11e5a364a2dee63c9047", "nyx_small.tar.gz": "1eefb443c2de6d9c6f4546bb87e1bde89ae98adb97c860a6065ac3177ecf1127"}
	for _, f := range cat {
		if archives[f.Archive] != nil {
			continue
		}
		dir := "/tmp/zs-resume/studies/2297/fixtures"
		if f.Archive == "RT_particles.tar.gz" {
			dir = "/tmp/zs-resume/studies/2294/fixtures"
		}
		b, e := os.ReadFile(filepath.Join(dir, f.Archive))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != expected[f.Archive] {
			t.Fatal("actual producer")
		}
		archives[f.Archive] = b
		gz, e := gzip.NewReader(bytes.NewReader(b))
		must(e)
		tr := tar.NewReader(gz)
		for {
			h, e := tr.Next()
			if e == io.EOF {
				break
			}
			must(e)
			if h.Typeflag == tar.TypeReg && bytes.Contains([]byte(h.Name), []byte("/Cell_D_")) {
				x, e := io.ReadAll(tr)
				must(e)
				members[h.Name] = x
			}
		}
		must(gz.Close())
	}

    for arm:=0;arm<3;arm++{
        dir:=t.TempDir()
        s,e:=OpenStore(dir);must(e);must(s.CreateBucket("amr"))
        cred0:=Credentials{AccessKeyID:"LOCAL2364",SecretAccessKey:"NativeAMRLiteralDirect"}
        upload:=httptest.NewServer(NewServer(s,cred0,"us-east-1"))
        ucfg:=syncClientConfig{Endpoint:upload.URL,Creds:cred0,Region:"us-east-1",HTTPClient:upload.Client(),Out:io.Discard}
        var literalWire,sourceBytes int64;startUpload:=time.Now()
        for i,f:=range cat{
            p:=members[f.Member]
            if int64(len(p))!=f.Bytes||fmt.Sprintf("%x",sha256.Sum256(p))!=f.SHA{t.Fatal("actual producer digest",f.Member)}
            key:=fmt.Sprintf("data-%d",i)
            if arm==0{_,e=s.PutObject("amr",key,p,"application/octet-stream",nil);must(e);continue}
            if arm==2{
                var ranges []ComposeRange;var pos int64
                add:=func(to int64){if to>pos{ranges=append(ranges,ComposeRange{Data:p[pos:to]});pos=to}}
                for _,r:=range f.Ranges{if r.Offset<pos||r.Length<=0||r.Offset+r.Length>f.Bytes{t.Fatal("actual field geometry")};add(r.Offset);add(r.Offset+r.Length)}
                add(f.Bytes);n:=f.Bytes
                req:=ComposeRequest{Version:2,Bucket:"amr",Key:key,Ranges:ranges,CutAtRanges:true,Size:&n,SHA256:f.SHA}
                wire,e:=json.Marshal(&req);must(e);literalWire+=int64(len(wire));sourceBytes+=n
                res,e:=postCompose(ucfg,&req,map[string]string{"If-None-Match":"*"});must(e)
                if res.Size!=n||res.SHA256!=f.SHA||len(res.Sources)!=0||res.Reused!=0{t.Fatal("direct signed literal proof")}
                continue
            }
                // Existing native ingestion cut callback with ordinary admission and exact source proof.
                // No temporary source root and no claims of reuse from a non-existent source.
                var rd composeReader;var pos int64
                add:=func(end int64){if end>pos{rd.pieces=append(rd.pieces,composePiece{at:pos,n:end-pos});pos=end}}
                for _,r:=range f.Ranges{if r.Offset<pos||r.Offset+r.Length>f.Bytes||r.Length<=0{t.Fatal("external geometry")};add(r.Offset);add(r.Offset+r.Length)}
                add(f.Bytes)
                func(){
                    must(s.HeadBucket("amr"));defer s.beginOp()()
                    hold,e:=s.admitBudget(t.Context(),"amr",key,f.Bytes,"",0,false);must(e);defer hold.release()
                    release,e:=s.ingestSlots.acquireFor(t.Context(),s.slotOwner("amr",key));must(e);defer release()
                    adm,e:=s.space.admit(s.root,0);must(e);defer adm.release()
                    expect:=&xdBaseRef{SHA:sha256.Sum256(p),Size:f.Bytes}
                    ing,e:=s.ingestStream(hold.wrap(bytes.NewReader(p),f.Bytes),true,ingestOptions{size:f.Bytes,expected:expect,cuts:rd.cut,overlapFlush:true});must(e)
                    ing.budget=hold
                    if ing.size!=f.Bytes||ing.objSHA256!=expect.SHA{ing.finishIngest();t.Fatal("complete source proof")}
                    _,e=s.commitIngested("amr",key,ing,"application/octet-stream",nil,putCondition{});must(e)
                }()
                continue
        }
        upload.Close();t.Logf("arm=%d literal_json_wire=%d producer_bytes=%d upload_elapsed=%s",arm,literalWire,sourceBytes,time.Since(startUpload))
        s.sealSegments();must(s.Close())
        _,e=gcCollect(dir,true);must(e)
        rep,e:=repackStore(dir,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,KeepUnchanged:false,Layout:layoutLocality});must(e)
        if !rep.LiveSetOK{t.Fatal(rep.Issues)}
        s,e=OpenStore(dir);must(e)
        v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
        st:=s.packSnap();var packBytes,stored,logical int64
        for _,p:=range st.packs{packBytes+=p.size;stored+=p.stored;logical+=p.logical}
        t.Logf("arm=%d allocated=%d pack_file_bytes=%d stored_payload=%d logical_pack=%d packs=%d",arm,s.allocatedBytes(),packBytes,stored,logical,len(st.packs))
        must(s.Close())
        for repeat:=0;repeat<3;repeat++{
            s,e=OpenStore(dir);must(e)
            release:=s.maintRun.hold()
            var singleRead,singlePayload,singleLogical atomic.Int64
            var trace packTrace
            trace.OnRecord=func(_ *[32]byte,_ int32,_ int64,stored,logical uint32,_ byte,_,_ int64){singleRead.Add(1);singlePayload.Add(int64(stored));singleLogical.Add(int64(logical))}
            s.packTrace=&trace
            heat:=func()int64{var n int64;for _,p:=range s.packSnap().packs{if p.heat!=nil{n+=p.heat.Load()}};return n}
            h0:=heat()
            cred:=Credentials{AccessKeyID:"LOCAL2355",SecretAccessKey:"NativeAMRDirectField"}
            srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"))
            cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
            var fields int;var returned int64;start:=time.Now()
            for i,f:=range cat{
                key:=fmt.Sprintf("data-%d",i)
                for k,r:=range f.Ranges{
                    if repeat==2&&k%5!=0{continue}
                    response,b,e:=cfg.signAndDo(t.Context(),http.MethodGet,syncObjectPath("amr",key),nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",r.Offset,r.Offset+r.Length-1)});must(e)
                    if response.StatusCode!=206||int64(len(b))!=r.Length||fmt.Sprintf("%x",sha256.Sum256(b))!=r.SHA{t.Fatal("exact signed range",arm,r.Field)}
                    fields++;returned+=int64(len(b))
                }
            }
            elapsed:=time.Since(start);srv.Close()
            t.Logf("arm=%d repeat=%d fields=%d returned=%d measured_pack_heat_delta=%d single_calls=%d single_payload=%d single_logical=%d run_readats=%d run_fetched=%d wall=%s",arm,repeat,fields,returned,heat()-h0,singleRead.Load(),singlePayload.Load(),singleLogical.Load(),trace.ReadAts.Load(),trace.StoredBytes.Load(),elapsed)
            for i,f:=range cat{_,p,e:=s.GetObject("amr",fmt.Sprintf("data-%d",i));must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=f.SHA{t.Fatal("whole proof")}}
            release();must(s.Close())
        }
    }
}

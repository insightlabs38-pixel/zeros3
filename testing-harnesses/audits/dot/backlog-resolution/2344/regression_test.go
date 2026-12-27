package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
			"os"
	"path/filepath"
 "strings"
	"testing"
)

type amrRange2344 struct {
	Level, Box     int
	Field          string
	Offset, Length int64
	SHA            string
}
type amrFile2344 struct {
	Archive, ArchiveSHA, Member string
	Bytes                       int64
	SHA                         string
	Ranges                      []amrRange2344
}

func TestBacklogDirectAMRAlignedIngress2344(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2299/catalog.json")
	must(e)
	var cat []amrFile2344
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
        for i,f:=range cat{
            p:=members[f.Member]
            if int64(len(p))!=f.Bytes||fmt.Sprintf("%x",sha256.Sum256(p))!=f.SHA{t.Fatal("actual producer digest",f.Member)}
            key:=fmt.Sprintf("data-%d",i)
            if arm==0{_,e=s.PutObject("amr",key,p,"application/octet-stream",nil);must(e);continue}
            if arm==2{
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
            sourceKey:=fmt.Sprintf("scratch-%d",i)
            en,e:=s.PutObject("amr",sourceKey,p,"application/octet-stream",nil);must(e)
            src:=ComposeSource{Bucket:"amr",Key:sourceKey,Version:en.manifestUUID,ETag:en.etag}
            var ranges []ComposeRange;var pos int64;zero:=0
            add:=func(n int64){if n>0{nn:=n;ranges=append(ranges,ComposeRange{Source:&zero,Offset:pos,Length:&nn});pos+=n}}
            for _,r:=range f.Ranges{if r.Offset<pos||r.Offset+r.Length>f.Bytes||r.Length<=0{t.Fatal("field geometry")};add(r.Offset-pos);add(r.Length)}
            add(f.Bytes-pos);n:=f.Bytes
            res,e:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"amr",Key:key,Sources:[]ComposeSource{src},Ranges:ranges,CutAtRanges:true,Size:&n,SHA256:f.SHA});must(e)
            if res.Size!=n{t.Fatal("compose exact size")}
            must(s.DeleteObject("amr",sourceKey))
        }

        account:=func(stage string){
            rr,e:=s.computeReachability(true);must(e);if !rr.OK(){t.Fatal(rr.Issues)}
            var lp,dp,ll,logical,packBytes int64;var liveRec,deadRec int
            for _,u:=range s.packUsagesLive(rr.liveSet()){lp+=u.LiveBytes;dp+=u.DeadBytes;ll+=u.LiveLogicalBytes;logical+=u.LogicalBytes;packBytes+=u.Size;liveRec+=u.LiveRecords;deadRec+=u.DeadRecords}
            current:=map[[32]byte]int64{}
            for i,f:=range cat{_,m,e:=s.HeadObject("amr",fmt.Sprintf("data-%d",i));must(e);pieces,e:=chunkPieces(m);must(e);for _,p:=range pieces{current[p.SHA]=p.Len};_,p,e:=s.GetObject("amr",fmt.Sprintf("data-%d",i));must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=f.SHA{t.Fatal("whole exact")}}
            var currentBytes int64;for _,v:=range current{currentBytes+=v}
            usage,e:=s.Usage(UsageOptions{Owner:func(r UsageRoot)string{if r.Kind=="bucket"&&r.Bucket=="amr"{if strings.HasPrefix(r.Key,"scratch-"){return "temporary-source"};if strings.HasPrefix(r.Key,"data-"){return "named-data"}};return ""}});must(e)
            if !usage.Complete||usage.Changed!=0{t.Fatal("exact owner usage incomplete")}
            for _,o:=range usage.Owners{t.Logf("arm=%d stage=%s owner=%s current_versions=%d retained_versions=%d current_unique=%d retained_unique=%d retained_exclusive=%d current_charge=%d retained_charge=%d",arm,stage,o.Owner,o.Current.Versions,o.Retained.Versions,o.Current.Referenced.Unique,o.Retained.Referenced.Unique,o.Retained.Exclusive.Unique,o.Current.Charged.Local+o.Current.Charged.Coding,o.Retained.Charged.Local+o.Retained.Charged.Coding)}
            t.Logf("arm=%d stage=%s allocated=%d pack_bytes=%d live_stored=%d dead_stored=%d live_logical=%d total_logical=%d live_records=%d dead_records=%d named_current_unique_chunks=%d named_current_unique_logical=%d",arm,stage,s.allocatedBytes(),packBytes,lp,dp,ll,logical,liveRec,deadRec,len(current),currentBytes)
        }
        s.sealSegments();account("before");must(s.Close())
        _,e=gcCollect(dir,true);must(e)
        s,e=OpenStore(dir);must(e);account("after-gc");must(s.Close())
        rep,e:=repackStore(dir,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,KeepUnchanged:false,Layout:layoutLocality});must(e)
        if !rep.LiveSetOK{t.Fatal(rep.Issues)}
        s,e=OpenStore(dir);must(e);account("ordinary-repack");must(s.Close())
        rep,e=repackStore(dir,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,Recompress:true,KeepUnchanged:false,ConsolidateBelow:5<<20,ConsolidateMin:2,Layout:layoutLocality});must(e)
        if !rep.LiveSetOK{t.Fatal(rep.Issues)}
        s,e=OpenStore(dir);must(e);account("stronger-repack");must(s.Close())
    }
}

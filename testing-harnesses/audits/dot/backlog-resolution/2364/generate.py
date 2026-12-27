from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace("TestBacklogNativeAMRDirectField2355","TestBacklogNativeAMRLiteralDirect2364").replace("for arm:=0;arm<2;arm++","for arm:=0;arm<3;arm++")
s=s.replace("s,e:=OpenStore(dir);must(e);must(s.CreateBucket(\"amr\"))","""s,e:=OpenStore(dir);must(e);must(s.CreateBucket("amr"))
        cred0:=Credentials{AccessKeyID:"LOCAL2364",SecretAccessKey:"NativeAMRLiteralDirect"}
        upload:=httptest.NewServer(NewServer(s,cred0,"us-east-1"))
        ucfg:=syncClientConfig{Endpoint:upload.URL,Creds:cred0,Region:"us-east-1",HTTPClient:upload.Client(),Out:io.Discard}
        var literalWire,sourceBytes int64;startUpload:=time.Now()""",1)
a='            if arm==0{_,e=s.PutObject("amr",key,p,"application/octet-stream",nil);must(e);continue}'
b=a+'''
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
            }'''
assert a in s;s=s.replace(a,b,1)
s=s.replace("        s.sealSegments();must(s.Close())","        upload.Close();t.Logf(\"arm=%d literal_json_wire=%d producer_bytes=%d upload_elapsed=%s\",arm,literalWire,sourceBytes,time.Since(startUpload))\n        s.sealSegments();must(s.Close())",1)
Path(sys.argv[2]).write_text(s)

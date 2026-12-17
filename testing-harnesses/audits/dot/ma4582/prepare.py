from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace('"io"','"io"\n\t"net/http"\n\t"net/http/httptest"')
s=s.replace('TestMA4570RealParityRangeProof','TestMA4582SignedParityRangeProof').replace('"MA4570 exact_blocks=','"MA4582 exact_blocks=')
i=s.index('\tvalid := 0') if '\tvalid := 0' in s else s.index(' valid:=0')
s=s[:i]+'''	remoteDir:=t.TempDir()
	backend,e:=OpenStore(remoteDir);must(e);defer backend.Close()
	must(backend.CreateBucket("r"))
	creds:=Credentials{AccessKeyID:"MA4582",SecretAccessKey:"local-parity-only"}
	hs:=httptest.NewServer(NewServer(backend,creds,"us-east-1"));defer hs.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID",creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY",creds.SecretAccessKey)
	cfg:=syncClientConfig{Endpoint:hs.URL,Bucket:"r",Region:"us-east-1",Creds:creds,HTTPClient:hs.Client()}
	data,e:=os.ReadFile(path);must(e)
	for key,payload:=range map[string][]byte{"pack":data,"parity":side.Bytes()} {
		rr,body,e:=cfg.signAndDo(t.Context(),http.MethodPut,"/r/hold/"+key,payload,nil)
		must(e);if rr.StatusCode!=200{t.Fatal("signed helper object",key,rr.StatusCode,string(body))}
	}
	client:=newRemoteStore(remoteConfig{Endpoint:hs.URL,Bucket:"r",Region:"us-east-1",StoreID:"hold"})
	defer client.close()
	dataSource:=peer4582{client,"pack",int64(len(data))}
	paritySource:=peer4582{client,"parity",int64(side.Len())}
	before:=client.snapshot()
	disposable:=make([]byte,packParityBlock)
	for member:=int64(1);member<packParityMembers;member++ {_,e=dataSource.ReadAt(disposable,member*packParityBlock);must(e)}
	_,e=paritySource.ReadAt(disposable,int64(lenPackParityHeader+packParityMembers*sha256.Size));must(e)
	full:=client.snapshot()
	if full.Gets-before.Gets!=packParityMembers||full.GetBytes-before.GetBytes!=packParityStripe{
		t.Fatal("full stripe control",before,full)
	}
'''+s[i:]
s=s.replace('for _,en:=range entries{','outer: for _,en:=range entries{',1)
s=s.replace('d:=&parityRead4570{r:f,','d:=&parityRead4570{r:dataSource,',1)
s=s.replace('c:=&parityRead4570{r:bytes.NewReader(side.Bytes())}','c:=&parityRead4570{r:paritySource}',1)
s=s.replace('   valid++','   valid++\n   if valid==12 {break outer}',1)
s=s.replace('if valid<200','if valid!=12')
i=s.rindex('}')
s=s[:i]+'''	after:=client.snapshot()
	if after.Gets-full.Gets!=int64(valid*packParityMembers)||after.GetBytes-full.GetBytes!=input+sideInput{
		t.Fatal("signed helper reads",full,after)
	}
	t.Logf("MA4582 whole_gets=%d whole_bytes=%d narrow_gets=%d narrow_bytes=%d",full.Gets-before.Gets,full.GetBytes-before.GetBytes,after.Gets-full.Gets,after.GetBytes-full.GetBytes)
}
type peer4582 struct{r *remoteStore; key string; size int64}
func (p peer4582) ReadAt(buf []byte,off int64)(int,error){
	if err:=p.r.readAt(p.key,p.size,buf,off,false);err!=nil{return 0,err}
	return len(buf),nil
}
'''
assert 'outer: for' in s and s.count('break outer')==1 and 'if valid!=12' in s
b.write_text(s)

from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
old='func ma4572Server(s *Server,w http.ResponseWriter,r *http.Request){'
new='func ma4572Server(s *Server,w http.ResponseWriter,r *http.Request,bounded bool,materialized *atomic.Int64){'
assert s.count(old)==1
s=s.replace(old,new)
old='  v,proof,e:=s.store.loadManifestBytesV(k.UUID,sums[i],h)'
assert s.count(old)==1
s=s.replace(old,'''		var v []byte
		var proof bool
		var e error
		if bounded {
			v,e=ma4608BoundedFile(s.store,k.UUID,sums[i],min(left,ma4572FrameMax))
		}else{
			v,proof,e=s.store.loadManifestBytesV(k.UUID,sums[i],h)
		}
		materialized.Add(int64(len(v)))''')
s=s.replace('func TestMA4572BatchManifestPrototype(t *testing.T){','func TestMA4608BoundBeforeReading(t *testing.T){')
s=s.replace('i==200','i==96||i==192||i==200||i==288')
x=s.index(' native:=NewServer')
s=s[:x]+'''	native:=NewServer(s,creds,"us-east-1")
	var wantSavings int64
	for _,bb:=range oracle{if len(bb)>ma4572FrameMax{wantSavings+=int64(len(bb))}}
	var seen int64
	for _,bounded:=range []bool{false,true}{
		var requests,materialized atomic.Int64
		r:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
			requests.Add(1)
			ma4572Server(native,w,r,bounded,&materialized)
		}))
		cfg:=syncClientConfig{Endpoint:r.URL,Creds:creds,Region:"us-east-1",HTTPClient:r.Client()}
		fallback:=0
		for off:=0;off<len(keys);off+=ma4572MaxRows{
			x,e:=ma4572Fetch(t,cfg,keys[off:min(off+ma4572MaxRows,len(keys))]);must(e)
			for i,body:=range x{
				if body==nil{
					fallback++
					k:=keys[off+i];sum,e:=decodeHexSHA256(k.SHA);must(e)
					body,e=fetchRepairManifest(t.Context(),cfg,k.UUID,sum)
					if e!=nil&&oracle[off+i]!=nil{t.Fatal("healthy fallback",e)}
				}
				if !bytes.Equal(body,oracle[off+i]){t.Fatal("different independently verified row",bounded,off+i)}
			}
		}
		r.Close()
		if fallback!=7||requests.Load()!=19{t.Fatal("fallback fixture differs",bounded,fallback,requests.Load())}
		if bounded {
			if seen-materialized.Load()!=wantSavings{t.Fatal("avoidable batch source bytes",seen,materialized.Load(),wantSavings)}
		}else{
			seen=materialized.Load()
		}
		t.Logf("MA4608 bounded=%t exact=%d requests=%d fallback=%d batch_source_bytes=%d",bounded,len(keys),requests.Load(),fallback,materialized.Load())
	}
}

func ma4608BoundedFile(s *Store,id string,digest [32]byte,limit int)([]byte,error){
	if limit<=0{return nil,fmt.Errorf("batch budget exhausted")}
	if _,ok:=s.packLookup(digest);ok{return nil,fmt.Errorf("lab uses point path for packed rows")}
	f,e:=os.Open(filepath.Join(s.root,"manifests",id+".json"))
	if e!=nil{return nil,e}
	defer f.Close()
	stat,e:=f.Stat()
	if e!=nil{return nil,e}
	if !stat.Mode().IsRegular()||stat.Size()<=0||stat.Size()>int64(limit){
		return nil,fmt.Errorf("file is outside the batch budget")
	}
	b:=make([]byte,stat.Size()+1)
	n,e:=io.ReadFull(f,b)
	if e!=io.ErrUnexpectedEOF||int64(n)!=stat.Size(){
		return nil,fmt.Errorf("bounded manifest file changed while reading")
	}
	return b[:n],nil
}
'''
b.write_text(s)

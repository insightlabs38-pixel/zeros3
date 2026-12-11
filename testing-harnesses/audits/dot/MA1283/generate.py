from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1277/src/zeros3.go').read_text().replace('ma1277','ma1283')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1277/src/ma1277_test.go').read_text().replace('ma1277','ma1283').replace('MA1277','MA1283').replace('OffloadIndexOverlap','ForegroundWithOverlap')
t=t.replace('"bytes"','"bytes"\n"slices"')
anchor='func TestMA1283ForegroundWithOverlap'
i=t.index(anchor)
t=t[:i]+'''type ma1283PeerResult struct { service, scheduled []int64; err error }
func ma1283Peer(ctx context.Context,client *http.Client,url string,creds Credentials,want []byte,begin time.Time,count int) ma1283PeerResult{
 result:=ma1283PeerResult{}
 for i:=range count {
    scheduled:=begin.Add(time.Duration(i)*time.Millisecond)
    if wait:=time.Until(scheduled);wait>0{
       select{case <-time.After(wait):case <-ctx.Done():result.err=ctx.Err();return result}
    }
    now:=time.Now()
    r,e:=http.NewRequestWithContext(ctx,http.MethodGet,url,nil)
    if e!=nil{result.err=e;return result}
    r.Header.Set("Range","bytes=512-4607")
    if e=signSigV4Request(r,creds,"us-east-1",emptySHA256Hex,now);e!=nil{result.err=e;return result}
    resp,e:=client.Do(r)
    if e!=nil{result.err=e;return result}
    data,e:=io.ReadAll(resp.Body);resp.Body.Close()
    if e!=nil || resp.StatusCode!=206 || !bytes.Equal(data,want){
       result.err=fmt.Errorf("foreground result status=%d len=%d err=%v",resp.StatusCode,len(data),e);return result
    }
    result.service=append(result.service,time.Since(now).Nanoseconds())
    result.scheduled=append(result.scheduled,time.Since(scheduled).Nanoseconds())
 }
 return result
}
func ma1283Pct(data []int64,p int)int64{
 clone:=slices.Clone(data);slices.Sort(clone);return clone[(len(clone)*p+99)/100-1]
}

'''+t[i:]
t=t.replace('{"single-small", 1, 950 << 10}, {"single-wide", 1, 15 << 20}, {"single-wide-delayed", 1, 15 << 20},','{"single-wide", 1, 15 << 20}, {"single-wide-delayed", 1, 15 << 20},')
t=t.replace('arm := range 3','arm := range 2').replace('mode := (pair + arm) % 3','mode := 1+(pair + arm) % 2')
a='backend := ma1283Origin(t)'
assert t.count(a)==1
t=t.replace(a,a+'''
       peer,e:=OpenStore(t.TempDir());mustOK(t,e);defer peer.Close()
       mustOK(t,peer.CreateBucket("foreground"))
       mirror:=b5Text(128300,256<<10)
       _,e=peer.PutObject("foreground","object",mirror,"application/octet-stream",nil);mustOK(t,e)
       creds:=Credentials{AccessKeyID:"AKIATESTACCESSKEY0001",SecretAccessKey:"TestSecretKeyForZeroS3UnitTests0123456789"}
       front:=httptest.NewServer(NewServer(peer,creds,"us-east-1"));defer front.Close()
       ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
       target:=front.URL+"/foreground/object"
       want:=mirror[512:4608]
       warm:=ma1283Peer(ctx,front.Client(),target,creds,want,time.Now(),8);mustOK(t,warm.err)
''')
a='q, e := s.remoteOffload(opt)'
assert t.count(a)==1
t=t.replace(a,'''done:=make(chan ma1283PeerResult,1)
                       go func(){done<-ma1283Peer(ctx,front.Client(),target,creds,want,start,200)}()
                       q,e:=s.remoteOffload(opt)''')
a='runtime.ReadMemStats(&y)'
assert t.count(a)==1
t=t.replace(a,a+'''
                        peerTimes:=<-done;mustOK(t,peerTimes.err)
                        if len(peerTimes.service)!=200{t.Fatal("missing foreground requests",len(peerTimes.service))}
                        t.Logf("foreground lane=%s pair=%d mode=%d count=%d service50=%d service95=%d scheduled95=%d service_ns=%v scheduled_ns=%v",
                          lane.name,pair,mode,len(peerTimes.service),ma1283Pct(peerTimes.service,50),
                          ma1283Pct(peerTimes.service,95),ma1283Pct(peerTimes.scheduled,95),peerTimes.service,peerTimes.scheduled)
''')
t=t.replace('front, signer := newTestServerAndSignerFor','offloadFront, signer := newTestServerAndSignerFor').replace('server := httptest.NewServer(front)','server := httptest.NewServer(offloadFront)')
assert 'start,200' in t and t.count('ForegroundWithOverlap')==1
(p/'src/ma1283_test.go').write_text(t)

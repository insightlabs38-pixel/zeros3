import http.client,sys,time,statistics as st,random,botocore.auth as a,botocore.awsrequest as r,botocore.credentials as c
K=c.Credentials("AKIAZEROS3EXAMPLE01","zeros3exampleSecretKeyForM1TestingOnly01"); h=http.client.HTTPConnection("127.0.0.1",9100)
for n in (4096,65536,1<<20):
    v={p:[] for p in sys.argv[1:]}
    for i in range(300):
        for p in random.sample(sys.argv[1:],len(sys.argv)-1):
            o=random.randrange(8<<20,30<<20); q=r.AWSRequest("GET","http://127.0.0.1:9100"+p,headers={"Range":f"bytes={o}-{o+n-1}"}); a.S3SigV4Auth(K,"s3","us-east-1").add_auth(q); d=dict(q.headers)
            t=time.perf_counter(); h.request("GET",p,headers=d); x=h.getresponse(); b=x.read(); v[p].append((time.perf_counter()-t)*1e3); assert len(b)==n and x.status==206
    for p,w in v.items(): w.sort(); print(f"range {n>>10:5d} KiB  p50 {w[150]:6.2f} ms  p99 {w[297]:6.2f} ms  {p}")

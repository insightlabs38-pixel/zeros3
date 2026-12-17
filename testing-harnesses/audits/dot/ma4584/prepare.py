from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('"sync/atomic"','"sync/atomic"\n "sync"')
s=s.replace('func TestMA4572BatchManifestPrototype(t *testing.T){','''func TestMA4584ConcurrentManifestBatch(t *testing.T){
 for _,missing:=range []int{97,5}{
  t.Run(fmt.Sprint(missing),func(t *testing.T){ma4584Shape(t,missing)})
 }
}
func ma4584Shape(t *testing.T,missing int){''')
assert 'func ma4584Shape' in s
s=s.replace('i==200','i==201').replace('i%97!=0','i%missing!=0')
a=s.index(' point:=func')
s=s[:a]+'''	point:=func(i int)([]byte,error){
		k:=keys[i]
		sum,e:=decodeHexSHA256(k.SHA)
		if e!=nil{return nil,e}
		x,e:=fetchRepairManifest(t.Context(),cfg,k.UUID,sum)
		if e!=nil&&oracle[i]!=nil{return nil,e}
		return x,nil
	}
	run:=func(n int,fn func(int) error){
		const workers=4
		queue:=make(chan int,n)
		errc:=make(chan error,n)
		for i:=0;i<n;i++{queue<-i}
		close(queue)
		var g sync.WaitGroup
		for range workers{
			g.Add(1)
			go func(){defer g.Done();for i:=range queue {if e:=fn(i);e!=nil{errc<-e}}}()
		}
		g.Wait()
		close(errc)
		for e:=range errc{must(e)}
	}
	for r:=0;r<2;r++{
		for a:=0;a<2;a++{
			alt:=(a+r)%2
			before:=requests.Load()
			start:=time.Now()
			results:=make([][]byte,len(keys))
			var fallback atomic.Int64
			if alt==0{
				run(len(keys),func(i int)error{
					x,e:=point(i);results[i]=x
					return e
				})
			}else{
				run((len(keys)+ma4572MaxRows-1)/ma4572MaxRows,func(batch int)error{
					off:=batch*ma4572MaxRows
					x,e:=ma4572Fetch(t,cfg,keys[off:min(off+ma4572MaxRows,len(keys))])
					if e!=nil{return e}
					for i,b:=range x{
						if b==nil{
							fallback.Add(1)
							b,e=point(off+i)
							if e!=nil{return e}
						}
						results[off+i]=b
					}
					return nil
				})
			}
			wantCalls:=int64(len(keys))
			if alt==1{
				wantFallback:=int64(len(keys)/missing+1)
				if fallback.Load()!=wantFallback{t.Fatal("incorrect fallback",fallback.Load(),wantFallback)}
				wantCalls=int64((len(keys)+ma4572MaxRows-1)/ma4572MaxRows)+wantFallback
			}
			calls:=requests.Load()-before
			if calls!=wantCalls{t.Fatal("request count differs",calls,wantCalls)}
			for i,x:=range results{verify(i,x)}
			t.Logf("MA4584 miss_every=%d round=%d worker=4 batch=%t requests=%d exact=%d fallback=%d paced_loopback_ms=%d",
				missing,r,alt!=0,calls,len(keys),fallback.Load(),time.Since(start).Milliseconds())
		}
	}
}
'''
b.write_text(s)

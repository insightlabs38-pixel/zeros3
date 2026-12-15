from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
x='d := xdDeflateLen(data, packPriceLevel)'
i=s.index('func packPriceLen(');j=s.index('// packEntropyRetry',i)
p=s[i:j]
assert p.count(x)==1
p=p.replace(x,'''if ma3990Mode!=0 {return ma3990BoundedPrice(data)}
    '''+x)
p+='''type ma3990Counter struct { count,limit int }
func (w *ma3990Counter) Write(p []byte)(int,error){
    if len(p)>w.limit-w.count{return 0,errPackNotSmaller}
    w.count+=len(p);return len(p),nil
}
var ma3990Counters sync.Pool
func ma3990BoundedPrice(data []byte) int64{
    n:=len(data)
    limit:=n-max(1,n/16)
    var c *ma3990Counter
    if ma3990Mode==2 {
      pooled,_:=ma3990Counters.Get().(*ma3990Counter)
      if pooled==nil{pooled=&ma3990Counter{}}
      c=pooled
      defer ma3990Counters.Put(c)
    }else{c=&ma3990Counter{}}
    price:=func(level,limit int)int{
      c.count,c.limit=0,limit
      w:=xdFlateGet(level,c)
      _,err:=w.Write(data)
      if err==nil{err=w.Close()}
      xdFlatePut(level,w)
      if err!=nil{return n}
      return c.count
    }
    d:=price(packPriceLevel,limit)
    if packEntropyRetry(d,n){
       h:=price(flate.HuffmanOnly,min(limit,d-1))
       d=min(d,h)
    }
    if d<=limit{return int64(d)}
    return int64(n)
}

'''
b.write_text(s[:i]+p+s[j:])

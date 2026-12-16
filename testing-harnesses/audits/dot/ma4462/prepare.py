from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace("TestMA4460AdaptiveReadAheadFloor","TestMA4462ObserveRemoteFetchOverlap")
s=s.replace('"sync"', '"sync"\n"slices"\n"strings"')
s=s.replace('next time.Time','next time.Time')
needle='next        time.Time'
if needle not in s:needle='next time.Time'
if needle not in s:
    import re
    match=re.search(r"\bnext\s+time.Time",s)
    assert match
    needle=match.group()
s=s.replace(needle,needle+'\n spans []seen4462')
s=s.replace('l.delay, l.bytesPerSec, l.next = delay, rate, time.Time{}','l.delay, l.bytesPerSec, l.next = delay, rate, time.Time{}\n l.spans=nil')
a='h.ServeHTTP(&writer4448{ResponseWriter: w, link: l, ctx: r.Context(), rate: b}, r)'
assert s.count(a)==1
s=s.replace(a,'''var lo,end int64
    headers:=r.Header.Get("Range")
    if n,_:=fmt.Sscanf(headers,"bytes=%d-%d",&lo,&end);n!=2{lo=0}
    ww:=&writer4448{ResponseWriter:w,link:l,ctx:r.Context(),rate:b}
    h.ServeHTTP(ww,r)
    if ww.sent>0 {
        l.mu.Lock()
        l.spans=append(l.spans,seen4462{key:r.URL.Path,lo:lo,hi:lo+ww.sent})
        l.mu.Unlock()
    }''')
a='rate int64\n}'
match='rate  int64\n}'
if a not in s:a=match
if a not in s:
    import re
    x=re.search(r"\brate\s+int64\n}",s);assert x;a=x.group()
s=s.replace(a,a[:-2]+'\n sent int64\n}',1)
s=s.replace('done, e := w.ResponseWriter.Write(b[:take])','done, e := w.ResponseWriter.Write(b[:take]);w.sent+=int64(done)')
needle='func TestMA4462ObserveRemoteFetchOverlap(t *testing.T) {'
assert s.count(needle)==1
s=s.replace(needle,'''type seen4462 struct{key string;lo,hi int64}
func(l *link4448) replayAccounting()(int,int64,int64){
    l.mu.Lock();defer l.mu.Unlock()
    x:=slices.Clone(l.spans)
    slices.SortFunc(x,func(a,b seen4462)int{
        if o:=strings.Compare(a.key,b.key);o!=0{return o}
        if a.lo<b.lo{return -1};if a.lo>b.lo{return 1};return 0
    })
    var last string; var until,total,unique int64
    for _,r:=range x{
        total+=r.hi-r.lo
        if r.key!=last||r.lo>until {unique+=r.hi-r.lo;last,until=r.key,r.hi
        }else if r.hi>until {unique+=r.hi-until;until=r.hi}
    }
    return len(x),total,unique
}
'''+needle)
s=s.replace('{"low-rtt", 4 * time.Millisecond, 128 << 20},','')
i=s.index('t.Logf("MA4460 link=')
line_end=s.index('\n',i)
s=s[:i]+'''parts,server,unique:=link.replayAccounting()
                if parts==0||server<unique||server<x.GetBytes{t.Fatal("bad overlap accounting",parts,server,unique,x.GetBytes)}
                t.Logf("MA4462 round=%d floor=%d delivered=%d requests=%d server_body=%d union=%d repeat=%d parts=%d",round,remoteAheadBytes,x.GetBytes,x.Gets,server,unique,server-unique,parts)'''+s[line_end:]
s=s.replace('elapsed := time.Since(start).Nanoseconds()','_ = time.Since(start).Nanoseconds()')
p.write_text(s)

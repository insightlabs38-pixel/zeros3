"""Lab only. Switch extent traversal within the same reader. 'blocks'
still has lifetime fencing and slot clearing. Neither mode skips checks."""
from pathlib import Path
import sys
out,trial,lab=map(Path,sys.argv[1:])
s=(trial/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('type spanCursor struct {','''var directExtent=os.Getenv("EXTENT_POLICY")=="view"
var cachedViews,shortParts,longViews,longCopies,rangeChecks atomic.Int64
type spanCursor struct {''')
sub('a.group, _ = c.checkedSpan(servedPartKey(tag, first*spanSize), false)','''a.group, _ = c.checkedSpan(servedPartKey(tag, first*spanSize), false)
 if len(a.group)==servedPart {rangeChecks.Add(1)}''')
sub('if len(a.group) == servedPart && i >= first','if directExtent && len(a.group) == servedPart && i >= first')
sub('return &spanReader{parts: parts}', '''cachedViews.Add(1);shortParts.Add(int64(len(parts)))
 return &spanReader{parts: parts}''')
sub('data := b[r.skip:end:end]','data := b[r.skip:end:end];longViews.Add(int64(len(data)))')
sub('r.sum.Write(r.buf)\n\t}\n\treturn r.buf, nil','r.sum.Write(r.buf)\n }\n longCopies.Add(int64(len(r.buf)));return r.buf,nil')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
sub('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
sub('ts := httptest.NewServer(srv)','''var active sync.WaitGroup
 if !directExtent && os.Getenv("EXTENT_POLICY")!="blocks"{t.Fatal("mode")}
 ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 active.Add(1);defer active.Done();srv.ServeHTTP(w,r)
 }))''')
sub('before := current()', '''cachedViews.Store(0);shortParts.Store(0);longViews.Store(0);longCopies.Store(0);rangeChecks.Store(0)
 before:=current()''')
sub('bg.Wait()', 'bg.Wait();active.Wait()')
sub('after := current()', '''after:=current()
 fmt.Printf("views=%s direct=%v checks=%d shortHits=%d shortParts=%d longBorrow=%d longCopy=%d\\n",spec,directExtent,rangeChecks.Load(),cachedViews.Load(),shortParts.Load(),longViews.Load(),longCopies.Load())''')
(out/'lab.go').write_text(s)

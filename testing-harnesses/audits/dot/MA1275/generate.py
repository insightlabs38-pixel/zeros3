from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'ma1263/src/ma1263_test.go').read_text().replace('ma1263','ma1275').replace('MA1263','MA1275')
t=t.replace('"strings"','"strings"\n"sync"')
a='ma1232PutPart(t, ctx, rs, key, "", &view, 0, n, hex.EncodeToString(want))'
assert t.count(a)==1
t=t.replace(a,'ma1275Bounce(t,ctx,rs,key,&view,n,hex.EncodeToString(want),false)')
a='ma1275Bounce(t, ctx, rs, key, &view, n, hex.EncodeToString(want))'
assert t.count(a)==1
t=t.replace(a,'ma1275Bounce(t,ctx,rs,key,&view,n,hex.EncodeToString(want),true)')
a='v *ma1232View, n int64, hash string) {'
assert t.count(a)==1
t=t.replace(a,'v *ma1232View, n int64, hash string, pipe bool) {')
a='body := NewStream(v, 0, n)'
assert t.count(a)==1
t=t.replace(a,'''var body ma1275Owned
 if pipe {body=ma1275Pipe(v,0,n)}else{body=NewStream(v,0,n)}
 stop:=context.AfterFunc(ctx,func(){body.Close()});defer stop()''')
t=t.replace('func TestMA1275ClientAllocation','func TestMA1275ClientAllocation')
t+=(p/'pipe.go.txt').read_text()
(p/'src/ma1275_test.go').write_text(t)
helper=(p.parent/'ma1262/body.go').read_text().replace('package bodytest','package main',1)
(p/'src/ma1275_body_test.go').write_text(helper)

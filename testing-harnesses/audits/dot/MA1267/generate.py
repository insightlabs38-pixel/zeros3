from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1257/src/zeros3.go').read_text()
old='		err := r.once(ctx, method, rawURL, body, payload, hdr, handle)'
assert s.count(old)==1
s=s.replace(old,'''  var err error
  if source,_:=ctx.Value(ma1267SourceKey{}).(*ma1267Source);source!=nil{
   err=ma1267Attempt(ctx,r,method,rawURL,source,payload,handle)
  }else{err=r.once(ctx,method,rawURL,body,payload,hdr,handle)}''')
(p/'src/zeros3.go').write_text(s)
(p/'src/ma1267_body_test.go').write_text((p.parent/'ma1262/body.go').read_text().replace('package bodytest','package main',1))

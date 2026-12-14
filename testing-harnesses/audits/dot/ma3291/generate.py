from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
k="type authCtx struct {"
assert s.count(k)==1
s=s.replace(k,k+"\n    ma3291NoMemo bool",1)
start=s.index("func (c *authCtx) keepPiece(")
end=s.index("\nfunc ",start+1)
f=s[start:end]
k="\tif c.pieces == nil {"
assert f.count(k)==1
f=f.replace(k,"\tif c.ma3291NoMemo {return data}\n"+k)
s=s[:start]+f+s[end:]
start=s.index("func (s *Store) verifyBodyIn(")
end=s.index("\n// authPiecePool",start)
f=s[start:end]
k="\tscanInOrder(body)\n"
assert f.count(k)==1
f=f.replace(k,'''    if ma3291Direct.Load() {
        if p,ok:=body.(*authPinBody); ok && p.rec.Size>0 && p.rec.Size<=int64(len(buf)) &&
            len(p.rec.Pieces)==1 && p.rec.Pieces[0].Len==p.rec.Size {
            ctx.ma3291NoMemo=true
            data,e:=ctx.readPiece(p.rec.Pieces[0])
            ctx.ma3291NoMemo=false
            if e!=nil{return e}
            if int64(len(data))!=p.rec.Size || sha256.Sum256(data)!=sha {return errAuthMismatch}
            return nil
        }
    }
'''+k)
s=s[:start]+"var ma3291Direct atomic.Bool\n\n"+f+s[end:]
b.write_text(s)

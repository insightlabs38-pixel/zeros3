from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(root/"ma3264/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
k="type authPiecePool struct {"
assert s.count(k)==1
s=s.replace(k,k+"\n    ma3270Flights map[ma3270PieceKey]*ma3270PieceFlight",1)
i=s.index("func (c *authCtx) readPieceOwned(");j=s.index("// keepPiece accounts",i)
r=s[i:j]
x=r.index("\t} else if data = c.vp.get")
y=r.index("\n\treturn c.keepPiece",x)
r=r[:x]+'''    }else if c.vp!=nil && ma3270Share.Load(){
        var err error
        data,err=c.vp.ma3270Piece(p,func()([]byte,error){return c.ma3270ReadChecked(p)})
        if err!=nil{return nil,err}
    }else if data=c.vp.get(&p.SHA,p.Len);data==nil{
        var err error
        data,err=c.ma3270ReadChecked(p)
        if err!=nil{return nil,err}
        c.vp.put(&p.SHA,data)
    }'''+r[y:]
s=s[:i]+r+'''func(c *authCtx) ma3270ReadChecked(p authPiece)([]byte,error){
    if ma3264BeforePieceStorage!=nil{ma3264BeforePieceStorage(c,p)}
    data,err:=c.s.casReadWin(p.SHA,c.win)
    if err!=nil{return nil,err}
    if int64(len(data))!=p.Len{
        return nil,fmt.Errorf("%w: chunk %x is %d bytes, record says %d",errAuthCorrupt,p.SHA[:6],len(data),p.Len)
    }
    return data,nil
}

type ma3270PieceKey struct{sha [32]byte;n int64}
type ma3270PieceFlight struct{done chan struct{};data []byte;err error}
var ma3270Share atomic.Bool
var ma3270Joined atomic.Int64

func(p *authPiecePool) ma3270Piece(piece authPiece, read func()([]byte,error))([]byte,error){
    key:=ma3270PieceKey{piece.SHA,piece.Len}
    p.mu.Lock()
    if e:=p.at[key.sha];e!=nil{
        p.lru.MoveToBack(e)
        if data:=e.Value.(*authPoolEnt).data;int64(len(data))==key.n{
            p.mu.Unlock()
            return data,nil
        }
    }
    if f:=p.ma3270Flights[key];f!=nil{
        ma3270Joined.Add(1)
        p.mu.Unlock()
        <-f.done
        if f.err==nil{return f.data,nil}
        // Do not share a storage error across distinct proofs.
        data,err:=read()
        if err==nil{p.put(&key.sha,data)}
        return data,err
    }
    f:=&ma3270PieceFlight{done:make(chan struct{})}
    if p.ma3270Flights==nil{p.ma3270Flights=make(map[ma3270PieceKey]*ma3270PieceFlight)}
    p.ma3270Flights[key]=f
    p.mu.Unlock()
    f.data,f.err=read()
    if f.err==nil{p.put(&key.sha,f.data)}
    p.mu.Lock()
    delete(p.ma3270Flights,key)
    close(f.done)
    p.mu.Unlock()
    return f.data,f.err
}

'''+s[j:]
b.write_text(s)

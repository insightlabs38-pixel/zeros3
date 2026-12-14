from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
def edit(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
k="data, err = c.vp.ma3270Piece(p, func() ([]byte, error) { return c.ma3270ReadChecked(p) })"
edit(k,"""if ma3280Lazy.Load() {
        data, err = c.vp.ma3280Piece(p, func() ([]byte,error){return c.ma3270ReadChecked(p)})
    } else {
        """+k+"""
    }""")
a1=s.index("func (p *authPiecePool) put(")
b1=s.index("// authFrameKey",a1)
p=s[a1:b1]
x="\tdefer p.mu.Unlock()\n\tif p.at[*sha] != nil {"
assert p.count(x)==1
p=p.replace(x,"""\tdefer p.mu.Unlock()
    p.ma3280PutLocked(sha,data)
}

// ma3280PutLocked uses the same size check and admission as stock. Held: p.mu.
func(p *authPiecePool) ma3280PutLocked(sha *[32]byte,data []byte){
    if int64(len(data))>p.cap || p.at[*sha] != nil {""")
s=s[:a1]+p+s[b1:]
s+='''
var ma3280Lazy atomic.Bool

func(p *authPiecePool) ma3280Piece(piece authPiece,read func()([]byte,error))([]byte,error){
    key:=ma3270PieceKey{piece.SHA,piece.Len}
    p.mu.Lock()
    if e:=p.at[key.sha];e!=nil{
        p.lru.MoveToBack(e)
        if data:=e.Value.(*authPoolEnt).data;int64(len(data))==key.n{
            p.mu.Unlock()
            return data,nil
        }
    }
    // A present nil entry is a leader that nobody joined.
    if f,pending:=p.ma3270Flights[key];pending{
        if f==nil{
            f=&ma3270PieceFlight{done:make(chan struct{})}
            p.ma3270Flights[key]=f
        }
        ma3270Joined.Add(1)
        p.mu.Unlock()
        <-f.done
        if f.err==nil{return f.data,nil}
        data,err:=read()
        if err==nil{p.put(&key.sha,data)}
        return data,err
    }
    if p.ma3270Flights==nil{p.ma3270Flights=make(map[ma3270PieceKey]*ma3270PieceFlight)}
    p.ma3270Flights[key]=nil
    p.mu.Unlock()
    data,err:=read()
    p.mu.Lock()
    f:=p.ma3270Flights[key]
    delete(p.ma3270Flights,key)
    if err==nil{p.ma3280PutLocked(&key.sha,data)}
    if f!=nil{f.data,f.err=data,err}
    p.mu.Unlock()
    if f!=nil{close(f.done)}
    return data,err
}
'''
b.write_text(s)

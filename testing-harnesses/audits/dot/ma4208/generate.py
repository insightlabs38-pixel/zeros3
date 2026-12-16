from pathlib import Path
import sys
src, supplemental, out = map(Path,sys.argv[1:])
s = src.read_text()
def one(s,a,b):
    assert s.count(a)==1,(a,s.count(a))
    return s.replace(a,b)
def part(a,b,fn):
    global s
    i=s.index(a)
    j=s.index(b,i+len(a))
    s=s[:i]+fn(s[i:j])+s[j:]
part('type ncNumcoreEncOpts struct {','// EncStats',lambda p:one(p,'type ncNumcoreEncOpts struct {','type ncNumcoreEncOpts struct {\n ma4208Layout func(*ncNumcoreObject,int64,int64)'))
part('func ncNumcoreEncode(', 'type ncNumcore_countW',lambda p:one(p,'st.Bytes = cw.n','st.Bytes = cw.n\n if o.ma4208Layout!=nil{o.ma4208Layout(obj,dirOff,cw.n)}'))
def price(p):
    p=one(p,'var size, windows int64','var size, windows int64\n var q *ma4208Quote\n mode:=ma4208Mode.Load()')
    p=one(p,'var cw authCountWriter','''var cw authCountWriter
    var writer io.Writer=&cw
    var observe func(*ncNumcoreObject,int64,int64)
    if mode>0 && g.pc==nil {
        q=&ma4208Quote{}
        writer=q
        if mode==2 {observe=q.layout}
    }''')
    p=one(p,'ctx, &cw, tgt','ctx, writer, tgt')
    p=one(p,'Window: int64(ma4172Window.Load())','Window: int64(ma4172Window.Load()),ma4208Layout:observe')
    p=one(p,'size, windows = cw.n, max(st.Windows, 1)','''size, windows = cw.n, max(st.Windows, 1)
    if q!=nil {size=q.n}''')
    p=one(p,'ps := make([]authPiece, k)\n\tfor i := range k {','''var ps []authPiece
    precise:=q!=nil && !q.capped
    if precise {
        var e error
        ps,e=q.w.finish()
        if e!=nil{return e}
        if q.w.n!=size || int64(len(ps))!=(size+xdPieceSize-1)/xdPieceSize {return errors.New("MA4208 piece size drift")}
    } else {
        ps=make([]authPiece, k)
        for i := range k {''')
    p=one(p,'if err := g.deltaShell','}\n if err := g.deltaShell')
    p=one(p,'g.layoutLinear(o, nd.size)','''if precise {
         o.ma4208Exact=true
         ma4208Offers.Add(1)
    }
    if precise && mode==2 {
        for _,idx:=range q.hdr{o.hdr=append(o.hdr,o.pieces[idx])}
        o.units=q.units
    } else {
        g.layoutLinear(o, nd.size)
    }''')
    return p
part('func (g *rgGraph) zn7OptOver(', '// pcGet',price)
part('type rgOpt struct {','type rgNode struct',lambda p:one(p,'type rgOpt struct {','type rgOpt struct {\n ma4208Exact bool'))
def publish(p):
    return one(p,'obj, err := ncNumcoreOpenObject','''if o.ma4208Exact {
        if len(ps)!=len(o.pieces){return nil,errors.New("MA4208 planned piece count drift")}
        for i,p:=range ps{
            id:=o.pieces[i]
            if p.SHA!=g.csha[id] || p.Len!=g.clen[id] {return nil,errors.New("MA4208 planned piece digest/length drift")}
        }
        ma4208Applied.Add(1)
    }
    obj, err := ncNumcoreOpenObject''')
part('func (g *rgGraph) zn7Encode(', '// ---- partitions',publish)
out.write_text(s+"\n"+supplemental.read_text())

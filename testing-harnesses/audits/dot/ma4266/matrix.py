from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4244","MA4266")
s=s.replace("x.ma4244StockExplicit","x.explicit")
x="c, d := y.explicit(bw, lim)"
assert s.count(x)==1
s=s.replace(x,'''c,d:=y.explicitFor(bw,lim,true)
                    z:=repPQrrd{b:wire[:cut]}
                    h,p:=z.explicitFor(bw,lim,false)
                    if h!=nil||p!=nil||fmt.Sprint(x.err)!=fmt.Sprint(z.err)||x.pos!=z.pos {
                        t.Fatal("skipped output changed wire validation",bw,m,lim,cut,x.err,z.err,x.pos,z.pos)
                    }''')
s=s.replace("ma4244StockSplit(wire, nil, false, lim)","repPQParseRecipe(wire,lim)",1)
x="if !bytes.Equal(got.Bytes(), raw[r[0]:r[0]+r[1]]) {"
assert s.count(x)==1
s=s.replace(x,'''sc,e:=repPQparseRecipeMembersSelect(wire,nil,false,lim,true,r[0],r[0]+r[1]);mustOK(t,e)
                var selected bytes.Buffer
                _,e=repPQdecodeRange(&selected,sc,get,r[0],r[1],lim);mustOK(t,e)
                if !bytes.Equal(selected.Bytes(),got.Bytes()){t.Fatal("scoped holdout differs",r)}
                '''+x,1)
b.write_text(s)

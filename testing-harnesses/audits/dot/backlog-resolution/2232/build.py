from pathlib import Path
d=Path(__file__).parent
base=Path('/tmp/zs-resume/studies/2223/final/zeros3.go').read_text()
a=base.index('func (s *Store) ArrayImportDir(');b=base.index('// arrayShardCuts says',a)
p=base[a:b].replace('ArrayImportDir(ctx context.Context, dir, tree, at string)','arrayImportPolicy2232(ctx context.Context, dir, tree, at string, threshold int64)')
start=p.index('\t\t\t\tvar cuts []int64')
end=p.index('\n\t\t\t\tafter, err := f.Stat()',start)
p=p[:start]+'''
                var body []byte
                if nbytes<=max(int64(arrayInlineData),threshold){
                    body=make([]byte,nbytes)
                    if _,err:=io.ReadFull(io.NewSectionReader(f,0,nbytes),body);err!=nil{return err}
                }
                var cuts []int64
                for d:=path.Dir(rel);;d=path.Dir(d){
                    d=arrayClean(d)
                    if n:=nodes[d];n!=nil&&!n.group{
                        key:=strings.TrimPrefix(strings.TrimPrefix(rel,d),"/")
                        if c,ok:=n.cellOf(key);ok&&n.opaque==""&&n.chain.ab.shard!=nil{
                            if body!=nil{cuts=arrayShardCuts(n,c,body)}else{cuts=arrayHostImportCuts(n,c,&arrayHostImportSource{f:f,n:nbytes})}
                        }
                        break
                    }
                    if d==""{break}
                }
                if want,ok:=meta[rel];ok{
                    if body!=nil{
                        if sha256.Sum256(body)!=want{return arrayErr("array metadata %s changed during import",rel)}
                    }else{
                        h:=sha256.New();n,err:=io.Copy(h,io.NewSectionReader(f,0,nbytes));if err!=nil{return err}
                        if n!=nbytes||[32]byte(h.Sum(nil))!=want{return arrayErr("array metadata %s changed during import",rel)}
                    }
                }
                if nbytes<=arrayInlineData&&cuts==nil{
                    ops=append(ops,FileTreeOp{Op:"put",Path:name,Data:body})
                }else{
                    put:=func(sum [32]byte,b []byte)error{return sink.put(sum,b,false)}
                    var pieces []FileTreePiece
                    var err error
                    if body!=nil{pieces,err=arrayPieces(body,cuts,put)}else{pieces,err=arrayHostImportPieces(f,nbytes,cuts,scratch,put)}
                    if err!=nil{return err}
                    size:=nbytes;ops=append(ops,FileTreeOp{Op:"put",Path:name,Chunks:pieces,Size:&size})
                }
'''+p[end:]
header='''package main
import("context";"crypto/sha256";"encoding/hex";"math";"os";"path";"path/filepath";"slices";"strings";"io")
'''
(d/'stock_oracle_test.go').write_text(header+p)

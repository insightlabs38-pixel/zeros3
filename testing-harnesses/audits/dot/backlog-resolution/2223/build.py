from pathlib import Path
import sys
d=Path(__file__).parent
base=Path(sys.argv[1]).read_text()
a=base.index('func (s *Store) ArrayImportDir(');b=base.index('// arrayShardCuts says',a)
old=base[a:b]
# Reuse independently measured native-reader implementations, not a second patch.
ref=Path('/tmp/zs-resume/studies/2199/regression_test.go').read_text()
ra=ref.index('type hostSource2199');rb=ref.index('func TestBacklogNativeArrayPieceStreaming2199',ra)
helper=ref[ra:rb].replace('hostSource2199','arrayHostImportSource').replace('cuts2199','arrayHostImportCuts').replace('piecesReader2199','arrayHostImportPieces')
# Existing array read index size bound; do not allocate unbounded range.
helper=helper.replace('b := make([]byte, n)','if n > arrayMaxChunk+1<<20 {return nil,arrayErr("host shard span too large")}; b := make([]byte, n)')
# Preserve exact buffer lifetime as volSink.put may retain beyond call.
p=old.replace('sizes := map[string]int64{}','sizes := map[string]int64{}\nmeta := map[string][32]byte{}')
p=p.replace('nodes[arrayClean(path.Dir(rel))] = n','nodes[arrayClean(path.Dir(rel))] = n\nmeta[rel]=sha256.Sum256(b)')
p=p.replace('dirs := map[string]bool{}','dirs := map[string]bool{}\nscratch:=make([]byte,cdcMaxChunkSize)')
start=p.index('\t\t\tb, err := readHostFile(dir, rel)',p.index('var ops []FileTreeOp'))
end=p.index('\n\t\t\tres.Files++',start)
p=p[:start]+''' 
            name := path.Join(at, rel)
            if d := path.Dir(name); d != "." && !dirs[d] {
                dirs[d] = true
                ops = append(ops, FileTreeOp{Op:"mkdir",Path:d,All:true})
            }
            nbytes:=sizes[rel]
            err:=func()error{
                f,err:=os.Open(filepath.Join(dir,filepath.FromSlash(rel)))
                if err!=nil{return err}
                defer f.Close()
                before,err:=f.Stat()
                if err!=nil{return err}
                if !before.Mode().IsRegular() || before.Size()!=nbytes{return arrayErr("source file %s changed during import",rel)}
                var cuts []int64
                for d:=path.Dir(rel);;d=path.Dir(d){
                    d=arrayClean(d)
                    if n:=nodes[d];n!=nil&&!n.group{
                        key:=strings.TrimPrefix(strings.TrimPrefix(rel,d),"/")
                        if c,ok:=n.cellOf(key);ok&&n.opaque==""&&n.chain.ab.shard!=nil{
                            cuts=arrayHostImportCuts(n,c,&arrayHostImportSource{f:f,n:nbytes})
                        }
                        break
                    }
                    if d==""{break}
                }
                // Metadata is normally small. Read exactly the original bytes
                // whether or not the descriptor path requires a chunked file.
                var body []byte
                if want,ok:=meta[rel];ok{
                    h:=sha256.New();n,err:=io.Copy(h,io.NewSectionReader(f,0,nbytes));if err!=nil{return err}
                    if n!=nbytes||[32]byte(h.Sum(nil))!=want{return arrayErr("array metadata %s changed during import",rel)}
                }
                if nbytes<=arrayInlineData&&cuts==nil{
                    body=make([]byte,nbytes)
                    if _,err:=io.ReadFull(io.NewSectionReader(f,0,nbytes),body);err!=nil{return err}
                    if want,ok:=meta[rel];ok&&sha256.Sum256(body)!=want{return arrayErr("array metadata %s changed during import",rel)}
                    ops=append(ops,FileTreeOp{Op:"put",Path:name,Data:body})
                }else{
                    pieces,err:=arrayHostImportPieces(f,nbytes,cuts,scratch,func(sum [32]byte,b []byte)error{return sink.put(sum,b,false)})
                    if err!=nil{return err}
                    size:=nbytes;ops=append(ops,FileTreeOp{Op:"put",Path:name,Chunks:pieces,Size:&size})
                }
                after,err:=f.Stat();if err!=nil{return err}
                if after.Size()!=before.Size()||!after.ModTime().Equal(before.ModTime()){return arrayErr("source file %s changed while reading",rel)}
                return nil
            }()
            if err!=nil{return false,err}
'''+p[end:]
p=p.replace('res.FileBytes += int64(len(b))','res.FileBytes += nbytes')
(d/'modified.go').write_text(base[:a]+helper+'\n'+p+base[b:])
(d/'stock_oracle_test.go').write_text('package main\nimport("context";"path";"strings";"encoding/hex";"os";"path/filepath";"math";"slices")\n'+old.replace('ArrayImportDir(', 'stockArrayImport2223('))

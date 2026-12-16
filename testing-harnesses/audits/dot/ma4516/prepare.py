from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4504PhysicalConcatPacking','TestMA4516RealCorpusPhysicalPacking').replace('MA4504 physical','MA4516 physical').replace('MA4504 wire','MA4516 wire')
i=s.index('f, e := os.Open(os.Getenv("MA4494_TRACE"))')
j=s.index('names := []string',i)
s=s[:i]+'d:=map[string][]ma4494Span{}\n'+s[j:]
s=s.replace('"bufio"\n','').replace('"encoding/json"\n','')
x='files[name] = b\n\t\trows := d[name]'
assert s.count(x)==1
s=s.replace(x,'''files[name] = b
        actual,e:=vx4514Locator(bytes.NewReader(b),int64(len(b)));ok4494(t,e)
        for _,a:=range actual {
            d[name]=append(d[name],ma4494Span{
                Leaf:[][2]int64{{a.Lo,a.Hi}},
                Shas:[]string{fmt.Sprintf("%x",sha256.Sum256(b[a.Lo:a.Hi]))},
            })
        }
        rows := d[name]''')
x='if len(rows) != 128'
assert s.count(x)==1;s=s.replace(x,'if len(rows) < 1200')
# Actual physical holdout: select compression (raw geometry is already LR1104)
# and include the 2 KiB append candidate. Exact full and all selected headers
# still run, so a decision never follows from aggregate byte counters alone.
s=s.replace('[]int64{0, 1024, 4096}', '[]int64{0, 1024, 2048, 4096}')
s=s.replace('[]bool{false, true}','[]bool{true}')
s=s.replace('"testing"', '"testing"\n "io"',1)
a='s, e := OpenStore(dir)'
assert s.count(a)==1
s=s.replace(a,'descs:=map[[32]byte]*repDesc{}\n'+a,1)
a='ok4494(t, p.Put(id, wires[i]))'
assert s.count(a)==1
s=s.replace(a,'''if len(wires[i])<=repDirectMax{
                ok4494(t,p.Put(id,wires[i]))
            } else {
                d:=&repDesc{Size:int64(len(wires[i]))}
                c:=newCDCChunker(bytes.NewReader(wires[i]))
                func(){
                    defer c.release()
                    for {
                        part,e:=c.nextView()
                        if e==io.EOF{break};ok4494(t,e)
                        h:=sha256.Sum256(part)
                        ok4494(t,p.Put(h,part))
                        d.Refs=append(d.Refs,repChunkRef{SHA:h,Len:uint32(len(part))})
                    }
                }()
                ok4494(t,d.validate())
                descs[id]=d
            }''')
a='ok4494(t, s.Close())'
assert s.count(a)==1
s=s.replace(a,'''if len(descs)>0{
        // Persist the exact descriptor wire in this isolated footprint without
        // advertising it as an engine manifest or installing an authority root.
        mount:=&repRoot{ManifestUUID:"lab-physical",ObjSHA:sha256.Sum256(want[0]),ObjSize:int64(len(want[0])),Rep:sha256.Sum256(wires[0]),Descs:descs}
        content,e:=mount.marshal();ok4494(t,e)
        p:=filepath.Join(dir,"lab-descriptors")
        ok4494(t,os.WriteFile(p,content,0600))
        x,e:=os.ReadFile(p);ok4494(t,e)
        check,e:=unmarshalRepRoot(x);ok4494(t,e);descs=check.Descs
    }
    '''+a)
a='src := s.newRepSource(nil, nil)'
assert s.count(a)==1
s=s.replace(a,'src := s.newRepSource(descs, nil)')

b.write_text(s)

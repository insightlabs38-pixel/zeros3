from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text().replace('"testing"','"testing"\n "syscall"').replace('TestMA4494AuthenticatedConcatGeometry','TestMA4504PhysicalConcatPacking')
s=s.replace('[]int64{0, 1024, 2048, 4096, 8192, 11264}','[]int64{0, 1024, 4096}')
a='var baseWire int'
assert s.count(a)==1
s=s.replace(a,a+'''
        var baseRep *repObject
        var baseWireData []byte
''')
a='baseWire = len(wire)'
assert s.count(a)==1
s=s.replace(a,a+'''
        baseRep=rep
        baseWireData=wire
''')
a='t.Logf("MA4494 width='
i=s.index(a)
j=s.index('\n',i)
s=s[:i]+'''t.Logf("MA4504 wire width=%d variant=%s raw_noindex=%d/%d",k,name,dual,single)
    for _,compression:=range []bool{false,true}{
        current,cp:=ma4504Pack(t,compression,[]*repObject{rep},[][]byte{wire},[]map[[32]byte][]byte{body},[][]byte{raw})
        history,hp:=ma4504Pack(t,compression,[]*repObject{baseRep,rep},[][]byte{baseWireData,wire},[]map[[32]byte][]byte{base,body},[][]byte{files["base"],raw})
        t.Logf("MA4504 physical width=%d variant=%s compression=%t current=%d retained=%d packs=%d/%d",k,name,compression,current,history,cp,hp)
    }
'''+s[j:]
s+='''
func ma4504Pack(t *testing.T, comp bool,reps []*repObject,wires [][]byte, bodies []map[[32]byte][]byte, want [][]byte)(int64,int) {
    t.Helper()
    dir,e:=os.MkdirTemp(os.Getenv("MA4504_PHYS_ROOT"),"pack-only-");ok4494(t,e);defer os.RemoveAll(dir)
    s,e:=OpenStore(dir);ok4494(t,e)
    for i,r:=range reps{
        p:=s.newPackSink(r.Size)
        if comp {if p.comp==nil {p.comp=newPackCompressor()}} else {p.comp=nil}
        p.flushMin=1; p.sync=true; p.hold=true
        func(){
            defer p.Abort()
            for _,m:=range r.Members{
                b:=bodies[i][m.SHA]
                if int64(len(b))!=m.Size{t.Fatal("stored member fixture",i)}
                ok4494(t,p.Put(m.SHA,b))
            }
            id:=sha256.Sum256(wires[i])
            ok4494(t,p.Put(id,wires[i]))
            ok4494(t,p.Flush())
        }()
    }
    ok4494(t,s.Close())
    s,e=OpenStore(dir);ok4494(t,e);defer s.Close()
    count:=len(s.packSnap().packs)
    if count==0 {t.Fatal("expected actual pack layout")}
    src:=s.newRepSource(nil,nil);defer src.close()
    env:=&repEnv{Src:src,Limits:repProdLimits}
    var out bytes.Buffer
    for i,w:=range wires{
        id:=sha256.Sum256(w);out.Reset()
        n,h,e:=env.reconstruct(id,&out);ok4494(t,e)
        if n!=int64(len(want[i]))||h!=sha256.Sum256(want[i])||!bytes.Equal(out.Bytes(),want[i]){t.Fatal("reopened physical body",i)}
    }
    var alloc int64
    ok4494(t,filepath.WalkDir(dir,func(_ string, ent os.DirEntry, e error)error{
        if e!=nil{return e}
        if ent.IsDir(){return nil}
        f,e:=ent.Info();if e!=nil{return e}
        if f.Mode().IsRegular(){alloc+=f.Sys().(*syscall.Stat_t).Blocks*512}
        return nil
    }))
    return alloc,count
}
'''
q.write_text(s)

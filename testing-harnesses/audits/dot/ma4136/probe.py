from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4106","4136").replace("MA4136_DIR","MA4106_DIR")
def put(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
put('"syscall"','"syscall"\n"sync/atomic"')
start=s.index('ofs:=[]int{')
end=s.index('opts,declined:=0,0', start)
s=s[:start]+'''
                    last:=len(versions)-1
                    signed:=gf2SignedReader(t,l)
                    for i,v:=range versions{
                        var m manifestV1
                        if i==last{_,m,e=l.s.HeadObject("b",key)}else{
                            m,e=l.s.readVerifiedManifest(old[i].manifestUUID,old[i].manifestSHA256)
                        }
                        mustOK(t,e)
                        id:=sha256.Sum256(v)
                        if m.ObjectSHA256!=ma4136DigestHex(v){t.Fatal("wrong historical manifest")}
                        rec,e:=l.s.authLoad(id);mustOK(t,e)
                        form,depth,zn:=-1,-1,false
                        if rec!=nil{
                            form,depth=int(rec.Form),int(rec.Depth)
                            if rec.Form==authFormDelta{
                                c:=l.s.newAuthCtx()
                                zn=authZN7IsContainer(c,rec)
                                c.close()
                            }
                        }
                        for _,width:=range []int{4096,128<<10,512<<10,len(v)}{
                            var acc ma4136Reads
                            trials:=12
                            if width==len(v){trials=1}
                            for j:=range trials{
                                o:=0
                                if width<len(v){
                                    o=(j*109881+headerLen-3)%(len(v)-width+1)
                                    if j==1{o=len(v)-width}
                                }
                                var got []byte
                                func(){
                                    if !ma4136IO.CompareAndSwap(nil,&acc){t.Fatal("trace already live")}
                                    defer ma4136IO.Store(nil)
                                    if i==last{
                                        if width==len(v){got=signed(key,0,0)}else{got=signed(key,o,width)}
                                    }else{
                                        out,err:=df110Read(l.s,m,int64(o),int64(o+width-1))
                                        mustOK(t,err)
                                        got=out
                                    }
                                }()
                                if !bytes.Equal(got,v[o:o+width]){t.Fatalf("reconstruction differs %d %d %d",i,o,width)}
                            }
                            if acc.packBytes.Load()+acc.looseBytes.Load()==0{t.Fatal("read path was not observed")}
                            t.Logf("MA4136 load family=%s mode=%s index=%d form=%d depth=%d zn7=%v width=%d n=%d packed=%d calls=%d loose=%d loose_calls=%d",
                                family,mode,i,form,depth,zn,width,trials,acc.packBytes.Load(),acc.packCalls.Load(),
                                acc.looseBytes.Load(),acc.looseCalls.Load())
                        }
                    }
                '''+s[end:]
s+='''
type ma4136Reads struct{
    packBytes,packCalls,looseBytes,looseCalls atomic.Int64
}
var ma4136IO atomic.Pointer[ma4136Reads]
'''
b.write_text(s)

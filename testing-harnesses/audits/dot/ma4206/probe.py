from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4192","MA4206").replace("ma4192Shared","ma4206Shared")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put('sharedBefore := ma4206Shared(t, l, head, "stage-2.safetensors")',
    'sharedBefore,payloadBefore,unionBefore:=ma4206Shared(t,l,head,"stage-2.safetensors")')
put('sharedAfter := ma4206Shared(t, l, head, "stage-2.safetensors")',
    'sharedAfter,payloadAfter,unionAfter:=ma4206Shared(t,l,head,"stage-2.safetensors")')
put('shared_stored_before=%d shared_stored_after=%d','shared_records_before=%d shared_records_after=%d shared_payload_before=%d shared_payload_after=%d union_payload_before=%d union_payload_after=%d')
put('source, sharedBefore, sharedAfter)','source,sharedBefore,sharedAfter,payloadBefore,payloadAfter,unionBefore,unionAfter)')
i=s.index('func ma4206Shared(')
s=s[:i]+'''
func ma4206Shared(t *testing.T,l *repLab,a,b string)(int,int64,int64){
    t.Helper()
    physical:=func(k string)map[[32]byte]int64{
       e,_:=l.manifest(k)
       r:=repMustRoot(t,l.s,e.manifestUUID)
       src:=l.s.newRepSource(r.Descs,nil)
       defer src.close()
       g,e2:=(&repEnv{Src:src,Limits:repProdLimits}).reachable(r.Rep)
       mustOK(t,e2)
       if len(g.Bodies)!=0{t.Fatal("missing non-CAS body accounting",k)}
       out:=map[[32]byte]int64{}
       add:=func(id [32]byte,n int64){
          if id==repEmptySHA{return}
          if old,ok:=out[id];ok&&old!=n{t.Fatal("conflicting physical record lengths",k,old,n)}
          out[id]=n
       }
       for _,id:=range g.Order{
           if id==repEmptySHA{continue}
           if d:=src.desc(id);d!=nil{
               for _,r:=range d.Refs{add(r.SHA,int64(r.Len))}
           }else{
               n,e:=src.Size(id);mustOK(t,e)
               add(id,n)
           }
       }
       return out
    }
    x,y:=physical(a),physical(b)
    shared:=0
    var overlap,union int64
    for key,n:=range x{
       union+=n
       if m,ok:=y[key];ok{
           if n!=m{t.Fatal("verified digest with different length",n,m)}
           shared++
           overlap+=n
       }
    }
    for key,n:=range y{if _,ok:=x[key];!ok{union+=n}}
    return shared,overlap,union
}
'''
b.write_text(s)

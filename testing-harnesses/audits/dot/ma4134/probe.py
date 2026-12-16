from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4130","4134")
def put(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
put('[]string{"cdc","mixed","archive","mixed-no-rep"}','[]string{"cdc","mixed","archive","mixed-price-current"}')
put('case "mixed-no-rep":p.AllowRep=false','case "mixed-price-current":p.PriceCurrentStorage=true')
put('ma4134AuditPacks(t,l,key,mode,"reclaimed",originals)',
    '''ma4134AuditPacks(t,l,key,mode,"reclaimed",originals)
                    l.offline(func(){
                        rp,e:=repackStore(d,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true,KeepUnchanged:true})
                        mustOK(t,e)
                        if !rp.LiveSetOK{t.Fatal("unsafe physical control")}
                        t.Logf("MA4134 recompressed mode=%s source_packs=%d rewritten=%d initial_file_bytes=%d",mode,rp.PacksSelected,rp.PacksRewritten,rp.PackFileBytes)
                    })
                    l.close()
                    l.open()
                    l.s.SetAuthorityCache(0)
                    l.verifyOK("recompressed test layout")
                    ma4134Layout(t,d,"recompressed")
                    ma4134AuditPacks(t,l,key,mode,"recompressed",originals)''')
b.write_text(s)

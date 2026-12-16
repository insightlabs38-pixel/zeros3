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
                        t.Logf("MA4134 recompressed mode=%s source_packs=%d rewritten=%d initial_file_bytes=%d bytes_read=%d written=%d preflight_read=%d",mode,rp.PacksSelected,rp.PacksRewritten,rp.PackFileBytes,rp.BytesRead,rp.BytesWritten,rp.PreflightReadBytes)
                    })
                    l.close()
                    l.open()
                    l.s.SetAuthorityCache(0)
                    l.verifyOK("recompressed test layout")
                    ma4134Layout(t,d,"recompressed")
                    ma4134AuditPacks(t,l,key,mode,"recompressed",originals)''')
put("counts:=map[string][2]int64{}",
    "counts:=map[string][2]int64{}\n quoted:=map[[32]byte]bool{}\n var planeStored,planePrice int64")
put("a[1]+=int64(ent.stored)+ent.recHdr()+packIndexEntrySize",
    """a[1]+=int64(ent.stored)+ent.recHdr()+packIndexEntrySize
            if own[ent.sha]&4!=0&&live.has(ent.sha)&&!quoted[ent.sha]{
                quoted[ent.sha]=true
                bytes,e:=s.casRead(ent.sha);if e!=nil{return e}
                planeStored+=int64(ent.stored)
                planePrice+=packPriceLen(bytes)
            }""")
put("return seen",
    """t.Logf("MA4134 plane payload mode=%s phase=%s unique=%d stored=%d estimated_level6=%d",
           mode,phase,len(quoted),planeStored,planePrice)
    return seen""")
b.write_text(s)

from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4134","4152")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put('"testing"','"testing"\n"sync/atomic"')
put('[]string{"cdc","mixed","archive","mixed-price-current"}',
    '[]string{"cdc","mixed","archive","mixed-price-current","mixed-publish-compressed","archive-publish-compressed","mixed-cli-raw-benefit"}')
put('case "archive":p.Profile="archive"','case "archive","archive-publish-compressed":p.Profile="archive"')
put('rep,e=l.s.AuthorityOptimize(context.Background(),p)',
    '''func(){
                    ma4152CompressRep.Store(mode=="mixed-publish-compressed"||mode=="archive-publish-compressed")
                    defer ma4152CompressRep.Store(false)
                    rep,e=l.s.AuthorityOptimize(context.Background(),p)
                }()''')
put('rp,e:=repackStore(d,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true,KeepUnchanged:true})',
    """o:=repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true,KeepUnchanged:true}
                        if mode=="mixed-cli-raw-benefit"{
                            o.Recompress=false
                            o.RawMinBenefit=archiveMinBenefit
                        }
                        rp,e:=repackStore(d,o)""")
# Keep the publication results separated from the explicit recode control.
put('ma4152AuditPacks(t,l,key,mode,"reclaimed",originals)',
    '''ma4152AuditPacks(t,l,key,mode,"reclaimed",originals)
                    preSigned:=gf2SignedReader(t,l)
                    preV:=versions[len(versions)-1]
                    if !bytes.Equal(preSigned(key,0,0),preV)||
                       !bytes.Equal(preSigned(key,headerLen,4096),preV[headerLen:headerLen+4096]){
                          t.Fatal("exact current signed bytes before additional recode")
                    }''')
s+='\nvar ma4152CompressRep atomic.Bool\n'
b.write_text(s)

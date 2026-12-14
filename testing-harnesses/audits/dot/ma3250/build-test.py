from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3245","ma3250").replace("MA3245","MA3250")
s=s.replace('"bytes"','"bytes"\n"context"')
i=s.index("\topt := b4Opts()")
j=s.index("\tmustOK(t, s.Close())",i)
s=s[:i]+'''    isolatedBytes,deadBody:=ma3250ReadOnlyDeadBlocks(t,s,group,keep)
    t.Logf("MA3250 no-write discard ceiling target=%d full_dead_blocks_bytes=%d dead_record_bytes=%d",target,isolatedBytes,deadBody)
    rule:=multipartExpiryRule{Bucket:"b",Prefix:"pending",Days:1}
    expired,e:=s.expireMultipart(t.Context(),&rule,now)
    mustOK(t,e)
    if expired!=16{t.Fatal("wrong expiry count",expired)}
    afterAbort,abortedPacks:=ma3250PackBlocks(t,s)
    if afterAbort!=blocksBefore||abortedPacks!=packsBefore{t.Fatal("expiry itself touched pack layout",blocksBefore,afterAbort)}
    mustOK(t,s.Close())
    s=nil
    s=b4OpenMaint(t,dir)
    if p,e:=s.ListPartsPage("b","pending",ids[0],0,100);!errors.Is(e,errNoSuchUpload)||len(p.parts)!=0{t.Fatal("expired upload reopened",e)}

    opt:=b4Opts()
    opt.Repack=false
    noRewrite,e:=s.maintainOnline(context.Background(),opt)
    mustOK(t,e)
    afterNoRewrite,packN:=ma3250PackBlocks(t,s)
    if !noRewrite.LiveSetOK||noRewrite.BytesWritten!=0||afterNoRewrite>afterAbort{
      t.Fatalf("dead-only policy did not preserve live-run invariants: %+v",noRewrite)
    }
    if target>=8<<20 && afterNoRewrite!=afterAbort{
      t.Fatal("mixed pack unexpectedly retired under dead-only policy")
    }
    opt.Repack=true
    opt.MaxLivePercent=defaultRepackMaxLivePercent
    opt.MaxSourcePacks=8
    r,e:=s.maintainOnline(t.Context(),opt)
    mustOK(t,e)
    if !r.LiveSetOK||r.PacksRetired+noRewrite.PacksRetired==0{
      t.Fatalf("no retirement after enabling repack: off=%+v on=%+v", noRewrite,r)
    }
    t.Logf("MA3250 split target=%d before=%d expiry=%d no_rewrite=%d no_rewrite_packs=%d/%d no_rewrite_removed=%d copied_when_enabled=%d",
      target,blocksBefore,afterAbort,afterNoRewrite,packsBefore,packN,noRewrite.PacksRetired,r.BytesWritten)
'''+s[j:]
i=s.index("func ma3250PackBlocks(")
j=s.index("func TestMA3250PackedExpiryReclaim",i)
f=s[i:j]
f=f.replace("return physical, n", """var diskBlocks int64
    diskFiles:=0
    entries,e:=os.ReadDir(tierPackDir(s.root,tierHot))
    mustOK(t,e)
    for _,entry:=range entries {
        if entry.IsDir()||!isPackFileName(entry.Name()){continue}
        st,e:=entry.Info();mustOK(t,e)
        diskBlocks+=512*st.Sys().(*syscall.Stat_t).Blocks
        diskFiles++
    }
    if diskFiles!=n||diskBlocks!=physical{
        t.Fatalf("physical inventory differs from opened sealed packs: %d/%d files, %d/%d bytes",diskFiles,n,diskBlocks,physical)
    }
    return diskBlocks, diskFiles""")
assert "diskFiles" in f
s=s[:i]+f+s[j:]
s += '\n' + r"""
// Sum dead record coverage only. This never writes or punches any file, and
// it does not override the whole-body proof, footer or format invariants.
func ma3250ReadOnlyDeadBlocks(t *testing.T,s *Store, group,keep map[[32]byte][]byte)(whole,dead int64){
    t.Helper()
    const block int64=4096
    ps:=s.packSnap()
    for idx,p:=range ps.packs{
        if p.open||ps.isGone(uint32(idx)){continue}
        info,entries,e:=verifyPackFile(p.path)
        mustOK(t,e)
        covered:=map[int64]int64{}
        for _,item:=range entries{
            if _,old:=group[item.sha];!old{continue}
            if _,live:=keep[item.sha];live{continue}
            lo,hi:=int64(item.off)-item.recHdr(),int64(item.off)+int64(item.stored)
            if lo<0||hi>info.size||hi<=lo{t.Fatal("invalid dead-record span",lo,hi,info.size)}
            dead+=hi-lo
            for lo<hi{
                index:=lo/block
                n:=min(hi-lo,block-lo%block)
                covered[index]+=n
                if covered[index]>block{t.Fatal("overlapping dead-record spans")}
                lo+=n
            }
        }
        for _,bytes:=range covered{if bytes==block{whole+=block}}
    }
    if dead<=0||whole>dead{t.Fatal("missing or impossible dead coverage",whole,dead)}
    return
}
"""
b.write_text(s)

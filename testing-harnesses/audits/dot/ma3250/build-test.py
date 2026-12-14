from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3245","ma3250").replace("MA3245","MA3250")
s=s.replace('"bytes"','"bytes"\n"context"')
i=s.index("\topt := b4Opts()")
j=s.index("\tmustOK(t, s.Close())",i)
s=s[:i]+'''    rule:=multipartExpiryRule{Bucket:"b",Prefix:"pending",Days:1}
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
b.write_text(s)

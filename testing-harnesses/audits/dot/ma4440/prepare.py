from pathlib import Path
import sys
src,t,base=map(Path,sys.argv[1:]);s=src.read_text()
i=s.index('func (s *Store) ma4438ClassifyStock(');j=s.index('\n}',i)+3
base.write_text('package main\nimport "fmt"\n'+s[i:j]+'\n')
src.write_text(s[:i]+s[j:])
p=t.read_text();p=p.replace('TestMA4438ResidentTargetFlags','TestMA4440PlacementTargetFlags').replace('MA4438','MA4440')
i=p.index('\n\tfor _, k := range []struct')
p=p[:i]+'''
    format:=s.formatSnapshot()
    _,err:=buildLocatorGeneration(s.root,format);ok4434(t,err)
    files,err:=listPackInventory(s.root,format.StoreFormatVersion);ok4434(t,err)
    disk,err:=loadLocatorGenerationProfile(s.root,format.StoreID,files,true);ok4434(t,err)
    if len(disk.levels)!=1||disk.levels[0].disk==nil{t.Fatal("did not open genuine disk-backed locator")}
    defer disk.levels[0].disk.file.Close()
    for j:=range disk.packs{
        tg:=&tierTargets{want:want}
        got,err:=s.classifyPack(disk,int32(j),tg,nil);ok4434(t,err)
        wantClass,_,err:=s.ma4438ClassifyStock(disk,int32(j),tg,nil,nil);ok4434(t,err)
        if wantClass!=got{t.Fatal("disk-backed fallback changed",j,wantClass,got)}
    }
    t.Logf("MA4440 exact genuine disk-tag locator fallback: %d packs",len(disk.packs))
}
'''
p=p.replace('\n\t"runtime"','').replace('\n\t"time"','')
t.write_text(p)

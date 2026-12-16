from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace('TestMA4450ParquetActualRetention','TestMA4454RepackAfterLateTraceSpans').replace('MA4450 fs=', 'MA4454 fs=')
a='pruned := storeSize4450(t, dir)'
assert s.count(a)==1
s=s.replace(a,a+'''
    for _,percent:=range []int{50,100}{
        res,e:=repackStore(dir,repackOptions{TargetBytes:8<<20,MaxLivePercent:percent,Compress:true})
        ok4450(t,e)
        after:=storeSize4450(t,dir)
        start()
        read(f.Current)
        proof,e:=s.Verify(true);ok4450(t,e)
        if !proof.OK(){t.Fatal("deep repack verify",percent,proof.Issues)}
        end()
        t.Logf("MA4454 repack threshold=%d bytes=%d/%d report=%+v",percent,after.logical,after.allocated,res)
    }
''')
p.write_text(s)

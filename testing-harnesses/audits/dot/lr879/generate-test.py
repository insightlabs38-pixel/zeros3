from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace('"crypto/sha256"','"crypto/sha256"\n"bytes"\n"encoding/binary"\n"hash/crc32"\n"compress/flate"\n"io"')
s=s.replace('func TestLR878LongArchiveCacheCensus','func TestLR879PhysicalLongCacheGate')
s=s.replace('var whole, wholePhysical int64','var whole, wholePhysical int64\n var candidates []lr873Entry')
a='size, blocks := int64(len(b)), st.Blocks*512'
assert s.count(a)==1
s=s.replace(a,a+'\n if size<=4096{candidates=append(candidates,lr873Entry{n,b})}')
a='''		t.Logf("LR878_RESULT family=%s threshold=%d selected=%d total_loose=%d loose_selected=%d logical_selected=%d packed_selected=%d settled=%d", label, limit, counts[j], wholePhysical, chunks[j], logical[j], packed, wholePhysical-chunks[j]+packed)
	}
}'''
assert s.count(a)==1
s=s.replace(a,a[:-2]+'''
    j:=2
    predicted:=(logical[j]+41*int64(counts[j])+16+4095)&^4095
    benefit:=chunks[j]-predicted
    eligible:=benefit>=128<<10&&benefit*4>=wholePhysical
    if eligible!=(label=="vue"){t.Fatal("unexpected gate class",label,wholePhysical,benefit)}
    if !eligible{
        t.Logf("LR879 family=%s selected=false blocks_before=%d blocks_after=%d predicted_saving=%d",label,wholePhysical,wholePhysical,benefit)
        return
    }
    out:=filepath.Join(t.TempDir(),"group")
    _,actual:=lr873Build(t,out,candidates)
    if actual!=predicted{t.Fatal("physical allocation did not match",actual,predicted)}
    t.Logf("LR879 family=%s selected=true count=%d blocks_before=%d blocks_after=%d actual_pack=%d",label,len(candidates),wholePhysical,wholePhysical-chunks[j]+actual,actual)
}
''')
c.write_text(s+b.read_text())

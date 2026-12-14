from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:])
s=src.read_text()
a=s.index('func TestMA3163ReleaseAllocationAttribution')
s=s[a:].replace('TestMA3163ReleaseAllocationAttribution','TestMA3176PackReadAttribution')
a=s.index('\tif runtime.MemProfileRate')
b=s.index('\troot :=',a)
s=s[:a]+s[b:]
a=s.index('\tfor j := -1;')
s=s[:a]+'''    type tap struct{
        sha [32]byte
        pack int32
        off int64
        stored,logical uint32
        codec byte
    }
    for arm:=0;arm<2;arm++{
        var mu sync.Mutex
        events:=make([]tap,0,1024)
        l.s.packTrace=&packTrace{OnRecord:func(sum *[32]byte,pack int32,off int64,stored,logical uint32,codec byte,_ int64,_ int64){
            mu.Lock()
            events=append(events,tap{*sum,pack,off,stored,logical,codec})
            mu.Unlock()
        }}
        b,e:=l.s.manifestBytes(man);mustOK(t,e)
        if !bytes.Equal(b,want){t.Fatal("trace changed bytes")}
        l.s.packTrace=nil
        type totals struct{ count, stored, logical, physical int64 }
        by:=map[byte]totals{}
        locs:=map[tap]bool{}
        unique:=map[[32]byte]bool{}
        for i,x:=range events{
            z:=by[x.codec];z.count++;z.stored+=int64(x.stored);z.logical+=int64(x.logical)
            if !locs[x] {z.physical++;locs[x]=true}
            by[x.codec]=z;unique[x.sha]=true
            t.Logf("MA3176_TRACE arm=%d n=%d sha=%x pack=%d off=%d codec=%d stored=%d logical=%d",arm,i,x.sha,x.pack,x.off,x.codec,x.stored,x.logical)
        }
        for _,v:=range slices.Sorted(maps.Keys(by)){
            z:=by[v]
            t.Logf("MA3176_CODEC arm=%d codec=%d reads=%d stored=%d logical=%d distinct_records=%d",arm,v,z.count,z.stored,z.logical,z.physical)
        }
        if len(events)<100||len(unique)==0{t.Fatal("source profile is not exercised")}
        t.Logf("MA3176 exact packed footprint arm=%d bytes=%d calls=%d distinct_chunks=%d locations=%d",arm,len(b),len(events),len(unique),len(locs))
    }
}
'''
out.write_text('''package main
import("bytes";"compress/gzip";"crypto/sha256";"io";"maps";"os";"path/filepath";"slices";"sync";"testing")
'''+s)

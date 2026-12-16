"""Derive the load-identity probe from the already checked-in kind-8 sweep."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text().replace("4058","4096")
def put(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
put("wanted := 0","wanted, totalLoads, repeatLoads, nearLoads, multiSources := 0,0,0,0,0")
put("repSourceObserver = func(st repReadStats, _ repCodecTrace) {", """var closings int
                        repSourceObserver = func(st repReadStats, _ repCodecTrace) {
                            closings++""")
put("_, _, got, e := l.s.GetObjectRange(\"b\", key, byteRange{int64(q.at), int64(q.at + q.n - 1)})", """
                        ids:=map[[32]byte]bool{}
                        var prev [2][32]byte
                        var nn int
                        a:=closings
                        func(){
                            repFetchObserver=func(id [32]byte){
                                if ids[id]{repeatLoads++}
                                ids[id]=true
                                if nn>0&&id==prev[0]||nn>1&&id==prev[1]{nearLoads++}
                                prev[1],prev[0]=prev[0],id
                                nn++
                            }
                            defer func(){repFetchObserver=nil}()
                            _,_,got,e:=l.s.GetObjectRange("b",key,byteRange{int64(q.at),int64(q.at+q.n-1)})
                            mustOK(t,e)
                            if !bytes.Equal(got,raw[q.at:q.at+q.n]){t.Fatalf("trace range differs at %d",q.at)}
                        }()
                        totalLoads+=nn
                        if closings-a>1{multiSources++}
                        """)
put('''mustOK(t, e)
								if !bytes.Equal(got, raw[q.at:q.at+q.n]) {
									t.Fatalf("direct ranged replay differs at %d", q.at)
								}''','')
put('t.Logf("MA4096 ranges family=%s window=%d workload=%s requested=%d stored=%d logical=%d chunks=%d", family, width, group.name, wanted, stored.Load(), logical.Load(), chunks.Load())',
'''if int64(totalLoads)!=chunks.Load(){t.Fatal("fetch/close observer parity",totalLoads,chunks.Load())}
                        t.Logf("MA4096 loads family=%s window=%d workload=%s requests=%d requested=%d stored=%d loads=%d repeats=%d last2repeat=%d multisource=%d",
                            family,width,group.name,len(group.qs),wanted,stored.Load(),totalLoads,repeatLoads,nearLoads,multiSources)''')
a=s.index('\t\t\t\t\tsigned := gf2SignedReader')
b=s.index('\n\t\t\t\t\tt.Logf("MA4096 width',a)
s=s[:a]+s[b:]
Path(sys.argv[2]).write_text(s)

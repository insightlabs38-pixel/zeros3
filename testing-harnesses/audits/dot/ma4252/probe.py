from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4236","MA4252")
def once(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
once('[]int{16384, 65536}','[]int{65536}')
once('[]string{"dead", "quarter", "half", "cluster", "mostly", "all"}','[]string{"quarter","half","cluster","mostly","all"}')
for a in ('bits [3]', 'read [3]', 'errText [3]', 'hashes [3]', 'seen [3]','for arm := range 3','(arm + round) % 3'):
    once(a,a.replace("3","4"))
once("r.ma4236SavingOf}[v]","r.ma4236SavingOf,r.ma4252NoCompact}[v]")
once("elapsed := time.Since(now)","elapsed := time.Since(now)")
once("runtime.ReadMemStats(&y)","""runtime.ReadMemStats(&y)
    if v==3 && !slices.Equal(es,list[round]) {t.Fatal("read-only sampler modified its input")}
""")
once('if bits[0] != bits[1] ||', '''if bits[0]!=bits[3]||read[0]!=read[3]||errText[0]!=errText[3]||
    seen[0]!=seen[3]||hashes[0]!=hashes[3]||bits[0] != bits[1] ||''')
b.write_text(s)

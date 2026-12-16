#!/usr/bin/env python3
from pathlib import Path
import sys
engine, stock, seed, out, ref, test=map(Path,sys.argv[1:])
a=engine.read_text()
start=a.index("type rawSampler struct {")
assert start>=0
a=a[:start]+a[start:].replace("type rawSampler struct {","type rawSampler struct {\n ma4236Visit func([32]byte)",1)
b=stock.read_text().replace("ma4198IncumbentSaving","ma4236Stock")
needle="data, err := r.st.readPackedH(e.sha, loc, &r.handles)"
instr="if r.ma4236Visit!=nil {r.ma4236Visit(e.sha)}\n\t\t\t"
i=a.index("func (r *rawSampler) ma4198SavingOf(");j=a.index("func repackRawSampleCoordinates",i)
assert a[i:j].count(needle)==2 and b.count(needle)==1
out.write_text(a[:i]+a[i:j].replace(needle,instr+needle)+a[j:])
ref.write_text(b.replace(needle,instr+needle))
s=seed.read_text().replace("MA4220","MA4236").replace("ma4220SetCache","ma4236SetCache")
def put(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
put('[]int{512, 8192, 16384, 65536}', '[]int{16384,65536}')
put('[]string{"all", "half"}', '[]string{"dead","quarter","half","cluster","mostly","all"}')
put('if coverage == "all" || i%2 == 0 {','''if coverage=="all" || coverage=="quarter"&&i%4==0 || coverage=="half"&&i%2==0 ||
coverage=="cluster"&&i<n/2 || coverage=="mostly"&&i%4!=0 {''')
i=s.index("expectedFast :=");j=s.index("list :=",i)
s=s[:i]+'''want:=map[string]int{"dead":0,"quarter":n/4,"half":n/2,"cluster":n/2,"mostly":n*3/4,"all":n}[coverage]
                if u.Records!=n || u.LiveRecords!=want { t.Fatal("unexpected live metadata",u.LiveRecords,want) }
                if n==65536&&coverage=="dead" {continue}
'''+s[j:]
s=s.replace('range []int64{1024, math.MaxInt64}', 'range []int64{0,1024,math.MaxInt64}')
s=s.replace('var bits [2]', 'var bits [3]').replace('var read [2]','var read [3]').replace('var errText [2]','var errText [3]')
put('for arm := range 2 {','''var hashes [3][rawSampleStrata][32]byte
            var seen [3]int
            for arm := range 3 {''')
put('(arm + round) % 2','(arm + round) % 3')
put('resident, pages := ma4236SetCache','''r.ma4236Visit=func(hash [32]byte) {
                if seen[v]>=len(hashes[v]) {t.Fatal("sampler exceeded strata")}
                hashes[v][seen[v]]=hash;seen[v]++
            }
            resident, pages := ma4236SetCache''')
put('f := r.ma4198IncumbentSaving\n\t\t\t\t\t\t\t\tif v == 1 {\n\t\t\t\t\t\t\t\t\tf = r.savingOf\n\t\t\t\t\t\t\t\t}', '''f:=[]func(packUsage,[]packEntry,int64)(float64,error){r.ma4236Stock,r.ma4198SavingOf,r.ma4236SavingOf}[v]''')
a="if bits[0] != bits[1] || read[0] != read[1] || errText[0] != errText[1] {"
put(a,'''if bits[0]!=bits[1] || bits[0]!=bits[2] || read[0]!=read[1] || read[0]!=read[2] ||
errText[0]!=errText[1] || errText[0]!=errText[2] || seen[0]!=seen[1] || seen[0]!=seen[2] ||
hashes[0]!=hashes[1] || hashes[0]!=hashes[2] {''')
test.write_text(s)

#!/usr/bin/env python3
from pathlib import Path
import sys
base,proven,out=map(Path,sys.argv[1:])
s=base.read_text()
p=proven.read_text()
a=p.index("func (r *rawSampler) ma4252NoCompact(")
b=p.index("\nfunc repackRawSampleCoordinates",a)
method=p[a:b]
start=method.index("\tconst stride = 128")
stop=method.index("\n\tvar seen ",start)
coord=method[start:stop]
coord=coord.replace("!r.live.has","!live.has").replace("&& r.live.has","&& live.has")
coord=coord.replace("return 0, nil","return 0,picks,true",1)
coord=coord.replace("var picks [rawSampleStrata]int","",1)
coord=coord.replace("sealedPackKey(u.tier, u.ID)","seed",1)
coord=coord.replace('return 0, fmt.Errorf("sample coordinate outside live records")',"return 0,picks,false",1)
func="""func rawMaskCoordinates(es []packEntry,live *liveSet,seed uint64)(int64,[rawSampleStrata]int,bool) {
    var picks [rawSampleStrata]int
    if len(es)>65536 {return 0,picks,false}
"""+coord+"\nreturn total,picks,true\n}\n"
payload=method[stop:]
hook="\t\t\tif r.ma4236Visit != nil {\n\t\t\t\tr.ma4236Visit(e.sha)\n\t\t\t}\n"
assert payload.count(hook)==1
payload=payload.replace(hook,"")
wrapper="""func (r *rawSampler) savingOfMask(u packUsage,es []packEntry,limit int64)(float64,error) {
    total,picks,ok:=rawMaskCoordinates(es,r.live,sealedPackKey(u.tier,u.ID))
    if !ok {return r.savingOfPrefix(u,es,limit)}
    if total==0 {return 0,nil}
"""+payload
orig="func (r *rawSampler) savingOf(u packUsage, es []packEntry, limit int64) (float64, error) {"
replacement=orig+"""
    if u.Records>=32768 && len(es)>=32768 && len(es)<=65536 && u.LiveRecords*4>=u.Records && u.CompressedRecs==0 {
        return r.savingOfMask(u,es,limit)
    }
    return r.savingOfPrefix(u,es,limit)
}
func (r *rawSampler) savingOfPrefix(u packUsage,es []packEntry,limit int64)(float64,error){
"""
assert s.count(orig)==1
where=s.index("// benefit is u's expected")
out.write_text(s[:where].replace(orig,replacement)+func+"\n"+wrapper+"\n"+s[where:])

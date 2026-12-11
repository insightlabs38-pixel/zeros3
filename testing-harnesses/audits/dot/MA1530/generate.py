from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def span(start,end,after=0):
 a=s.index(start,after)
 return s[a:s.index(end,a)].strip()
pack=span('type packInfo struct {','// recHdr is the record header size')
member=span('type offloadMember struct {','// remoteCohortKeys')
stock=span('func planRemoteObjects(', '// remoteBundleTrailer')
a=stock.index('func(a, b offloadMember) int {')
b=stock.index('\n\t})',a)
cond='''func(a,b offloadMember) int {
    if c:=cmp.Compare(a.cohort,b.cohort);c!=0{return c}
    if c:=a.mod.Compare(b.mod);c!=0{return c}
    return cmp.Compare(a.info.id,b.info.id)'''
short=stock[:a]+cond+stock[b:]
short=short.replace('func planRemoteObjects(', 'func planShort(')
slab=short[:short.index('\n\tvar groups')].replace('func planShort(', 'func planSlab(')+'''
    if len(cands)==0 {return nil}
    var groups [][]offloadMember
    slab:=make([]offloadMember,len(cands))
    lo,start,hi:=0,0,len(cands)
    var curBytes int64
    flush:=func(){
        if lo>start{groups=append(groups,slab[start:lo:lo])}
        start,curBytes=lo,0
    }
    for _,c:=range cands {
        if c.info.size>=opt.BundleBelow{
            hi--
            slab[hi]=c
            groups=append(groups,slab[hi:hi+1:hi+1])
            continue
        }
        if lo>start && (c.cohort != slab[start].cohort || curBytes+c.info.size > opt.BundleTarget || c.mod.Sub(slab[start].mod)>opt.BundleSpan){
            flush()
        }
        slab[lo]=c;lo++;curBytes+=c.info.size
    }
    flush()
    return groups
}
'''
p=Path(__file__).resolve().parent/'src'/'planner.go'
p.write_text('package planner\n\nimport ("cmp";"slices";"time")\n\ntype tier uint8\n'+pack+'\n\n'+member+'\n\ntype RemoteOffloadOptions struct{BundleBelow, BundleTarget int64; BundleSpan time.Duration}\n\n'+stock+'\n\n'+short+'\n\n'+slab)

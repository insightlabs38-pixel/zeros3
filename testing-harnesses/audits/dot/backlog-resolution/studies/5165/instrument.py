from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='c6317f4abacfed766782500b29789913bf1ebf07'
s=b.decode()
def edit(name,end,replacements,prefix=''):
 global s
 a=s.index('func (e *lzrcEncoder) '+name+'(');z=s.index(end,a);x=s[a:z]
 for old,new in replacements:
  assert x.count(old)==1,(name,old,x.count(old));x=x.replace(old,new)
 s=s[:a]+prefix+x+s[z:]
prefix='''// Work counters for isolated source reference only; never native production.
type lzrcWork5165T struct { Nodes, Reset, FindStep, FindCommon, FindMatched, RepCalls, RepCommon, RepMatched, RepRelax, MatchRelax, TailCalls, TailAccepted, SkipInsert uint64 }
var lzrcWork5165 *lzrcWork5165T
var lzrcBoundary5165 func(int,lzrcWork5165T)
'''
edit('find','\nfunc (e *lzrcEncoder) litPrice',[
 ('ms := e.matches[:0]','work := lzrcWork5165\n ms := e.matches[:0]'),
 ('for step := 0; best < limit; step++ {','for step := 0; best < limit; step++ {\n if work != nil {work.FindStep++}'),
 ('if n := lzrcCommon(w[j:], b, limit); n > best {','n := lzrcCommon(w[j:], b, limit)\n if work!=nil {work.FindCommon++; work.FindMatched+=uint64(n)}\n if n > best {')
],prefix)
edit('repLen','\n// tail',[
 ('if int(r) > i ||','work := lzrcWork5165\n if work!=nil {work.RepCalls++}\n if int(r) > i ||'),
 ('return lzrcCommon(e.win[i-int(r):], e.win[i:], limit)','n := lzrcCommon(e.win[i-int(r):], e.win[i:], limit)\n if work!=nil {work.RepCommon++; work.RepMatched+=uint64(n)}\n return n')
])
edit('tail','\n// parse',[
 ('w := e.win','work := lzrcWork5165\n if work!=nil {work.TailCalls++}\n w := e.win'),
 ('ps := uint32(j) & (lzrcPosStates - 1)','if work!=nil {work.TailAccepted++}\n ps := uint32(j) & (lzrcPosStates - 1)'),
 ('ready++\n\t\topts[ready].price','ready++\n if work!=nil {work.Reset++}\n\t\topts[ready].price')
])
edit('parse','\n// account',[
 ('opts := e.opts','work := lzrcWork5165\n opts := e.opts'),
 ('for k := 0; k < last; k++ {','for k := 0; k < last; k++ {\n if work!=nil {if lzrcBoundary5165!=nil{lzrcBoundary5165(pos-e.dict+k,*work)};work.Nodes++}'),
 ('ready++\n\t\t\topts[ready].price','ready++\n if work!=nil {work.Reset++}\n\t\t\topts[ready].price'),
 ('p := base + e.repLenPrices[ps][l]','if work!=nil {work.RepRelax++}\n p := base + e.repLenPrices[ps][l]'),
 ('p := dp[min(l-lzrcMinMatch, lzrcLenStates-1)] + lens[l]','if work!=nil{work.MatchRelax++}\n p := dp[min(l-lzrcMinMatch, lzrcLenStates-1)] + lens[l]'),
 ('e.insert(j)\n\t\t\t}','if work!=nil {work.SkipInsert++}\n e.insert(j)\n\t\t\t}'),
 ('return last','if work!=nil&&lzrcBoundary5165!=nil{lzrcBoundary5165(pos-e.dict+last,*work)}\n return last')
])
Path(sys.argv[2]).write_text(s)

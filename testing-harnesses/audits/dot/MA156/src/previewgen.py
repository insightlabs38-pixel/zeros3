#!/usr/bin/env python3
import sys
from pathlib import Path
z=Path(sys.argv[1]).read_text()
i=z.index('func selectNativeDict(')
j=z.index('\n// ',i)
s=z[i:j]
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('[]int{packDictMaxBytes, 64 << 10, 128 << 10, nativeDictMaxBytes}',
    '[]int{8 << 10, 16 << 10, packDictMaxBytes, 64 << 10, 128 << 10, nativeDictMaxBytes}')
sub('var best *packDict','var best *packDict\n\tnets := make([]int64,len(cands))')
sub('if net > bestNet {','nets[i] = net\n\t\tif net > bestNet {')
sub('return best','return rerankNativeDict156(batch, read, cands, nets, best)')
s+='''
// rerankNativeDict156 is an audit-only candidate. It invokes the real
// packed codec for six size-stratified records and protects the widest
// candidate against a misleading first-block prior. A read failure keeps
// the original estimate and does not affect verified final staging.
func rerankNativeDict156(batch []compactCandidate, read func([32]byte) ([]byte,error), cands []*packDict, nets []int64, fallback *packDict) *packDict {
	var top []int
	wide := 0
	for i,d := range cands {
		if d==nil { continue }
		top=append(top,i)
		if wide==0 || len(d.data)>len(cands[wide].data) { wide=i }
	}
	if len(top)==0 { return nil }
	slices.SortStableFunc(top,func(i,j int) int { return cmp.Compare(nets[j],nets[i]) })
	short := append([]int{0},top[:min(2,len(top))]...)
	if !slices.Contains(short,wide) { short=append(short,wide) }
	ix:=make([]int,len(batch))
	for i:=range ix{ix[i]=i}
	slices.SortStableFunc(ix,func(i,j int)int{return cmp.Compare(batch[i].size,batch[j].size)})
	var bodies [6][]byte
	var weights [6]int
	var floors [6]int
	k:=min(len(bodies),len(ix))
	base:=newPackCompressor()
	for i:=range k {
		l,r:=i*len(ix)/k,(i+1)*len(ix)/k
		v,err:=read(batch[ix[(l+r-1)/2]].sum)
		if err!=nil || len(v)==0 { return fallback }
		bodies[i],weights[i]=v,r-l
		p,_:=base.encodeIndependent(v); floors[i]=len(p)
	}
	var best *packDict
	var minPrice int64
	for j,i:=range short {
		d:=cands[i]
		c:=newPackCompressor()
		c.native,c.blockLog,c.blk=true,nativeBlockLog,d
		var n int64
		if d!=nil{n=int64(2*len(d.stream)+len(nativeDictCopyMagic)+2*packRecordBytes)}
		for k,b:=range bodies[:k]{
			l:=floors[k]
			if p,ok:=c.encodeNative(b);ok{l=min(l,len(p))}
			n+=int64(l)*int64(weights[k])
		}
		if j==0||n<minPrice { best,minPrice=d,n }
	}
	return best
}
'''
out=z[:i]+s+z[j:]
# Existing source currently imports cmp for other code; fail closed if not.
assert '\n\t"cmp"\n' in out
sys.stdout.write(out)

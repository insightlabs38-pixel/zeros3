from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type wholePlan struct {');b=s.index('\n// wholePrefetch tells',a)
f=s[a:b]
x='type wholePlan struct {'
assert f.count(x)==1
f=f.replace(x,x+'\n\tma2487Distinct int')
f=f.replace('nrefs := 0','nrefs, distinct := 0, 0')
f=f.replace('owner[c] = int32(j)','owner[c] = int32(j)\n\t\t\t\tdistinct++')
x='p := &wholePlan{seqM:'
assert f.count(x)==1
f=f.replace(x,'p := &wholePlan{ma2487Distinct:distinct,seqM:')
s=s[:a]+f+s[b:]
a=s.index('func (s *Store) runWhole(');b=s.index('\n// =============================================================================',a)
f=s[a:b]
sig=f.splitlines()[0]
prologue='''
	// Only share a hash when every physical read was already assigned
	// to one read identity in the original plan. All scheduled reads
	// and all use counts execute unchanged, including repeated reads.
	var lead []int32
	followers:=map[int][]int(nil)
	if ma2487Share && len(p.reads)==p.ma2487Distinct && len(p.seqM)>len(p.reads) {
		byDigest:=make(map[[32]byte]int32)
		for j,m:=range ms {
			if k,ok:=byDigest[m.want];ok{
				other:=ms[k]
				if m.total==other.total && slices.Equal(m.refs,other.refs){
					if lead==nil{
						lead=make([]int32,len(ms))
						for i:=range lead {lead[i]=int32(i)}
						followers=make(map[int][]int)
					}
					lead[j]=k
					followers[int(k)]=append(followers[int(k)],j)
					continue
				}
			}else{
				byDigest[m.want]=int32(j)
			}
		}
	}
	if lead!=nil{
		in:=report
		report=func(j int,kind,detail string){
			in(j,kind,detail)
			for _, k:=range followers[j]{in(k,kind,detail)}
		}
		var n uint64
		for _,v:=range followers{n+=uint64(len(v))}
		ma2487Aliased.Add(n)
	}
	ma2487Fresh.Add(uint64(len(p.reads)))
'''
f=f.replace(sig,sig+prologue,1)
for a0,b0 in [('feed(int(j), data[r], errs[r])','if lead==nil||lead[j]==int32(j){feed(int(j), data[r], errs[r])}'),
              ('chans[int(j)%workers] <- job{int32(j), data[r], errs[r]}','if lead==nil||lead[j]==int32(j){chans[int(j)%workers] <- job{int32(j), data[r], errs[r]}}')]:
 assert f.count(a0)==1
 f=f.replace(a0,b0)
p.write_text(s[:a]+'var ma2487Share bool\nvar ma2487Aliased,ma2487Fresh atomic.Uint64\n\n'+f+s[b:])

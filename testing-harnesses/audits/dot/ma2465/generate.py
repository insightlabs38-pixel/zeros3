from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func planWhole(');b=s.index('\ntype wholeFarEnt',a)
orig=s[a:b]
for x in ('nrefs := 0','} else if a, b := root(o), root(int32(j)); a != b {','\t// next use of the same chunk, for each reference'):
 assert orig.count(x)==1,x
f=orig.replace('nrefs := 0','nrefs := 0\n\trepeated := false')
old='''} else if a, b := root(o), root(int32(j)); a != b {
				parent[max(a, b)] = min(a, b)
			}'''
assert f.count(old)==1
f=f.replace(old,''' } else {
				repeated = true
				if a, b := root(o), root(int32(j)); a != b {
					parent[max(a, b)] = min(a, b)
				}
			}''')
p.write_text(s[:b]+f.replace('func planWhole(', 'func ma2465Once(',1).replace('\t// next use of the same chunk, for each reference','''	// With no second reference to any chunk there is no retention
	// decision to make. Reuse the already ordered list as fresh reads.
	if !repeated && len(seqC)>0 {
		p.reads=seqC
		p.seqR=p.seqR[:len(seqC)]
		p.uses=make([]int32,len(seqC))
		for i:=range seqC{p.seqR[i],p.uses[i]=int32(i),1}
		return p
	}
	// next use of the same chunk, for each reference''')+s[b:])

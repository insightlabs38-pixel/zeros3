from pathlib import Path
import sys
base,old,out=map(Path,sys.argv[1:])
s=base.read_text()
w=old.read_text()
a=w.index('// rankCoverageHybrid enumerates')
b=w.index('\nfunc (c *rsCand) weight',a)
helper=w[a:b]
assert helper.count('pl [][]int32')==1 and helper.count('for i, ps := range pl {')==1
helper=helper.replace('pl [][]int32','pl [][2]uint32').replace('for i, ps := range pl {','for i, bounds := range pl {\n\t\tps := x.nodes[bounds[0]:bounds[1]]')
i=s.index('\n\tvar out []rsCand',s.index('func (x *rsIndex) rank('))
j=s.index('\n\tslices.SortFunc(out,',i)
k=s.index('\nfunc (c *rsCand) weight',j)
body=s[i:j].splitlines()
assert body[1]=='\tvar out []rsCand'
m='\n\tvar out []rsCand\n\tif len(short) >= 5 && len(short) <= 48 && len(tf) >= 16 && len(tf) <= 4096 {\n\t\tout = x.rankCoverageHybrid(short, tf, lt, pl, size, share)\n\t} else {\n'
m+='\n'.join('\t'+l for l in body[2:])+'\n\t}'
out.write_text(s[:i]+m+s[j:k]+helper+s[k:])

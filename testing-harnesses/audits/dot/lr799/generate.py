from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func lr796Sparse(');b=s.index('\n}\n',a)+3
old=s[a:b]
v=old.replace('func lr796Sparse(', 'func lr799Flat(')
a=v.index('\twhere :=');b=v.index('\n\tpairs :=',a) if '\n\tpairs :=' in v[a:] else v.index('\n\tfor _, k := range a',a)
# A named return provides pairs. The original counts pairs before allocation.
v=v[:a]+'''	type span struct{lo,n,w int}
	where:=make(map[uint32]span,len(b))
	for _,k:=range b{p:=where[k];p.n++;where[k]=p}
	off:=0
	for k,p:=range where{p.lo=off;off+=p.n;where[k]=p}
'''+v[b:]
v=v.replace('pairs += len(where[k])','pairs += where[k].n')
start=v.index('\n\ttree :=')
v=v[:start]+'''
	flat:=make([]int,len(b))
	for j,k:=range b {p:=where[k];flat[p.lo+p.w]=j;p.w++;where[k]=p}
'''+v[start:]
v=v.replace('js := where[k]','span := where[k]\n\t\tjs := flat[span.lo:span.lo+span.n]')
assert 'len(where[k])' not in v and 'js := where[k]' not in v
c=v.replace('func lr799Flat(', 'func lr799Compact(')
c=c.replace('[]lr796Node','[]lr799SmallNode').replace('lr796Node{i, j, prev, value}', 'lr799SmallNode{int32(i), int32(j), int32(prev), value}')
c=c.replace('p = nodes[p].prev','p = int(nodes[p].prev)').replace('i < at.left','i < int(at.left)').replace('j < at.right','j < int(at.right)')
assert 'lr796Node{' not in c and 'i < at.left' not in c
Path(sys.argv[2]).write_text('package main\ntype lr799SmallNode struct{ left,right,prev int32; score int64 }\n'+v+'\n'+c)

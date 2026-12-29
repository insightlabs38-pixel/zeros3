import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();a=old.index('// postings returns the contents holding fingerprint h');b=old.index('\nfunc rsHolds',a);stockPost=old[a:b];post=stockPost[stockPost.index('func (x *rsIndex) postings('):]
span=post.replace('func (x *rsIndex) postings(h uint64) []int32','func (x *rsIndex) postingSpan(h uint64) rsPostingSpan',1).replace('return x.nodes[i:k]','return rsPostingSpan{uint32(i), uint32(k)}',1)
newpost='''// rsPostingSpan is a range into the immutable 32-bit posting directory.
type rsPostingSpan struct { lo, hi uint32 }

// postingSpan returns the bounds of the contents holding fingerprint h.
'''+span+'''
// postings returns the contents holding fingerprint h, ascending.
func (x *rsIndex) postings(h uint64) []int32 {
 p := x.postingSpan(h)
 return x.nodes[p.lo:p.hi]
}
'''
# Format just this changed declaration block.
newpost=subprocess.check_output(['gofmt'],input=('package main\n\n'+newpost).encode()).decode().split('package main\n\n',1)[1]
s=old[:a]+newpost+old[b:];a=s.index('func (x *rsIndex) rank(');b=s.index('\nfunc (c *rsCand) weight',a);stock=s[a:b];f=stock
needle='pl := make([][]int32, len(tf))';assert f.count(needle)==1;f=f.replace(needle,'pl := make([]rsPostingSpan, len(tf))')
needle='ps := x.postings(f.h)\n\t\tpl[i] = ps';assert f.count(needle)==1;f=f.replace(needle,'span := x.postingSpan(f.h)\n\t\tpl[i] = span\n\t\tps := x.nodes[span.lo:span.hi]')
needle='for i, ps := range pl {';assert f.count(needle)==1;f=f.replace(needle,'for i, span := range pl {\n\t\tps := x.nodes[span.lo:span.hi]')
s=s[:a]+f+s[b:];p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
p.joinpath('stock_oracle_test.go').write_text('package main\n\nimport ("cmp";"slices")\n\n'+post.replace('func (x *rsIndex) postings(','func (x *rsIndex) postingsStock3859(',1)+'\n'+stock.replace('func (x *rsIndex) rank(','func (x *rsIndex) rankStock3859(',1).replace('x.postings(f.h)','x.postingsStock3859(f.h)')+'\n')

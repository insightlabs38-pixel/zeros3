import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func protEncodePack(');b=old.index('\nfunc ',a+1);f=old[a:b]
x='''start := int(binary.BigEndian.Uint64(raw[:8]) % uint64(max(1, n)))
		for j := range g.k + g.m {'''
y='''start := int(binary.BigEndian.Uint64(raw[:8]) % uint64(max(1, n)))
        // New complete sets use independent per-pack domain ranking instead
        // of correlated contiguous rotations. Group-load tie-breaking and
        // existing partial-set placement stay exactly as before.
        var ranked []int
        if len(have)==0 && n>0 {
            type rankedPlace struct{ index int; score [32]byte }
            ranks:=make([]rankedPlace,n)
            for j:=range n {
                var key [36]byte;copy(key[:32],raw[:]);binary.BigEndian.PutUint32(key[32:],uint32(j))
                ranks[j]=rankedPlace{j+1,sha256.Sum256(key[:])}
            }
            slices.SortFunc(ranks,func(a,b rankedPlace)int{if c:=bytes.Compare(a.score[:],b.score[:]);c!=0{return c};return cmp.Compare(a.index,b.index)})
            ranked=make([]int,n);for i,x:=range ranks{ranked[i]=x.index}
        }
		for j := range g.k + g.m {'''
assert f.count(x)==1;f=f.replace(x,y)
x='''if c := 1 + (start+j+t)%n; !busy[c] && (at < 0 || loads[p.all[c].group] < loads[p.all[at].group]) {
					at = c
				}'''
y='''c:=1+(start+j+t)%n
                if len(ranked)!=0{c=ranked[t]}
                if !busy[c]&&(at<0||loads[p.all[c].group]<loads[p.all[at].group]){at=c}'''
assert f.count(x)==1;f=f.replace(x,y)
s=old[:a]+f+old[b:]
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
# Exact old encoder used as independent oracle; same test package imports as existing private reference.
header='package main\nimport("errors";"os";"path/filepath";"fmt";"encoding/binary";"slices")\n'
oracle=old[a:b];marker='\n// ---- reading sets ';assert oracle.count(marker)==1;oracle=oracle[:oracle.index(marker)].rstrip();assert oracle.endswith('}')
p.joinpath('stock_oracle_test.go').write_text(header+oracle.replace('func protEncodePack(','func protEncodePackStock3803(',1)+'\n')

from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
start=s.index('func (g *rgGraph) partition()')
a=s.index('	byRoot := map[int32][]int32{}',start)
b=s.index('\n}\n\n// markSurvivors',a)
assert 'roots := slices.Sorted(maps.Keys(byRoot))' in s[a:b]
p.write_text(s[:a]+'''    // Union always links a larger representative to a smaller one. The
    // minimum ordinal is the first member of each component we encounter.
    g.partOf = make([]int32,n)
    g.parts = nil
    var counts []int
    for i := range g.nodes {
        r := find(int32(i))
        if r==int32(i){
            g.partOf[i]=int32(len(counts))
            counts=append(counts,0)
        } else {
            g.partOf[i]=g.partOf[r]
        }
        counts[g.partOf[i]]++
    }
    if len(counts)==0 {return}
    members:=make([]int32,n)
    g.parts=make([][]int32,len(counts))
    off:=0
    for k,nc:=range counts {
        g.parts[k]=members[off:off:off+nc]
        off+=nc
    }
    for i,k:=range g.partOf {g.parts[k]=append(g.parts[k],int32(i))}
'''+s[b:])

from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (g *rgGraph) partition()');j=s.index('// markSurvivors',i)
a=s[i:j];old='\tbyRoot := map[int32][]int32{}\n'
assert a.count(old)==1
insert='''    // Merges link the larger representative under the smaller one. The
    // representative is always the earliest ordinal in its component.
    if ma2400PartitionMode != 0 {
        g.partOf = make([]int32, n)
        g.parts = nil
        if ma2400PartitionMode == 1 {
            for i := range g.nodes {
                r := find(int32(i))
                if r == int32(i) {
                    g.partOf[i] = int32(len(g.parts))
                    g.parts = append(g.parts, nil)
                } else {
                    g.partOf[i] = g.partOf[r]
                }
                k := g.partOf[i]
                g.parts[k] = append(g.parts[k], int32(i))
            }
            return
        }
        var counts []int
        for i := range g.nodes {
            r := find(int32(i))
            if r == int32(i) {
                g.partOf[i] = int32(len(counts))
                counts=append(counts,0)
            } else {
                g.partOf[i] = g.partOf[r]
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
        return
    }
'''
s=s[:i]+'var ma2400PartitionMode int\n\n'+a.replace(old,insert+old)+s[j:]
p.write_text(s)

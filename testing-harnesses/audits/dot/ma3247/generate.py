from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
p=s.index("func (s *Store) reachabilityScanOpts(")
q=s.index("func (r *reachabilityResult) materializeChunkMaps",p)
def swap(x,y):
    global s
    t=s[p:q]
    assert t.count(x)==1,x
    s=s[:p]+t.replace(x,y)+s[q:]
swap("\tmergeSteps := func(lo, hi int) {","\tvar uploadSortScratch []int\n\tmergeSteps := func(lo, hi int) {")
swap("\t\t\t\tfor _, pn := range slices.Sorted(maps.Keys(up.parts)) {",'''                var partIDs []int
                if ma3247Scratch.Load() && len(up.parts)<=1024 {
                    uploadSortScratch=slices.Grow(uploadSortScratch[:0],len(up.parts))
                    for n:=range up.parts {uploadSortScratch=append(uploadSortScratch,n)}
                    slices.Sort(uploadSortScratch)
                    partIDs=uploadSortScratch
                } else {
                    partIDs=slices.Sorted(maps.Keys(up.parts))
                }
                for _, pn := range partIDs {''')
b.write_text(s[:p]+"var ma3247Scratch atomic.Bool\n\n"+s[p:])

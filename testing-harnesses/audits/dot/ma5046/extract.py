#!/usr/bin/env python3
import sys
from pathlib import Path
base,out=map(Path,sys.argv[1:])
b=base.read_text()
def extract(start):
    a=b.index(start)
    return b[a:b.index("\n}\n",a)+3]
def one(s,old,new):
    assert s.count(old)==1,old
    return s.replace(old,new)
stock=extract("func (s *Store) maintFitSpace(")
cached=one(stock,"maintFitSpace(","fitSpaceCached(")
cached=one(cached,"staged := map[tier]int64{}","staged := map[tier]int64{}\n\tvar paths [numTiers]string")
cached=one(cached,"if err := s.space.spare(tierPackDir(s.root, u.tier), need, 4); err != nil {","""dir := tierPackDirCached(s.root, u.tier, &paths)
			if err := s.space.spare(dir, need, 4); err != nil {""")
direct=one(cached,"fitSpaceCached(","fitSpaceKnownTiers(")
direct=one(direct,"staged := map[tier]int64{}","""var staged [numTiers]int64
	var other map[tier]int64""")
direct=one(direct,"need := staged[u.tier] +","""var prev int64
			if u.tier < numTiers {
				prev = staged[u.tier]
			} else {
				prev = other[u.tier]
			}
			need := prev +""")
direct=one(direct,"staged[u.tier] = need","""if u.tier < numTiers {
				staged[u.tier] = need
			} else {
				if other == nil { other = make(map[tier]int64) }
				other[u.tier] = need
			}""")
tier_start=b.index("type tier uint8")
tier_end=b.index("const (\n\ttierMarkerName",tier_start)
out.write_text('''package ma5046
import ("fmt";"path/filepath";"sync";"sync/atomic";"syscall")
type Store struct { root string; space spaceGate }
type spaceGate struct {
 mu sync.Mutex
 floor int64
 inflight atomic.Int64
 statfs func(string)(int64,int64,error)
}
type packUsage struct { tier tier; Size, LiveBytes, overhead int64; LiveRecords,Records int; id int }
type MaintReport struct { PacksDeferred,SpaceDeferred int; DeferredSourceBytes,RewriteSourceBytes int64 }
const (
'''+"\n".join(next(line for line in b.splitlines() if line.lstrip().startswith(name+" ")) for name in ("packRecordBytes","packHeaderSize","packFooterSize","packRecordHeaderSize","packIndexEntrySize"))+'''
)
func tierPackDirCached(root string,t tier,paths *[numTiers]string) string {
 if t>=numTiers {return tierPackDir(root,t)}
 if paths[t]=="" {paths[t]=tierPackDir(root,t)}
 return paths[t]
}
'''+b[tier_start:tier_end]+next(l for l in b.splitlines() if l.startswith("func (u packUsage) fullyDead()"))+"\n"+"\n"+next(l for l in b.splitlines() if l.startswith("func (t tier) String()"))+"\n"+
extract("func tierRoot(")+next(l for l in b.splitlines() if l.startswith("func tierPackDir("))+"\n"+
"\n".join(extract(x) for x in ("func statfsSpace(",
"func spaceFloorAuto(","func (g *spaceGate) stat(","func (g *spaceGate) spare("))+"\n"+
stock+"\n"+cached+"\n"+direct)

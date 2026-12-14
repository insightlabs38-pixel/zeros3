import sys
from pathlib import Path
owner=Path(sys.argv[1]).read_text()
a=owner.index('func (s *Store) repairScrubReport(')
b=owner.index('\n}\n',a)+3
f=owner[a:b]
old=f[f.index('\tbyPack :='):f.index('\trequested :=')]
assert old.count('p.scrubID()')==1
f=f.replace(old,'',1)
needle='\tcache := map[[32]byte][]byte{}'
assert f.count(needle)==1
f=f.replace(needle,'\tbyPack := ma3132BindScrubTargets(files, requested)\n'+needle,1)
helper='''
func ma3132BindScrubTargets(files []packInventoryFile, requested map[string]map[int]packScrubIssue) map[string]packInventoryFile {
    type target struct{ tier, digest string }
    wanted := make(map[target]string, len(requested))
    for id, records := range requested {
        if len(records) == 0 { continue }
        tier, digest, found := strings.Cut(id, "/")
        if found { wanted[target{tier,digest}] = id }
    }
    matched := make(map[string]packInventoryFile, len(wanted))
    if len(wanted)==0 { return matched }
    for _, p := range files {
        digest := strings.TrimSuffix(p.name, packFileSuffix)
        if id, ok := wanted[target{p.t.String(),digest}]; ok { matched[id] = p }
    }
    return matched
}

'''
Path(sys.argv[2]).write_text(owner[:a]+helper+f+owner[b:])

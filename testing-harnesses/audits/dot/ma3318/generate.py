from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (s *Store) planHistoryRemoval(")
j=s.index("\n// histPending",i)
t=s[i:j]
old='''kept := make([]*historyVersionEntry, 0, len(old))
\t\tvar gone [][32]byte
\t\tfor _, h := range old {
\t\t\tif drop[h.versionID] {
\t\t\t\tremoved++
\t\t\t\tgone = append(gone, h.manifestSHA256)
\t\t\t\tcontinue
\t\t\t}
\t\t\tkept = append(kept, h)
\t\t}'''
assert t.count(old)==1
t=t.replace(old,'''lazy:=ma3318Lazy.Load()
        var kept []*historyVersionEntry
        if !lazy{kept=make([]*historyVersionEntry,0,len(old))}
        var gone [][32]byte
        found:=false
        for j,h:=range old{
            if drop[h.versionID] {
                if lazy&&!found{
                    capHint:=len(old)
                    if ma3318Lower.Load(){capHint=max(j,len(old)-len(drop))}
                    kept=make([]*historyVersionEntry,0,capHint)
                    kept=append(kept,old[:j]...)
                }
                found=true
                removed++
                gone=append(gone,h.manifestSHA256)
                continue
            }
            if !lazy||found{kept=append(kept,h)}
        }
        if lazy&&!found{continue}''')
b.write_text(s[:i]+t+s[j:]+"\nvar ma3318Lazy,ma3318Lower atomic.Bool\n")

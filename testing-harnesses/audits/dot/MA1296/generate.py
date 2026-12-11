from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
a=s.index('func (s *Store) planHistoryRemoval(')
b=s.index('// histPending',a)
g=s[a:b]
i=g.index('type change struct')
j=g.index('var changes []change',i)
struct=g[i:j].replace('type change struct','type ma1296Change struct')
g=g[:i]+g[j:]
g=g.replace('planHistoryRemoval(p journalPruneHistoryPayload) (apply func(), removed int, err error)',
            'ma1296Stock(p journalPruneHistoryPayload) (plan []ma1296Change, removed int, err error)')
g=g.replace('[]change','[]ma1296Change').replace('change{ck, kept, gone}','ma1296Change{ck, kept, gone}')
i=g.index('return func()')
g=g[:i]+'return changes,removed,nil\n}\n'
c=g.replace('ma1296Stock(p journalPruneHistoryPayload)','ma1296Candidate(p journalPruneHistoryPayload,mode int)')
a='''drop := make(map[string]bool, len(e.VersionIDs))
		for _, id := range e.VersionIDs {
			drop[id] = true
		}'''
assert c.count(a)==1
c=c.replace(a,'''var drop map[string]bool
    if len(e.VersionIDs)>4 {
      drop=make(map[string]bool,len(e.VersionIDs))
      for _,id:=range e.VersionIDs{drop[id]=true}
    }''')
a='''kept := make([]*historyVersionEntry, 0, len(old))
		var gone [][32]byte
		for _, h := range old {
			if drop[h.versionID] {
				removed++
				gone = append(gone, h.manifestSHA256)
				continue
			}
			kept = append(kept, h)
		}
		if len(kept) != len(old) {'''
assert c.count(a)==1
c=c.replace(a,'''var kept []*historyVersionEntry
    var gone [][32]byte
    for i,h:=range old{
      remove := false
      if drop!=nil{remove=drop[h.versionID]}else{remove=slices.Contains(e.VersionIDs,h.versionID)}
      if remove {
        if kept==nil{kept=make([]*historyVersionEntry,0,len(old));kept=append(kept,old[:i]...)}
        removed++
        gone=append(gone,h.manifestSHA256)
      }else if kept!=nil{kept=append(kept,h)}
    }
    if kept!=nil{''')
a='''c := &changes[i]
		live := map[[32]byte]bool{}'''
assert c.count(a)==1
c=c.replace(a,'''c := &changes[i]
    if mode==2 && len(c.kept)<=4 {
      current,e:=s.objFindCK(c.ck)
      if e!=nil{c.gone=[][32]byte{{}};continue}
      gone:=c.gone[:0]
      for _,sha:=range c.gone{
        pinned:=current!=nil && current.manifestSHA256==sha
        for _,h:=range c.kept{if h.manifestSHA256==sha{pinned=true;break}}
        if !pinned||sha==([32]byte{}){gone=append(gone,sha)}
      }
      c.gone=gone
      continue
    }
    live := map[[32]byte]bool{}''')
p.joinpath('src/ma1296_test.go').write_text(p.joinpath('fixture.go.txt').read_text().replace('// INSERT PLANNERS',struct+'\n'+g+'\n'+c))

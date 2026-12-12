import sys
from pathlib import Path
p=Path(sys.argv[1]); s=p.read_text()
start=s.index("func (s *Store) remoteRecall(ids")
mid=s.index("\tif !apply {",start)
old=s[start:mid]
new="""func (s *Store) remoteRecall(ids []string, apply bool) (RemoteRecallReport, error) {
	rep := RemoteRecallReport{DryRun: !apply}
	var todo []packInfo
	packs := s.packSnap().packs
	chosen := recallIDs(ids, len(packs))
	for _, p := range packs {
		if remoteBodyAt(p.path) == nil || !chosen.contains(p.id) {
			continue
		}
		rep.Packs++
		rep.Bytes += p.size
		if apply {
			todo = append(todo, p)
		}
	}
"""
assert "slices.Contains(ids, p.id)" in old
helper="""// recallSelection keeps the low overhead of a slice for short filters.
type recallSelection struct {
	ids []string
	set map[string]struct{}
}

func recallIDs(ids []string, packs int) recallSelection {
	r := recallSelection{ids: ids}
	if len(ids) > 32 && packs > 32 {
		r.set = make(map[string]struct{}, len(ids))
		for _, id := range ids {
			r.set[id] = struct{}{}
		}
	}
	return r
}

func (r recallSelection) contains(id string) bool {
	if r.set != nil {
		_, ok := r.set[id]
		return ok
	}
	return len(r.ids) == 0 || slices.Contains(r.ids, id)
}

"""
comment=s.rindex("// remoteRecall brings",0,start)
p.write_text(s[:comment]+helper+s[comment:start]+new+s[mid:])

from pathlib import Path
r=Path(__file__).resolve().parent
g=r.parent/'ma1534'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go'
s=p.read_text()
a=s.index('// remoteCohort names')
s=s[:a]+'''var ma1546Compact bool
var ma1546Observe func([][]offloadMember, []packUsage)

type ma1546RootSet struct {
	one string
	more map[string]struct{}
}

func ma1546Add(owners map[int32]ma1546RootSet, pack int32, root string) {
	set := owners[pack]
	if set.more != nil {
		if len(set.more) <= remoteCohortKeys {
			set.more[root] = struct{}{}
		}
		return
	}
	if set.one == root {
		return
	}
	if set.one == "" {
		owners[pack] = ma1546RootSet{one: root}
		return
	}
	set.more = map[string]struct{}{set.one: {}, root: {}}
	set.one = ""
	owners[pack] = set
}

func (set ma1546RootSet) cohort(ignore bool) string {
	if set.one == "" || set.more != nil || ignore {
		return remoteCohort(set.more,ignore)
	}
	h := sha256.New()
	h.Write([]byte(set.one))
	h.Write([]byte{0xff})
	var sum [32]byte
	return hex.EncodeToString(h.Sum(sum[:0]))
}

'''+s[a:]
a=s.index('func (s *Store) remoteOffload(')
b=s.index('// errOffloadShared',a)
t=s[a:b]
t=t.replace('owners := map[int32]map[string]struct{}{}','owners := map[int32]map[string]struct{}{}\n\tcompact := map[int32]ma1546RootSet{}')
t=t.replace('set := owners[loc.pack]','if ma1546Compact {\n\t\t\t\tma1546Add(compact,loc.pack,root)\n\t\t\t\treturn\n\t\t\t}\n\t\t\tset := owners[loc.pack]')
t=t.replace('for _, u := range s.packUsagesLive(rr.liveSet()) {','usage := s.packUsagesLive(rr.liveSet())\n\tfor _, u := range usage {')
x='cands = append(cands, offloadMember{info: p, mod: fi.ModTime(), cohort: remoteCohort(owners[int32(i)], opt.ignoreCohorts)})'
assert t.count(x)==1
t=t.replace(x,'''var cohort string
		if ma1546Compact {
			cohort = compact[int32(i)].cohort(opt.ignoreCohorts)
		} else {
			cohort = remoteCohort(owners[int32(i)], opt.ignoreCohorts)
		}
		cands = append(cands, offloadMember{info: p, mod: fi.ModTime(), cohort: cohort})''')
x='if !opt.Apply || len(groups) == 0 {'
assert t.count(x)==1
t=t.replace(x,'if ma1546Observe != nil { ma1546Observe(groups,usage) }\n\t'+x)
p.write_text(s[:a]+t+s[b:])

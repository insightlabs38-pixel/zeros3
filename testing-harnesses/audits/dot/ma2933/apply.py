from pathlib import Path
import sys
src = Path(sys.argv[1]).read_text()
def swap(old, new):
    global src
    assert src.count(old) == 1, old[:100]
    src = src.replace(old, new, 1)
swap("func (s *Store) carryLivePacksOnce(", "var ma2933Src, ma2933Class atomic.Bool\n\nfunc (s *Store) carryLivePacksOnce(")
s = src.index("\tdoomed = append([]packUsage(nil), doomed...)", src.index("func (s *Store) carryLivePacksOnce("))
e = src.index("\n\tskip := map[int32]bool{}",s)
old = src[s:e]
cold = "enc.Compress && len(enc.Prefix) == 0 && coldCarryEnabled && !enc.verifiedRaw && (nativeColdRecords || plainCarryEnabled && !enc.recode)"
swap(old, '''
	group := ma2933Src.Load()
	carryCold := ''' + cold + '''
	var byIdx map[int32][]packEntry
	type source struct {
		use packUsage
		entries []packEntry
		path string
		lead [32]byte
	}
	var sources []source
	if !group {
''' + old.replace("\tbyIdx := make(", "\tbyIdx = make(") + '''
	} else {
		sources = make([]source, len(doomed))
		st := s.packSnap()
		for i, u := range doomed {
			path := st.packs[u.idx].path
			info, entries, err := loadPackFile(path)
			if err != nil || info.id != u.ID {
				return nil, fmt.Errorf("pack %s changed or is unreadable (%v); nothing was removed", u.ID, err)
			}
			sources[i] = source{u, entries, path, packLead(entries, func(sum [32]byte) bool { return live.has(sum) && !live.hasManifest(sum) })}
		}
		slices.SortFunc(sources, func(a, b source) int {
			return cmp.Or(cmp.Compare(a.use.tier, b.use.tier), bytes.Compare(a.lead[:], b.lead[:]), cmp.Compare(a.use.idx, b.use.idx))
		})
		doomed = make([]packUsage, len(sources))
		if carryCold {
			byIdx = make(map[int32][]packEntry, len(sources))
		}
		for i, f := range sources {
			doomed[i] = f.use
			if carryCold { byIdx[f.use.idx] = f.entries }
		}
	}
''')
swap("""	for _, u := range doomed {
		path := s.packSnap().packs[u.idx].path
		entries := byIdx[u.idx]
		if packByFirst != nil""", """	for i, u := range doomed {
		var path string
		var entries []packEntry
		if group {
			path, entries = sources[i].path, sources[i].entries
		} else {
			path, entries = s.packSnap().packs[u.idx].path, byIdx[u.idx]
		}
		if packByFirst != nil""")
swap("\tif "+cold+" {", "\tif carryCold {")
full, src = src, src[src.index('func packUsagesForState('):src.index('// ---- incremental pack usage')]
swap("""	hasManifests := live.anyManifests()
	for sum, loc := range st.primaries()""", """	hasManifests := live.anyManifests()
	useClass := ma2933Class.Load() && live.g == nil
	for sum, loc := range st.primaries()""")
swap("""		if live.has(*sum) {
			us[loc.pack].LiveRecords++""", """		var kept, man bool
		if useClass {
			man = hasManifests && live.manifests.has(*sum)
			kept = man || live.chunks.has(*sum)
		} else {
			kept = live.has(*sum)
			man = kept && hasManifests && live.hasManifest(*sum)
		}
		if kept {
			us[loc.pack].LiveRecords++""")
swap("if hasManifests && live.hasManifest(*sum) {\n\t\t\t\tus[loc.pack].LiveManifestRecords++", "if man {\n\t\t\t\tus[loc.pack].LiveManifestRecords++")
left, right = full.index('func packUsagesForState('), full.index('// ---- incremental pack usage')
Path(sys.argv[2]).write_text(full[:left] + src + full[right:])

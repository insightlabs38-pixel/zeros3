from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) bind(files')
b=s.index('// build derives runs',a)
base=s[a:b]
candidate=base.replace(') bind(files',') ma2854Bind(files')
i=candidate.index('\ttype acct struct')
j=candidate.index('\tvar uncovered',i)
candidate=candidate[:i]+'''	type acct struct {
		rows, want int
		to uint32
		seen, ok bool
	}
	accts := make([]acct, len(files))
	for _, r := range runs {
		for k := range r.packs {
			p := &r.packs[k]
			key := locPackKey{p.info.tier, p.info.id}
			fi, present := byKey[key]
			if !present {continue}
			a := &accts[fi]
			if !a.seen {
				a.seen = true
				a.to = locRunDropped
				a.want = locIndexedRecords(&p.info)
				v, size, err := rs.identity(key.t, key.id, files[fi].path)
				a.ok = err == nil && size == p.info.size && v.indexCRC == p.indexCRC && int(v.count) == p.info.records
			}
			a.rows += p.rows
			if a.want != locIndexedRecords(&p.info) {
				a.ok = false
			}
		}
	}
	st := &packState{}
	for _, r := range runs {
		lv := &locRunLevel{run: r, bind: make([]uint32, len(r.packs)), paths: make([]string, len(r.packs)), damage: rs.onDamage}
		for k := range r.packs {
			p := &r.packs[k]
			key := locPackKey{p.info.tier, p.info.id}
			fi, present := byKey[key]
			if !present || !accts[fi].ok || accts[fi].rows != accts[fi].want {
				lv.bind[k] = locRunDropped
				lv.dropped += p.rows
				continue
			}
			a := &accts[fi]
			if a.to == locRunDropped {
				if len(st.packs) >= packIdxMask {
					return nil, nil, errors.New("pack locator is full: too many packs")
				}
				a.to = uint32(len(st.packs))
				info := p.info
				info.path = files[fi].path
				st.packs = append(st.packs, info)
			}
			lv.bind[k] = a.to
			lv.paths[k] = st.packs[a.to].path
		}
		if lv.dropped < r.count {
			st.levels = append(st.levels, &locIndex{run: lv})
		}
	}
'''+candidate[j:]
candidate=candidate.replace('if _, ok := num[locPackKey{f.t, strings.TrimSuffix(f.name, packFileSuffix)}]; !ok {','a := &accts[byKey[locPackKey{f.t, strings.TrimSuffix(f.name, packFileSuffix)}]]\n\t\tif !a.ok || a.rows != a.want || a.to == locRunDropped {')
Path(sys.argv[2]).write_text(s[:b]+candidate+s[b:])

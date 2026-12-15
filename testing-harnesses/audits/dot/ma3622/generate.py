from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3620/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) PlanHistoryPrune(')
j=s.index('// buildPruneFrames',i)
v=s[i:j]
k=v.index('\tkeys := slices.Sorted(maps.Keys(snap))')
l=v.index('\treturn res, nil\n}',k)
old=v[k:l]
assert old.count('selected[i] = selectPruneVersions(snap[key], opt.KeepLast, cutoff)')==1
old=old.replace('selected := make([][]*historyVersionEntry, len(keys))','''reuse:=ma3622ReuseOwnedHeaders
	var selected [][]*historyVersionEntry
	if !reuse { selected=make([][]*historyVersionEntry,len(keys)) }''',1)
old=old.replace('selected[i] = selectPruneVersions(snap[key], opt.KeepLast, cutoff)\n\t\ttotal += len(selected[i])','''rows:=snap[key]
		res.KeysMatched++
		res.HistoricalExamined+=len(rows)
		pick:=selectPruneVersions(rows,keepLast,cutoff)
		if reuse {snap[key]=pick} else {selected[i]=pick}
		total+=len(pick)''',1)
old=old.replace('entries := snap[key]\n\t\tres.KeysMatched++\n\t\tres.HistoricalExamined += len(entries)\n\t\tfor _, e := range selected[i]', '''var pick []*historyVersionEntry
		if reuse {pick=snap[key]} else {pick=selected[i]}
		for _, e := range pick''',1)
old=old.replace('Bucket: opt.Bucket, Key: key','Bucket: res.Bucket, Key: key')
assert 'opt.' not in old
basic=v[:k]+'''	return ma3622CollectOwnedHistory(snap, opt.KeepLast, cutoff, res), nil
}

var ma3622ReuseOwnedHeaders bool

// snap is request-private. The slice elements it references remain immutable.
func ma3622CollectOwnedHistory(snap map[string][]*historyVersionEntry,keepLast *int,cutoff *time.Time,res HistoryPruneResult)HistoryPruneResult{
'''+old+'\treturn res\n}\n\n'
b.write_text(s[:i]+basic+s[j:])

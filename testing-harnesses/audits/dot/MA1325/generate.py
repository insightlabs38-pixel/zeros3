from pathlib import Path
p=Path(__file__).resolve().parent
base=p.parent/'ma1298/src'
s=(base/'zeros3.go').read_text()
def swap(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
swap('func selectPruneVersions(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {',
'''func selectPruneVersions(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {
    ordered := historyPrunePrefix(entries,keepLast)
    if cutoff==nil {return append([]*historyVersionEntry(nil),ordered...)}
    var selected []*historyVersionEntry
    for _,e:=range ordered {
        if e.archivedAt.Before(*cutoff){selected=append(selected,e)}
    }
    return selected
}

// historyPrunePrefix may borrow the immutable history snapshot. The
// order is the original ascending journal sequence order, falling back to
// the prior sort for views with tied or unordered sequences.
func historyPrunePrefix(entries []*historyVersionEntry, keepLast *int) []*historyVersionEntry {''')
i=s.index('func historyPrunePrefix(')
a=s.index('\tif cutoff == nil {\n',i)
b=s.index('\n}\n',a)
s=s[:a]+'\treturn sorted[:eligible]'+s[b:]
swap('consume := func(key string, entries []*historyVersionEntry) {','consume := func(key string, keyBytes []byte, entries []*historyVersionEntry) {')
swap('for _, e := range selectPruneVersions(entries, opt.KeepLast, cutoff) {',
'''for _,e:=range historyPrunePrefix(entries,opt.KeepLast){
        if cutoff!=nil && !e.archivedAt.Before(*cutoff){continue}
        if key==""{key=string(keyBytes)}''')
swap('consume(opt.Key, l)','consume(opt.Key, nil, l)')
swap('consume(string(view.key[len(opt.Bucket)+1:]), l)','consume("", view.key[len(opt.Bucket)+1:], l)')
(p/'src/zeros3.go').write_text(s)
(p/'src/ma1325_test.go').write_text((base/'ma1298_test.go').read_text())

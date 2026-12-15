from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='// txnSharedView makes a shared opener'
assert s.count(p)==1
s=s.replace(p,'''// txnCoveredReadSize trims an existing covered-read window after the
// last fully covered unit. txnUnitsOf supplies sorted nonoverlapping units.
func txnCoveredReadSize(units []txnUnit, first int, end int64) int64 {
    u:=&units[first]
    edge:=u.off+max(int64(len(u.frames)),min(txnReadWindow,end-u.off))
    tail:=u.end()
    for i:=first+1;i<len(units);i++{
        next:=units[i].end()
        if next>edge{break}
        tail=next
    }
    return tail-u.off
}

'''+p)
i=s.index('func (s *Store) txnSharedView(')
j=s.index('// txnSharedExtend waits',i)
v=s[i:j]
p='''	covered := func(u *txnUnit) (bool, error) {
		if winAt < 0 || u.off < winAt || u.end() > winAt+int64(len(win)) {
			n := max(int64(len(u.frames)), min(txnReadWindow, v-u.off))'''
assert v.count(p)==1
v=v.replace(p,'''	covered := func(i int) (bool, error) {
        u:=&units[i]
		if winAt < 0 || u.off < winAt || u.end() > winAt+int64(len(win)) {
			n := txnCoveredReadSize(units,i,v)''')
assert v.count('covered(u)')==1
b.write_text(s[:i]+v.replace('covered(u)','covered(i)')+s[j:])

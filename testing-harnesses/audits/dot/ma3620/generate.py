from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3610/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
old='''var ma3610BorrowSelection bool

func selectPruneVersions(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {
	if ma3610BorrowSelection && slices.IsSortedFunc(entries,func(a,b *historyVersionEntry)int {return cmp.Compare(a.seq,b.seq)}) {
		n:=len(entries)
		if keepLast!=nil {n=max(0,n-*keepLast)}
		if n==0 {return nil}'''
assert s.count(old)==1
new='''// The returned selection is read-only; the internal plan only traverses it.
func selectPruneVersions(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {
	n:=len(entries)
	if keepLast!=nil {n=max(0,n-*keepLast)}
	if n==0 {return nil}
	if slices.IsSortedFunc(entries,func(a,b *historyVersionEntry)int {return cmp.Compare(a.seq,b.seq)}) {'''
b.write_text(s.replace(old,new,1))

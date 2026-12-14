from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''func (ns *nsState) noteDirty(log *[]string, ck string) {
	if !ns.track || ns.dirtyOver {
		return
	}
	if len(ns.dirtyObj)+len(ns.dirtyHist) >= graphLogCap {'''
b='''var ma3104Adjacent atomic.Bool
func (ns *nsState) noteDirty(log *[]string, ck string) {
	if !ns.track || ns.dirtyOver {
		return
	}
    if ma3104Adjacent.Load() {
        if n:=len(*log); n>0 && (*log)[n-1]==ck{
            return
        }
    }
	if len(ns.dirtyObj)+len(ns.dirtyHist) >= graphLogCap {'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))

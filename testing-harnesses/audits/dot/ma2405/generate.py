from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
sub('''		saved := snapshotSel(e, part)
		valid := e.feasibleAll(part)''','''        var saved []int32
        if ma2405Mode&1==0 || alg!="current" && alg!="local" {
            saved=snapshotSel(e,part)
        }
		valid := e.feasibleAll(part)''')
sub('''func snapshotSel(e *rgEval, part []int32) []int32 {
    if len(part)==0''','''var ma2405Mode int
var ma2405Copies, ma2405Slots int64

func snapshotSel(e *rgEval, part []int32) []int32 {
    ma2405Copies++
    ma2405Slots+=int64(len(part))
    if len(part)==0''')
sub('''		j0, sel0 := e.objective(), snapshotSel(e, part)
		moved := false
		for _, v := range part {''','''		j0 := e.objective()
        var sel0 []int32
        if ma2405Mode&2==0 {sel0=snapshotSel(e,part)}
		moved := false
		for _, v := range part {''')
sub('''				if pick(opt) && e.allowed(v, int32(o)) {
					e.set(v, int32(o))''','''				if pick(opt) && e.allowed(v, int32(o)) {
                    if !moved && ma2405Mode&2!=0 {sel0=snapshotSel(e,part)}
					e.set(v, int32(o))''')
p.write_text(s)

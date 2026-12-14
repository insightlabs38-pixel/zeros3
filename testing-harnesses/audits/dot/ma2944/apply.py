from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i,j=s.index("type authReachCtx struct {"),s.index("// verifyBodiesDeep")
w=s[i:j]
def swap(old,new):
 global w
 assert w.count(old)==1,old
 w=w.replace(old,new,1)
swap("type authReachCtx struct {","""var ma2944Summary atomic.Bool
type ma2944Node struct { size int64; depth uint8 }

type authReachCtx struct {
	completed map[[32]byte]ma2944Node""")
swap("if a.mode&1 != 0 {","if ma2944Summary.Load() {\n\t\ta.completed = map[[32]byte]ma2944Node{}\n\t} else if a.mode&1 != 0 {")
swap("""	if a.done != nil {
		if d, ok := a.done[sha]; ok {""","""	if a.completed != nil {
		if r,ok:=a.completed[sha];ok {return int(r.depth),nil}
	} else if a.done != nil {
		if d, ok := a.done[sha]; ok {""")
swap("""		if brec, _ := a.load(b.SHA); brec != nil && brec.Size != b.Size {""","""		size, known := int64(0), false
		if x,ok:=a.completed[b.SHA];ok {size,known=x.size,true} else if brec,_:=a.load(b.SHA);brec!=nil {
			size, known=brec.Size,true
		}
		if known && size != b.Size {""")
swap("""	if a.done != nil {
		a.done[sha] = rec.Depth""","""	if a.completed != nil {
		a.completed[sha] = ma2944Node{size:rec.Size,depth:rec.Depth}
	} else if a.done != nil {
		a.done[sha] = rec.Depth""")
swap("a.recs[sha] = &authRecord{SHA: rec.SHA, Size: rec.Size, Depth: rec.Depth, Form: rec.Form} // later lookups need only the summary","""if a.completed != nil {
		delete(a.recs, sha)
	} else {
		a.recs[sha] = &authRecord{SHA: rec.SHA, Size: rec.Size, Depth: rec.Depth, Form: rec.Form}
	}""")
swap("""	rec, err := a.load(sha)
	if err == nil && rec == nil {
		return false // retired since the listing
	}
	if err == nil && rec.Size != man.TotalLength {
		err = fmt.Errorf("%w: record is %d bytes, manifest says %d", errAuthMismatch, rec.Size, man.TotalLength)
	}""","""	var size int64
	if x,ok:=a.completed[sha];ok {
		size=x.size
	} else {
		rec,lerr:=a.load(sha)
		err=lerr
		if err == nil && rec == nil {
			return false // retired since the listing
		}
		if rec != nil {size=rec.Size}
	}
	if err == nil && size != man.TotalLength {
		err = fmt.Errorf("%w: record is %d bytes, manifest says %d", errAuthMismatch, size, man.TotalLength)
	}""")
swap("""		if a.done != nil {
			_, live = a.done[f]""","""		if a.completed != nil {
			_,live = a.completed[f]
		} else if a.done != nil {
			_, live = a.done[f]""")
Path(sys.argv[2]).write_text(s[:i]+w+s[j:])

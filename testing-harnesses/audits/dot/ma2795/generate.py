from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (lv *locRunLevel) rows(')
b=s.index('\n}\n',a)+3
v=s[a:b]
old='''	n := len(dst)
	lo, end := lv.run.span(sum)
	hi := end'''
assert v.count(old)==1
v=v.replace(old,'''	lo,end := lv.run.span(sum)
	return lv.rowsWithSpan(sum,dst,lo,end)
}

func (lv *locRunLevel) rowsWithSpan(sum *[32]byte, dst []locRec, lo,end uint32) ([]locRec,*locIndex) {
	n := len(dst)
	hi := end''')
s=s[:a]+v+s[b:]
p=s.index('// runCursor streams')
s=s[:p]+"""var ma2795Reuse = os.Getenv("MA2795_SPAN")=="reuse"
var ma2795Trace = os.Getenv("MA2795_TRACE")=="1"
var ma2795StockSpans,ma2795ReusedSpans atomic.Uint64

func (st *packState) runFindWithSpan(lv *locRunLevel,sum *[32]byte, lo,end uint32) *locRec {
	if fb:=lv.fallback.Load();fb!=nil {
		return st.find(fb,sum)
	}
	var buf [4]locRec
	rows,fb:=lv.rowsWithSpan(sum,buf[:0],lo,end)
	if fb!=nil {return st.find(fb,sum)}
	for i:=range rows {
		if st.recLive(&rows[i]){
			r:=rows[i]
			return &r
		}
	}
	return nil
}

"""+s[p:]
a=s.index('func (st *packState) bestMany(')
b=s.index('\n}\n',a)+3
v=s[a:b]
target='''					if r := st.runFind(ix.run, keys[q]); r != nil {'''
assert v.count(target)==1
v=v.replace(target,'''					var r *locRec
					if spans && ma2795Reuse {
						if ma2795Trace {ma2795ReusedSpans.Add(1)}
						r=st.runFindWithSpan(ix.run,keys[q],lo[q],end[q])
					} else {
						if ma2795Trace && spans {ma2795StockSpans.Add(1)}
						r=st.runFind(ix.run,keys[q])
					}
					if r != nil {''')
Path(dst).write_text(s[:a]+v+s[b:])

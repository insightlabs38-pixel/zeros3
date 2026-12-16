from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3])
s=a.read_text()
needle='if b := memo.get(si, s.Total); hard && b != nil {'
assert s.count(needle)==1
mode=sys.argv[3]
if mode=='probe':
    entry='func (m *repPQpageMemo) get(si int, total int64) []byte {'
    assert s.count(entry)==1
    s=s.replace(entry,'var ma4484Calls atomic.Int64\nvar ma4484Gate bool\n\n'+entry+'\n if m!=nil{ma4484Calls.Add(1)}')
    cond='hard || !ma4484Gate'
else:
    assert mode=='clean'
    cond='hard'
s=s.replace(needle,f'''var b []byte
        if {cond} {{
            b = memo.get(si, s.Total)
        }}
        if hard && b != nil {{''' if mode=='probe' else '''var cached []byte
        if hard {
            cached = memo.get(si, s.Total)
        }
        if b := cached; b != nil {''')
b.write_text(s)

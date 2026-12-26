from pathlib import Path
import sys
d=Path('/tmp/zs-resume/studies/1748')
base=Path(sys.argv[1]);s=base.read_text()
# Extract the already-qualified non-head witness planning rather than
# duplicate it. The exact production helper remains common to both routes.
a=s.index('\t\tif e = s.captureRetireRefresh(index); e != nil {',s.index('func (s *Store) captureRetainSafe'))
b=s.index('\n\t\tif busy {',a)
body=s[a:b]
# Locally scoped return values are the only semantic change in extraction.
body=body.replace('return res, e','return nil,false,e').replace('return res, capErr','return nil,false,capErr').replace('return res, errCaptureIncarnationMoved','return nil,false,errCaptureIncarnationMoved').replace('return res, cmp.Or','return nil,false,cmp.Or')
body=body.replace('Series: series, Generation: g','Series:r.Series,Generation:r.Generation').replace('fileTreeKind, series, g','fileTreeKind,r.Series,r.Generation').replace('volKey(series, g)','volKey(r.Series,r.Generation)').replace('s.CaptureAt(series, g, false)','s.CaptureAt(r.Series,r.Generation,false)')
assert 'return res' not in body
body=body.replace('if e = s.captureRetireRefresh(index);','if e := s.captureRetireRefresh(index);',1)
# e below is first declared by curr,e.
helper='''// captureRetirePlan takes the immutable record and member witnesses;
// no root is removed. The final and non-head routes share this plan.
func (s *Store) captureRetirePlan(r *CaptureResult,index *captureRetireIndex)(*captureRetireIntent,bool,error){
'''+body+'\n return i,busy,nil\n}\n\n'
s=s[:a]+'''		i,busy,e:=s.captureRetirePlan(r,index)
		if e!=nil{return res,e}'''+s[b:]
anchor='// captureRetainSafe is the non-head retention operation.'
s=s.replace(anchor,helper+anchor,1)
# An absent-record intent retry is observable separately from new removal.
anchor='if e = s.captureRetireCleanup(i, res, index); e != nil {'
assert s.count(anchor)==1
s=s.replace(anchor,'res.Recovered++\n '+anchor)
needle='Changed int '+chr(96)+'json:"changed_members,omitempty"'+chr(96)
# gofmt spacing may vary; anchor exact JSON tag line.
idx=s.index('json:"changed_members,omitempty"');end=s.index('\n',idx)
s=s[:end]+'\n Recovered int '+chr(96)+'json:"recovered_intents,omitempty"'+chr(96)+' // prior logically retired records whose cleanup was revisited'+s[end:]
# Replace legacy CaptureDelete and remove old member-first helper (the only
# remaining production caller was CaptureDelete).
a=s.index('// CaptureDelete removes a series with all its captures,')
b=s.index('// ---- what the application says must be there',a)
s=s[:a]+(d/'delete.txt').read_text()+'\n'+s[b:]
(d/'modified.go.txt').write_text(s)

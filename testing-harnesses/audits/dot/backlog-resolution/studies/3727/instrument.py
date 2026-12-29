from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type repTCReader struct {');b=s.index('\n}',a)
s=s[:b]+'\n auditSkipDepth, auditSkipped, auditTopSkip, auditSkippedBool int\n'+s[b:]
a=s.index('func (r *repTCReader) count() error {');b=s.index('\n}',a)
f=s[a:b];assert f.count('r.values++')==1
f=f.replace('r.values++','r.values++\n if r.auditSkipDepth>0 {r.auditSkipped++}')
s=s[:a]+f+s[b:]
a=s.index('func (r *repTCReader) Skip(t repTCType) error {');b=s.index('\n}',a)
f=s[a:b];needle='func (r *repTCReader) Skip(t repTCType) error {'
f=f.replace(needle,needle+'\n if r.auditSkipDepth==0{r.auditTopSkip++};r.auditSkipDepth++;defer func(){r.auditSkipDepth--}()')
# Actual skipped bool elements are read directly, not counted in MaxValues.
needle='if _, err := r.byte(); err != nil {'
assert f.count(needle)==2
f=f.replace(needle,'r.auditSkippedBool++\n '+needle)
s=s[:a]+f+s[b:]
a=s.index('func (f *repPQFile) parseMeta(raw []byte) error {')
needle='r := repTCNewReader(raw, f.lim.Thrift)'
b=s.index(needle,a)+len(needle)
s=s[:b]+'\n defer func(){auditMetaStats=[5]int{r.values,r.auditSkipped,r.auditTopSkip,r.auditSkippedBool,r.pos}}()'+s[b:]
s+='\nvar auditMetaStats [5]int\n'
p.write_text(s)

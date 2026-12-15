from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='func (s *Store) nsMaybeConsolidate() { s.nsConsolidateAt(s.ns.nsLimit()) }'
assert s.count(p)==1
s=s.replace(p,p+'''

var ma3386MPUDebt atomic.Bool

// Check byte debt only after the durable multipart mutation is reflected
// in memory. The ordinary namespace row trigger remains unchanged.
func (s *Store) ma3386AfterMultipart() {
    if ma3386MPUDebt.Load() && s.ns.auto && !s.ns.busy && !s.ns.closing && s.nsDebtDue() {
        s.nsMaybeConsolidate()
    }
}
''')
for func,end in (
    ('createMultipartUpload','\n// lookupUploadLocked'),
    ('commitPartRecord','\n// ListParts returns'),
    ('abortMultipartUpload','\n// listMultipartUploadsPage')):
    i=s.index('func (s *Store) '+func+'(')
    j=s.index(end,i)
    v=s[i:j]
    final='\n\treturn uploadID, nil' if func=='createMultipartUpload' else '\n\treturn nil'
    assert v.count(final)==1
    s=s[:i]+v.replace(final,'\n\ts.ma3386AfterMultipart()'+final)+s[j:]
b.write_text(s)

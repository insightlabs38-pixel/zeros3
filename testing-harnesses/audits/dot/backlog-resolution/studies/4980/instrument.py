from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
assert s.count('type ftCursor struct {')==1
s=s.replace('type ftCursor struct {','type ftCursor struct {\n audit4963 *recordBatchAudit4963 // test-only trace on this cursor',1)
needle='\t\tc.ahead.touch(c.kid())\n\t\tn, err := c.s.mapNode(cmp.Or(c.kind, ftTreeMap), c.kid())'
assert s.count(needle)==1
s=s.replace(needle,'\t\tc.ahead.touch(c.kid())\n  if c.audit4963 != nil { if e:=c.audit4963.visit(c.kid()); e!=nil { c.err=e;return } }\n\t\tn, err := c.s.mapNode(cmp.Or(c.kind, ftTreeMap), c.kid())',1)
needle='\tit := rd.view.iter(ops[0].Key) // one pass through the head in key order: each node on the way is read once\n\thave := it.next()'
assert s.count(needle)==1
s=s.replace(needle,needle.replace('\n\thave :=','\n it.cur.audit4963 = recordBatchCurrent4963\n\thave :='),1)
needle='\t\tfor have && it.key < o.Key {\n\t\t\thave = it.next()\n\t\t}'
start=s.index('func (s *Store) RecordsCommit(');end=s.index('// ---- differences',start)
part=s[start:end];assert part.count(needle)==1
part=part.replace(needle,'''  if recordBatchStock4963 {
   for have && it.key < o.Key { have = it.next() }
  } else if have && it.key < o.Key {
   for j:=0;have && it.key<o.Key && j<recordBatchProbe4980;j++{have=it.next()}
   if have && it.key<o.Key{have=it.nextAtLeast4963(o.Key)}
  }''',1)
s=s[:start]+part+s[end:]
s+='''
type recordBatchAudit4963 struct { refs []volRef; fault [32]byte }
var recordBatchStock4963 = true
var recordBatchProbe4980 int
var recordBatchCurrent4963 *recordBatchAudit4963
var errRecordBatchFault4963 = errors.New("record batch test-only verified-leaf fault")
func (a *recordBatchAudit4963) visit(r volRef) error {
 a.refs=append(a.refs,r)
 if a.fault != ([32]byte{}) && r.sum==a.fault { return errRecordBatchFault4963 }
 return nil
}
// nextAtLeast4963 skips row iteration only within a parsed leaf. Settle still
// visits every intervening leaf and preserves original read/fault order.
// The normal iterator still returns the chosen row and advances eagerly.
func (it *ftIter) nextAtLeast4963(key string) bool {
 if it.v.delta!=nil || len(it.v.runs)!=0 {
  for it.next() {if it.key>=key {return true}}
  return false
 }
 c:=&it.cur
 for c.valid() {
  f:=c.top()
  if f.n.keys[f.i]>=key {return it.next()}
  i,_:=slices.BinarySearch(f.n.keys[f.i:],key)
  f.i+=i
  if f.i < len(f.n.keys) { return it.next() }
  c.settle()
 }
 return false
}
'''
p.write_text(s)

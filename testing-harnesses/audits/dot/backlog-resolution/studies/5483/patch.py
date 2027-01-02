from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''\t\t\t\tswitch c.op() {
\t\t\t\tcase adjAdded:
\t\t\t\t\tn++
\t\t\t\tcase adjGone:
\t\t\t\t\tn--
\t\t\t\t}
\t\t\t\tc.next()
'''
# Change only inside Degree.
start=s.index('func (x *AdjReader) Degree(');end=s.index('// Expand calls',start)
assert s[start:end].count(a)==1
s=s[:start]+s[start:end].replace(a,'''                n += adjEditDegree(c.p.ops,c.row,c.row+c.left+1)
                c.list(c.li+1)
''')+s[end:]
insert='''// adjEditDegree returns the net addition count of the validated edit lanes
// [first,last). The cursor may begin inside a list after a partial fold.
func adjEditDegree(ops []byte,first,last uint32)(n int64){
 for first<last&&first&3!=0{
  op:=ops[first/4]>>(2*(first&3))&3
  n+=int64(b2i(op==adjAdded)-b2i(op==adjGone));first++
 }
 const low uint64=0x5555555555555555
 for last-first>=32{
  w:=binary.LittleEndian.Uint64(ops[first/4:])
  n+=int64(bits.OnesCount64(w&low)-bits.OnesCount64(^(w|w>>1)&low))
  first+=32
 }
 for first<last{
  op:=ops[first/4]>>(2*(first&3))&3
  n+=int64(b2i(op==adjAdded)-b2i(op==adjGone));first++
 }
 return n
}

'''
idx=s.index('// Degree is how many edges')
s=s[:idx]+insert+s[idx:];p.write_text(s)

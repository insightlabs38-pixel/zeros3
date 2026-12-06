from pathlib import Path
import sys
src,mode,dst=sys.argv[1:]
s=Path(src).read_text()
if mode in ('typed','combined'):
 old='sort.SliceStable(s, func(i, j int) bool { return s[i].Off < s[j].Off })'
 assert s.count(old)==1
 s=s.replace(old,'''slices.SortStableFunc(s,func(a,b repCLSlot)int{
  if a.Off<b.Off{return -1}
  if a.Off>b.Off{return 1}
  return 0
 })''')
if mode in ('scatter','combined'):
 helper='''// repCLorderedCompactTables proves that row-major writes retain the stable
// order of table slots. Leave other internal callers on the existing path.
func repCLorderedCompactTables(f *repCLFile) bool {
 var prevEnd int64
 for t,tb:=range f.Tables {
  if tb.Rows==0{continue}
  last:=-1
  for i,c:=range repCLschema[t]{
   if c.K==repCLKConst{continue}
   if i>=len(tb.Cols){return false}
   l:=tb.Cols[i]
   if l.Off<=last||l.Off<0||(l.W!=2&&l.W!=4)||l.Off>tb.RowSize-l.W{return false}
   last=l.Off
  }
  if last<0{continue}
  if tb.RowSize<=0||tb.RowSize>1<<20{return false}
  size:=int64(tb.RowSize)*int64(tb.Rows)
  if tb.Off<prevEnd||tb.Off>math.MaxInt64-size{return false}
  prevEnd=tb.Off+size
 }
 return true
}

'''
 for name in ('repCLcompactTableSlots','repCLcompactTableSlotsAt'):
  a=s.index('func '+name+'('); z=s.index('\n// Port source:',a)
  part=s[a:z]
  def only(old,new):
   global part
   if part.count(old)!=1:raise ValueError((name,part.count(old),old[:80]))
   part=part.replace(old,new)
  only('out := dst','fast := len(dst)==0 && repCLorderedCompactTables(f)\n out := dst')
  start='\t\tfor c, cd := range repCLschema[t] {'
  only(start,'''        pos, stride, ci := len(out), 0, 0
        if fast {
         for _,cd:=range repCLschema[t]{if cd.K!=repCLKConst{stride++}}
         out=out[:pos+int(tb.Rows)*stride]
        }
'''+start)
  only('out = append(out, x)','if fast { out[pos+int(r-1)*stride+ci]=x } else {out=append(out,x)}')
  only('\n\t\t\t}\n\t\t}\n\t}\n\trepCLsortSlots(out)\n','\n\t\t\t}\n            ci++\n\t\t}\n\t}\n\tif !fast { repCLsortSlots(out) }\n')
  s=s[:a]+part+s[z:]
 a=s.index('// Port source: zeros3-z3/clrz3/compact.go\n// Mechanically extracted collectors')
 s=s[:a]+helper+s[a:]
Path(dst).write_text(s)

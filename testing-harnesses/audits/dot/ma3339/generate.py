from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'ma3328/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
def edit(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
edit('func scanSegmentFile(path string) (segScan, error) {','''func scanSegmentFile(path string) (segScan, error) {
    return scanSegmentFilePrefilter(path,false)
}
func scanSegmentFilePrefilter(path string, units bool) (segScan, error) {''')
edit('sc.unitsChecked=ma3328Collect.Load()','sc.unitsChecked=units')
edit('return c.get(path, true)','return c.get(path, true, false)')
edit('return c.get(path, false)','return c.get(path, false, false)')
edit('func (c *segScanMemo) get(path string, exact bool) (segScan, error) {','func (c *segScanMemo) get(path string, exact, units bool) (segScan, error) {')
edit('sc, err := scanSegmentFile(path)\n\tif err != nil || c == nil','sc, err := scanSegmentFilePrefilter(path, units)\n\tif err != nil || c == nil')
i=s.index("func txnUnitsOf(")
j=s.index("// readTxnUnits",i)
v=s[i:j]
assert v.count('memo.scan(path)')==1
v=v.replace('memo.scan(path)','memo.get(path,true,true)')
s=s[:i]+v+s[j:]
edit('''    var magicReads int64
    defer func(){if magicReads>0{ma3328MagicReads.Add(magicReads)}}()
''','')
edit('            magicReads++\n','')
edit('\nvar ma3328Collect atomic.Bool\nvar ma3328MagicReads atomic.Int64\n','\n')
for old,new in (('ma3328ScanUnits','readSegmentTxnUnits'),('ma3328ReadUnits','readTxnUnitsFromCandidates')):
 s=s.replace(old,new)
b.write_text(s)

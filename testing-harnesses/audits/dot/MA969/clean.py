from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'ma949/clean.py').read_text()
old='limit=last.plain+min(last.plainLen,end-last.out)'
assert base.count(old)==1
# The produced patch contains MA949 and the independently optional bypass.
exec(base.replace(old,old+'''
  if j==i+1&&n<=1<<20 {
   // The cap equals the sole request's end: the temporary window can
   // only return those same verified bytes to zipWrite.
   return zipWrite(last,body,off-last.out,end-last.out,w)
  }'''))

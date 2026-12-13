from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
o='if ma2806Capped && len(b.entries)>ma2806RowsPerSlab{'
assert s.count(o)==1
s=s.replace(o,'if len(b.entries)>=8*packFinishIndexRows{')
s=s.replace('ma2806RowsPerSlab','packFinishIndexRows').replace('writeFixedIndexSlabs','writeIndexSlabs')
o='var ma2806Capped=os.Getenv("MA2806_FINISH")=="slab"\n'
assert s.count(o)==1
s=s.replace(o,'')
assert 'ma2806' not in s
Path(dst).write_text(s)

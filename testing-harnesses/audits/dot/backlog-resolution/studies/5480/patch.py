from pathlib import Path
import sys
p=Path(sys.argv[1])
# exact 5461 dependency, not a combined campaign patch
base=Path(__file__).resolve().parents[1]
exec(compile((base/'5461/patch.py').read_text(),str(base/'5461/patch.py'),'exec'))
s=p.read_text()
needle=' var columns []SQLColumn\n for first:=0;first<len(cuts);{'
assert s.count(needle)==1
s=s.replace(needle,' var columns []SQLColumn\n var memo sqlSeriesMemo\n for first:=0;first<len(cuts);{')
old='finish,e:=s.sqlEmitRows(ctx,&c.req,c.question,func(*SQLHead)error{return head(&c.head)},func(b []byte)error{'
assert s.count(old)==1
s=s.replace(old,'finish,e:=s.sqlSeriesEmit(ctx,c,&memo,head,func(b []byte)error{')
s+='\n'+(Path(__file__).parent/'extension.go.txt').read_text()
p.write_text(s)

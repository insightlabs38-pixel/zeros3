from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
r=(p.parent/'ma1054/receipt_test.go').read_text()
a=r.index('var ma1054Bins')
b=r.index('func TestMA1054IndexExact',a)
k=r[a:b].replace('ma1054Bins','ncQcore_iq4Bins').replace('ma1054Near','ncQcore_iq4Near')
k=k.replace('if hi-lo>1 {panic("more than one IQ4 threshold in unit bucket")}','')
k=k.replace('if lo==hi{return lo}','if lo==hi{return lo}\n if hi!=lo+1{return ncQcore_bestIndexInt8(&ncQcore_kvaluesIQ4NL,x)}')
a=s.index('// quantize_iq4_nl')
s=s[:a]+k+'\n'+s[a:]
a=s.index('func ncQcore_rowIQ4('); b=s.index('\n}\n',a)+3
old=s[a:b]
assert old.count('ncQcore_bestIndexInt8(v, ')==4
new=old.replace('ncQcore_bestIndexInt8(v, ','ncQcore_iq4Near(')
(p/'src'/'zeros3.go').write_text(s[:a]+new+s[b:])
old=old.replace('ncQcore_rowIQ4(', 'ma1056OldRow(',1)
(p/'src'/'ma1056_ref_test.go').write_text('package main\n'+old)
r=(p.parent/'lr403/receipt_test.go').read_text()
a=r.index('type lr403Entry');b=r.index('func lr403Ctx',a)
(p/'src'/'ma1056_data_test.go').write_text('package main\nimport("testing";"os";"encoding/binary";"encoding/json";"fmt")\n'+r[a:b])

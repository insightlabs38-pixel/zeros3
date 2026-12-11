from fractions import Fraction
import sys
all_rows=[]
for line in open(sys.argv[1]):
    marker=' MA1436 mixed='
    if marker not in line: continue
    all_rows.append(dict(v.split('=',1) for v in ('mixed='+line.split(marker,1)[1]).split()))
assert len(all_rows)==12
for r in all_rows:
    d={x:int(r[x]) for x in ('estimate','actual','blocks','worst')}
    assert d['blocks']>=d['actual']>0
    err=100*(d['estimate']-d['blocks'])/d['blocks']
    print(r['mixed'],r['noise'],r['pruned'],r['admitted'],'pack blocks',d['blocks'],
          'sample',d['estimate'],'worst',d['worst'],f'error={err:+.2f}%')
levels=(25,35,45,55,65,80)
for shape in ('false','true'):
    selected=[r for r in all_rows if r['mixed']==shape and r['admitted']=='true']
    print('shape',shape,'online-admitted rows',len(selected))
    for margin in (0,10,25,40):
        fit=tp=fp=0
        desired=0
        for r in selected:
            d={x:int(r[x]) for x in ('estimate','blocks','worst')}
            # One fixed 4 KiB safety margin only; not a filesystem reservation.
            predicted=d['estimate']+d['estimate']*Fraction(margin,100)+4096
            true=d['blocks']+4096
            for k in levels:
                cap=(d['worst']*k)//100
                if true<=cap:desired+=1
                if predicted<=cap:
                    fit+=1
                    if true<=cap:tp+=1
                    else:fp+=1
        print(f'  margin={margin}% predicted={fit}/{len(selected)*len(levels)} correct={tp} false={fp} feasible={desired}')

from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func ncQcore_rowIQ4('); b=s.index('\n}\n',a)+3
orig=s[a:b]
out=[]
for m in (1,2,4,7):
 f=orig.replace('ncQcore_rowIQ4(',f'ma1054Row{m}(',1)
 if m&1:
  assert f.count('ncQcore_bestIndexInt8(v, ')==4
  f=f.replace('ncQcore_bestIndexInt8(v, ','ma1054Near(')
 if m&2:
  # sigma2 is only used if importance weights are supplied.
  o='''		var sigma2 float32
		for j := 0; j < sbs; j++ {
			sigma2 += ncQcore_mul(xs[j], xs[j])
		}
		sigma2 = ncQcore_mul(sigma2, 2/float32(sbs))'''
  n='''		var sigma2 float32
        if qw!=nil {
         for j := 0; j < sbs; j++ {
          sigma2 += ncQcore_mul(xs[j], xs[j])
         }
         sigma2 = ncQcore_mul(sigma2, 2/float32(sbs))
        }'''
  assert f.count(o)==1
  f=f.replace(o,n,1)
 if m&4:
  # Keep the rounded product and left-to-right sums unchanged.
  o='''sumqx = ncQcore_madd(fm, ncQcore_mul(w, q), xb[j], sumqx)'''
  assert f.count(o)==2
  f=f.replace(o,'''wq:=ncQcore_mul(w,q)
                sumqx = ncQcore_madd(fm, wq, xb[j], sumqx)''')
  f=f.replace('sumq2 = ncQcore_madd(fm, ncQcore_mul(w, q), q, sumq2)','sumq2 = ncQcore_madd(fm, wq, q, sumq2)')
 out.append(f)
(p/'src'/'ma1054_variants_test.go').write_text('package main\n'+'\n'.join(out))

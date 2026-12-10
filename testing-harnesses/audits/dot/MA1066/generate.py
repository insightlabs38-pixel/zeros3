from pathlib import Path
import re
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
h=(p.parent/'ma1063/src/ma1063_helpers_test.go').read_text()
a=h.index('func ma1063ApplyInto(');b=h.index('\n}\n',a)+3
apply=h[a:b].replace('ma1063ApplyInto(','ncNumcore_applyResidualInto(',1)
a=h.index('func ma1063WidenInto(');b=h.index('\n}\n',a)+3
wide=h[a:b].replace('ma1063WidenInto(','ncNumcore_applyKeyWidenInto(',1)
a=s.index('func ncNumcoreApplyResidual(');b=s.index('\n}\n',a)+3
wrapper='''func ncNumcoreApplyResidual(res ncNumcoreResidual,w int,resid,pred []byte) []byte {
 out:=make([]byte,len(resid))
 ncNumcore_applyResidualInto(out,res,w,resid,pred)
 return out
}
'''
s=s[:a]+wrapper+'\n'+apply+'\n'+wide+s[b:]
o='''	out := make([]byte, n*w)
	if p == nil {
		if b.DT == cd {
			copy(out, b.Data)
			return out, nil
		}'''
n='''	if p == nil && b.DT == cd {
		// This prediction borrows immutable reference bytes. Callers
		// consume it read-only and copy any independently owned output.
		return b.Data[:n*w], nil
	}
	out := make([]byte, n*w)
	if p == nil {'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''				if err == nil {
					words = ncNumcoreApplyResidual(ncNumcoreRKey, w, resid, pred)
				}'''
n='''                if err==nil {
                 if wd.Narrow==0&&len(resid)==len(dst)&&len(pred)==len(dst) {
                  ncNumcore_applyResidualInto(dst,ncNumcoreRKey,w,resid,pred)
                  return nil
                 }
                 if (wd.Narrow==ncNumcoreDF16||wd.Narrow==ncNumcoreDBF16)&&w==2&&len(resid)==n*w&&len(pred)==n*w&&len(dst)==n*4 {
                  ncNumcore_applyKeyWidenInto(dst,cd,resid,pred)
                  return nil
                 }
                 words=ncNumcoreApplyResidual(ncNumcoreRKey,w,resid,pred)
                }'''
assert s.count(o)==1
(p/'src'/'zeros3.go').write_text(s.replace(o,n,1))
r=(p.parent/'ma1063/receipt_test.go').read_text().replace('MA1063','MA1066')
r=r.replace('for _,m:=range []int64{0,1,4,7}', 'for _,m:=range []int64{7}').replace('   ma1063Mode.Store(m);ma1063Widen.Store(0)','')
r=r.replace('   if m&4!=0&&ma1063Widen.Load()!=1{t.Fatal("fused narrow path not exercised")}','')
(p/'src'/'ma1066_test.go').write_text(r)
r=(p.parent/'ma1059/receipt_test.go').read_text().replace('MA1059','MA1066').replace('ma1059','ma1066')
r=r.replace(';"sync/atomic"','').replace('var ma1066Mode atomic.Int64','').replace('ma1066Mode.Store(mode)','')
r=r.replace('for r:=range 3','for r:=range 1').replace('[][]int64{{0,1,0},{1,0,0},{0,0,1}}[r]','[]int64{1}')
raw=(p.parent/'ma1059/raw/matrix.log').read_text()
m={}
for step,win,hash_ in re.findall(r'MA1059 step=(\d+) win=(\d+).* mode=0 .* hash=([a-f0-9]{64})',raw):
 k=(step,win);assert k not in m or m[k]==hash_;m[k]=hash_
assert len(m)==4
table='\n'.join(f"{{{a},{b}}}: \"{z}\"," for (a,b),z in sorted(m.items()))
r=r.replace(' ctx:=context.Background()', ' receipts:=map[[2]int]string{'+table+'}\n ctx:=context.Background()',1)
r=r.replace('sha:=sha256.Sum256(out.Bytes())','sha:=sha256.Sum256(out.Bytes());if fmt.Sprintf("%x",sha)!=receipts[[2]int{z[0],int(n)}]{t.Fatal("stock reference digest differs")}',1)
(p/'src'/'ma1066_real_test.go').write_text(r)

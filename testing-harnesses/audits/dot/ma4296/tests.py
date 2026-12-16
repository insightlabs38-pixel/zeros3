from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('var ma4286Mode')
b=s.index('func TestMA4286ResidualModes',a)
s=s[:a]+s[b:]
a=s.index('\t\t\t\t\tif n != 65536 || j != 1')
b=s.index('\n\t\t\t\t}',a)
s=s[:a]+s[b:]
s=s.replace('"runtime"\n','').replace('"strconv"\n','').replace('"time"\n','')
s=s.replace('\tstart := ma4286Mode\n\tdefer func() { ma4286Mode = start }()\n','')
s='\n'.join(l for l in s.splitlines() if 'ma4286Mode =' not in l)+'\n'
s=s.replace('range uint8(4)','range uint8(1)')
s=s.replace('ma4286StockRebuild','ma4296StockRebuild').replace('TestMA4286','TestMA4296').replace('MA4286','MA4296')
# Affine controls prove the exact-output-scratch shortcut does not remove
# real predictor work when a predictor is present.
s+='''

func TestMA4296Affine(t *testing.T) {
    const n=8192
    b:=make([]byte,n*4)
    for i:=range n {ncNumcorePutLE(b,4,i,math.Float32bits(float32(i%281-140)*.49))}
    base:=ncNumcoreBase{DT:ncNumcoreDF32,Data:b}
    p:=&ncNumcoreParams{Kind:ncNumcoreKAff,Gran:ncNumcoreGTensor,Coef:[]float32{.91,1.13}}
    pred,e:=ncNumcore_predWindow(p,base.DT,base,0,n,n);mustOK(t,e)
    next:=bytes.Clone(pred)
    for i:=range n {if i%11==0{next[i*4]^=7}}
    wire:=ncNumcoreNRCEncode(base.DT,ncNumcoreMakeResidual(ncNumcoreRKey,4,next,pred),pred)
    d:=ncNumcoreTDir{DT:base.DT,Len:int64(len(b)),Win:n,Cols:n,P:p}
    w:=ncNumcoreWDir{Mode:ncNumcoreMPred,Coder:ncNumcoreCNRC,PLen:int64(len(wire))}
    fn:=func(context.Context,int64,int)(ncNumcoreBase,error){return base,nil}
    out:=make([]byte,len(b))
    mustOK(t,ncNumcore_rebuild(context.Background(),&d,&w,0,wire,out,fn,nil))
    if !bytes.Equal(out,next){t.Fatal("affine predictor behavior changed")}
}
'''
s=s.replace('"io"','"io"\n "math"')
q.write_text(s)

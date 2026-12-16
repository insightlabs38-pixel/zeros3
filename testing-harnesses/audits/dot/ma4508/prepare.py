from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
s=s.replace('TestMA4500IndependentPhysicalRepack','TestMA4508ExistingBenefitGate')
s=s.replace('for _,cut:=range []int{50,95,100}{','for _,benefit:=range []float64{.02,.05,.10}{\n cut:=100')
s=s.replace('MaxLivePercent:cut,Compress:true','MaxLivePercent:cut,Compress:true,MinBenefit:benefit')
s=s.replace('MA4500 shape=%s layout=%s cut=%d copied_store_alloc=%d final_alloc=%d selection=%d rewrites=%d bytes_read=%d bytes_written=%d','MA4508 shape=%s layout=%s benefit=%.2f copied_store_alloc=%d final_alloc=%d selection=%d rewrites=%d bytes_read=%d bytes_written=%d skipped=%d probe_bytes=%d')
s=s.replace('f.Shape,f.Layout,cut,before.allocated,after.allocated,res.PacksSelected,res.PacksRewritten,res.BytesRead,res.BytesWritten)','f.Shape,f.Layout,benefit,before.allocated,after.allocated,res.PacksSelected,res.PacksRewritten,res.BytesRead,res.BytesWritten,res.BenefitSkipped,res.BenefitProbeBytes)')
assert 'MinBenefit:benefit' in s and 'res.BenefitSkipped,res.BenefitProbeBytes)' in s
b.write_text(s)

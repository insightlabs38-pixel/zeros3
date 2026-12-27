from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-resume/studies/2009/final/zeros3.go').read_text();o=s
a='type ZarrViewResult struct {';assert o.count(a)==1;o=o.replace(a,a+'\n MissingExact string `json:"missing_exact,omitempty"` // authoritative decimal count when Missing is saturated',1)
a='total := uint64(1)\n\tfor i, z := range l.Shape {';assert o.count(a)==1;o=o.replace(a,'total:=uint64(1);var huge *big.Int\nfor i,z:=range l.Shape {',1)
a='if total > math.MaxUint64/v {\n\t\t\treturn res, fmt.Errorf("Zarr view grid count overflow")\n\t\t}\n\t\ttotal *= v';assert o.count(a)==1
o=o.replace(a,'if huge!=nil { huge.Mul(huge,new(big.Int).SetUint64(v)) } else if total>math.MaxUint64/v { huge=new(big.Int).SetUint64(total);huge.Mul(huge,new(big.Int).SetUint64(v)) } else { total*=v }',1)
a='if res.Present > total {\n\t\treturn res, fmt.Errorf("Zarr view duplicate chunk geometry")\n\t}\n\tres.Missing = total - res.Present';assert o.count(a)==1
o=o.replace(a,'if huge==nil{if res.Present>total{return res,fmt.Errorf("Zarr view duplicate chunk geometry")};res.Missing=total-res.Present}else{huge.Sub(huge,new(big.Int).SetUint64(res.Present));if huge.Sign()<0{return res,fmt.Errorf("Zarr view duplicate chunk geometry")};if huge.IsUint64(){res.Missing=huge.Uint64()}else{res.Missing=math.MaxUint64;res.MissingExact=huge.String()}}',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))

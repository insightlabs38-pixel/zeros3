from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='case 64, 1024, 1280:\n\t\treturn 8';assert s.count(old)==1;s=s.replace(old,'case 64, 1024, 1280, 32:\n\t\treturn 8\n case 128:return 3\n case 2304:return 4\n case 1792:return 16')
k='func niFinite(v float64) bool';assert s.count(k)==1;s=s.replace(k,'''func niUnit(code int)int{switch code{case 32:return 4;case 1792:return 8;case 128,2304:return 1};return niWidth(code)}
func niCompound(code int)bool{return code==32||code==1792||code==128||code==2304}
'''+k)
old='k = w - 1 - j';assert s.count(old)==1;s=s.replace(old,'unit:=int64(niUnit(m.DataType));k=(j/unit)*unit+(unit-1-j%unit)')
old='ScaledFloat64                                                                  bool'
# add new explicit field via exact structure scope and regex after existing name.
a=s.index('type NiftiReadOptions struct');b=s.index('type NiftiReadReceipt struct',a);p=s[a:b];assert p.count('ScaledFloat64')==1;p=p.replace('ScaledFloat64','ScaledFloat64,ScaledComplex128');s=s[:a]+p+s[b:]
old='if w == 0 || len(b)%w != 0 || int64(len(b)/w) > lim/8';assert s.count(old)==1;s=s.replace(old,'if niCompound(m.DataType)||w == 0 || len(b)%w != 0 || int64(len(b)/w) > lim/8')
# Explicit output family check after verified header, before reading selected bytes.
a=s.index('func (r *FileTreeReader) NiftiRead(');b=s.index('func runNiftiRead(',a);p=s[a:b]
old='if o.From == nil && o.To == nil {';assert p.count(old)==1
p=p.replace(old,'''if o.ScaledFloat64&&o.ScaledComplex128||o.ScaledFloat64&&niCompound(m.DataType)||o.ScaledComplex128&&m.DataType!=32&&m.DataType!=1792{return nil,nil,niErr("incompatible scaling mode")}
 '''+old)
p=p.replace('if o.ScaledFloat64 && len(o.From)', 'if (o.ScaledFloat64||o.ScaledComplex128) && len(o.From)')
p=p.replace('n > o.MaxResultBytes/8 {','n > o.MaxResultBytes/func()int64{if o.ScaledComplex128{return 16};return 8}() {')
p=p.replace('repr := "raw numeric C-order little-endian"','repr := "raw numeric C-order little-endian"\n if m.DataType==32||m.DataType==1792{repr="raw complex components C-order little-endian"};if m.DataType==128||m.DataType==2304{repr="raw packed color channels C-order"}')
p=p.replace('repr = "scaled float64 C-order little-endian"\n\t}', 'repr = "scaled float64 C-order little-endian"\n\t}\n if o.ScaledComplex128{b,e=niScaleComplex(b,m,o.MaxResultBytes);if e!=nil{return nil,nil,e};repr="scaled complex128 C-order little-endian interleaved components"}')
s=s[:a]+p+s[b:];old='f.BoolVar(&o.ScaledFloat64, "scaled-f64", false, "apply slope/intercept to float64, otherwise preserve raw voxel bits")';assert s.count(old)==1;s=s.replace(old,old+'\n f.BoolVar(&o.ScaledComplex128,"scaled-c128",false,"apply complex slope/real intercept to complex128")')
core=Path('studies/5278/scale.go').read_text().split('func niScaleComplex',1)[1];s+='\nfunc niScaleComplex'+core
Path(sys.argv[2]).write_text(s)

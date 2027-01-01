from pathlib import Path
import sys,subprocess
base=Path(sys.argv[1]).read_text();old=Path('studies/5238/native.inc').read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('HashValues                                       bool','HashValues                                       bool\n IncludeExtents bool\n MaxExtents int')
rep('type OCDBTPlanReceipt struct {','''type OCDBTSelectedExtent struct{
 Kind string `json:"kind"`
 Path string `json:"path"`
 Offset uint64 `json:"offset"`
 Length uint64 `json:"length"`
 FileSize uint64 `json:"file_size"`
 SHA256 string `json:"sha256,omitempty"`
}
type OCDBTPlanReceipt struct {''')
rep('ValuesHashed                            bool `json:"values_hashed"`','ValuesHashed                            bool `json:"values_hashed"`\n Extents []OCDBTSelectedExtent `json:"selected_extents,omitempty"`\n ExtentsHashed bool `json:"extents_hashed,omitempty"`\n ExtentBytes,AtomicExtentBytes uint64')
rep('parents []string\n}', 'parents []ocPlanRef\n}')
rep('config   ocPlanConfig\n}', 'config   ocPlanConfig\n frameInfo map[ocPlanRef]OCDBTSelectedExtent\n extents map[struct{kind,path string;off,n uint64}]OCDBTSelectedExtent\n}')
rep('if o.MaxMetadataBytes < 18', 'if o.MaxRows<1||o.MaxNodes<1{return o,ocPlanErr("invalid budget")};if o.MaxExtents==0{if o.MaxRows>math.MaxInt-o.MaxNodes{return o,ocPlanErr("extent budget overflow")};o.MaxExtents=o.MaxRows+o.MaxNodes};if o.MaxExtents<1{return o,ocPlanErr("extent budget")}\n if o.MaxMetadataBytes < 18')
rep('func (d *ocPlanDB) frame(r ocPlanRef, magic uint32)', '''func(d *ocPlanDB) extent(r ocPlanRef,kind,digest string)(OCDBTSelectedExtent,error){
 _,size,e:=d.a.open(r.file);if e!=nil{return OCDBTSelectedExtent{},e};if size<0||r.off>uint64(size)||r.n>uint64(size)-r.off{return OCDBTSelectedExtent{},ocPlanErr("extent exceeds file")}
 return OCDBTSelectedExtent{Kind:kind,Path:r.file,Offset:r.off,Length:r.n,FileSize:uint64(size),SHA256:digest},nil
}
func(d *ocPlanDB) addExtent(x OCDBTSelectedExtent)error{
 if !d.o.IncludeExtents{return nil};k:=struct{kind,path string;off,n uint64}{x.Kind,x.Path,x.Offset,x.Length}
 if old,ok:=d.extents[k];ok{if old!=x{return ocPlanErr("extent identity mismatch")};return nil}
 if len(d.extents)>=d.o.MaxExtents{return ocPlanErr("selected extent budget")};d.extents[k]=x;return nil
}
func (d *ocPlanDB) frame(r ocPlanRef, magic uint32)''')
rep('d.p.DecodedBytes += int64(len(b))\n\treturn &ocPlanCur{b: b}, nil','''d.p.DecodedBytes += int64(len(b))
 if d.o.IncludeExtents{
  kind:="";switch magic{case 0x0cdb3a2a:kind="manifest";case 0x0cdb1234:kind="versionnode";case 0x0cdb20de:kind="btreenode";default:return nil,ocPlanErr("unknown extent kind")}
  x,e:=d.extent(r,kind,fmt.Sprintf("%x",sha256.Sum256(raw)));if e!=nil{return nil,e}
  if kind=="versionnode"{if old,ok:=d.frameInfo[r];ok&&old!=x{return nil,ocPlanErr("version extent mismatch")};d.frameInfo[r]=x}else{if e=d.addExtent(x);e!=nil{return nil,e}}
 }
 return &ocPlanCur{b: b}, nil''')
s=s.replace('parents []string)', 'parents []ocPlanRef)')
rep('append(slices.Clone(parents), refs[i].file)', 'append(slices.Clone(parents), refs[i])')
rep('v.SHA256 = fmt.Sprintf("%x", h.Sum(nil))\n\t\t\t}', 'v.SHA256 = fmt.Sprintf("%x", h.Sum(nil))\n\t\t\t}\n if d.o.IncludeExtents{x,e:=d.extent(ref,"value",v.SHA256);if e!=nil{return s,e};if e=d.addExtent(x);e!=nil{return s,e}}')
rep('d := &ocPlanDB{a: a, o: o, versions: map[uint64]ocPlanVersion{}, files: map[string]bool{}}','d := &ocPlanDB{a: a, o: o, versions: map[uint64]ocPlanVersion{}, files: map[string]bool{}}\n if o.IncludeExtents{d.frameInfo=map[ocPlanRef]OCDBTSelectedExtent{};d.extents=map[struct{kind,path string;off,n uint64}]OCDBTSelectedExtent{}}')
rep('for _, p := range v.parents {\n\t\td.files[p] = true\n\t}', 'for _, p := range v.parents {\n d.files[p.file]=true;if o.IncludeExtents{x,ok:=d.frameInfo[p];if !ok{return nil,ocPlanErr("selected version extent missing")};if e=d.addExtent(x);e!=nil{return nil,e}}\n }')
rep('d.p.ValuesHashed = o.HashValues\n\treturn &d.p, nil','''d.p.ValuesHashed = o.HashValues
 if o.IncludeExtents{
  for _,x:=range d.extents{d.p.Extents=append(d.p.Extents,x)}
  slices.SortFunc(d.p.Extents,func(a,b OCDBTSelectedExtent)int{return cmp.Or(strings.Compare(a.Path,b.Path),cmp.Compare(a.Offset,b.Offset),cmp.Compare(a.Length,b.Length),strings.Compare(a.Kind,b.Kind))})
  d.p.ExtentsHashed=true;var last string;var end uint64
  for _,x:=range d.p.Extents{if x.SHA256==""{d.p.ExtentsHashed=false};var e error;d.p.AtomicExtentBytes,e=ocPlanAdd(d.p.AtomicExtentBytes,x.Length);if e!=nil{return nil,e};if x.Path!=last{last=x.Path;end=0};z:=x.Offset+x.Length;if z>end{d.p.ExtentBytes,e=ocPlanAdd(d.p.ExtentBytes,z-max(end,x.Offset));if e!=nil{return nil,e};end=z}}
 }
 return &d.p,nil''')
rep('f.BoolVar(&o.HashValues, "hash-values", false, "hash complete selected indirect values")','f.BoolVar(&o.HashValues, "hash-values", false, "hash complete selected indirect values")\n f.BoolVar(&o.IncludeExtents,"extents",false,"include selected original physical extent receipt")\n f.IntVar(&o.MaxExtents,"max-extents",0,"selected extent count budget")')
assert 'parents []string' not in s
formatted=subprocess.run(['/tmp/zs-go1275/go/bin/gofmt'],input=('package main\n'+s).encode(),capture_output=True,check=True).stdout.decode()
assert formatted.startswith('package main\n\n')
s=formatted[len('package main\n\n'):]
Path('studies/5253/native.inc').write_text(s)
assert base.count(old)==1
new=base.replace(old,s,1);Path(sys.argv[2]).write_text(new)
r=subprocess.run(['diff','-u','--label','a/zeros3.go',sys.argv[1],'--label','b/zeros3.go',sys.argv[2]],capture_output=True);assert r.returncode==1;Path('studies/5253/native.patch').write_bytes(r.stdout)

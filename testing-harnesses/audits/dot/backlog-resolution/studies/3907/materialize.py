from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=old
a=s.index('func VerifyVolumeRangeProof(');b=s.index('\ntype volumeRangeProof struct',a)
h=s[a:b]
start=h.index('\tout := make([][]byte, 0, len(q))')
parser=h[:start].replace('func VerifyVolumeRangeProof(', 'func openVolumeRangeProof(',1).replace('([][]byte, error) {','(*volumeRangeProof, error) {',1)+'\treturn p,nil\n}\n\n'
api='''func VerifyVolumeRangeProof(vol string,gen uint64,commit [32]byte,q []VolumeProofRange,wire []byte,maxWire,maxOutput int64)([][]byte,error){
 p,e:=openVolumeRangeProof(vol,gen,commit,q,wire,maxWire,maxOutput);if e!=nil{return nil,e}
 out:=make([][]byte,0,len(q));for _,r:=range q{v,e:=p.read(r.Off,r.Len);if e!=nil{return nil,e};out=append(out,v)}
 return out,nil
}

// VolumeProofExtent is an allocated state in a verified selected byte range.
// Gaps are holes; Zero distinguishes explicitly allocated zeros from data.
// Off and Len are clipped to the requested range and EOF, and can be unaligned.
type VolumeProofExtent struct{Off,Len int64;Zero bool}
type VolumeProofState struct{Data []byte;Extents []VolumeProofExtent}

// VerifyVolumeRangeProofState adds the exact requested allocation-state spans
// to the original logical byte result, using the same canonical proof. It
// proves native logical allocation state only, not physical disk residency,
// host sparse-file layout or unrequested map completeness. Budget semantics
// are unchanged and do not constitute a total RSS bound.
func VerifyVolumeRangeProofState(vol string,gen uint64,commit [32]byte,q []VolumeProofRange,wire []byte,maxWire,maxOutput int64)([]VolumeProofState,error){
 p,e:=openVolumeRangeProof(vol,gen,commit,q,wire,maxWire,maxOutput);if e!=nil{return nil,e}
 out:=make([]VolumeProofState,0,len(q));for _,r:=range q{v,x,e:=p.readState(r.Off,r.Len,true);if e!=nil{return nil,e};out=append(out,VolumeProofState{v,x})}
 return out,nil
}

'''
s=s[:a]+api+parser+s[b:]
a=s.index('func (p *volumeRangeProof) read(off, n int64)');b=s.index('\nfunc (r *VolumeReader) Root()',a)
h=s[a:b]
h=h.replace('func (p *volumeRangeProof) read(off, n int64) ([]byte, error) {','''func (p *volumeRangeProof) read(off,n int64)([]byte,error){b,_,e:=p.readState(off,n,false);return b,e}
func (p *volumeRangeProof) readState(off,n int64,want bool)([]byte,[]VolumeProofExtent,error){''')
h=h.replace('return nil, fmt.Errorf("range")','return nil,nil,fmt.Errorf("range")').replace('return nil, e','return nil,nil,e')
h=h.replace('out := make([]byte, n)','out:=make([]byte,n);var states []VolumeProofExtent')
needle='\t\tif r.kind == volData {'
assert h.count(needle)==1
h=h.replace(needle,'''if want&&r.kind!=volHole{
 zero:=r.kind==volZero
 if j:=len(states)-1;j>=0&&states[j].Zero==zero&&states[j].Off+states[j].Len==at{states[j].Len+=k}else{states=append(states,VolumeProofExtent{at,k,zero})}
 }
'''+needle)
h=h.replace('return out, nil','return out,states,nil')
s=s[:a]+h+s[b:]
a=s.index('// VolumeProofRange is an ordered');b=s.index('func (r *VolumeReader) Root()',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))

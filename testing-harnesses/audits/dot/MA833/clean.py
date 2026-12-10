from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repGTApplyDelta(');b=s.index('// Port source:',a);z=s[a:b]
old='func repGTApplyDelta(base, d []byte, maxOut int64) ([]byte, error) {'
new='''func repGTApplyDelta(base,d []byte,maxOut int64)([]byte,error){
 return repGTApplyDeltaInto(base,d,maxOut,nil)
}
// repGTApplyDeltaInto may overwrite only caller-owned scratch that does not alias either input.
func repGTApplyDeltaInto(base,d []byte,maxOut int64,out []byte)([]byte,error){'''
assert z.count(old)==1;z=z.replace(old,new)
old='out := make([]byte, 0, tgt)'
assert z.count(old)==1;z=z.replace(old,'if out==nil || uint64(cap(out))<tgt{out=make([]byte,0,tgt)}else{out=out[:0]}')
s=s[:a]+z+s[b:]
a=s.index('func (p *repGTPack) Resolve(');b=s.index('// Object materialises',a);z=s[a:b]
needle='var stack []frame'
assert z.count(needle)==1
z=z.replace(needle,needle+'\n var leaf []byte')
old='''			out, err := repGTApplyDelta(f.payload, d, lim.MaxObjectSize)
			if err != nil {
				return st, err
			}'''
new='''			// Registration hashes every output. Borrow storage only when neither
			// the offset graph nor a still-pending reference can retain it.
			var out []byte
			if tgt<=256<<10 && len(ofsKids[k])==0 && len(refWait)==0 {
				out,err=repGTApplyDeltaInto(f.payload,d,lim.MaxObjectSize,leaf)
				if err==nil{leaf=out[:0]}
			}else{
				out,err=repGTApplyDelta(f.payload,d,lim.MaxObjectSize)
			}
			if err != nil {
				return st, err
			}'''
assert z.count(old)==1;z=z.replace(old,new)
p.unlink();p.write_text(s[:a]+z+s[b:])

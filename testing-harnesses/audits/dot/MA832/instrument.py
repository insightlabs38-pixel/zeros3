from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repGTApplyDelta(');b=s.index('// Port source:',a);z=s[a:b]
old='func repGTApplyDelta(base, d []byte, maxOut int64) ([]byte, error) {'
new='''func repGTApplyDelta(base,d []byte,maxOut int64)([]byte,error){
 return ma832ApplyDeltaInto(base,d,maxOut,nil)
}
func ma832ApplyDeltaInto(base, d []byte, maxOut int64, out []byte) ([]byte,error){'''
assert z.count(old)==1;z=z.replace(old,new)
old='out := make([]byte, 0, tgt)'
assert z.count(old)==1;z=z.replace(old,'''if uint64(cap(out))<tgt{out=make([]byte,0,tgt)}else{out=out[:0]}''')
s=s[:a]+z+s[b:]
a=s.index('func (p *repGTPack) Resolve(');b=s.index('// Object materialises',a);z=s[a:b]
needle='var stack []frame'
assert z.count(needle)==1;z=z.replace(needle,needle+'\n var program bytes.Buffer\n var leaf []byte')
old='''			d, err := p.Inflate(k)
			if err != nil {
				return st, err
			}'''
new='''			var d []byte
			var err error
			if ma832Mode&1!=0 && ke.Size<=256<<10{
				program.Reset()
				program.Grow(int(min(ke.Size,(ke.ZEnd-ke.ZOff)*1032+64)))
				err=p.InflateTo(k,&program)
				d=program.Bytes()
				if ma832Count{ma832ProgramUses++}
			}else{
				d,err=p.Inflate(k)
			}
			if err != nil {
				return st, err
			}'''
assert z.count(old)==1;z=z.replace(old,new)
old='''			out, err := repGTApplyDelta(f.payload, d, lim.MaxObjectSize)
			if err != nil {
				return st, err
			}'''
new='''			var out []byte
			useLeaf:=ma832Mode&2!=0 && tgt<=256<<10 && len(ofsKids[k])==0 && len(refWait)==0
			if useLeaf{
				out,err=ma832ApplyDeltaInto(f.payload,d,lim.MaxObjectSize,leaf)
				if err==nil{leaf=out[:0]}
				if ma832Count{ma832LeafUses++}
			}else{
				out,err=repGTApplyDelta(f.payload,d,lim.MaxObjectSize)
			}
			if err != nil {
				return st, err
			}'''
assert z.count(old)==1;z=z.replace(old,new)
p.unlink();p.write_text(s[:a]+'var ma832Mode,ma832ProgramUses,ma832LeafUses int\nvar ma832Count bool\n\n'+z+s[b:])

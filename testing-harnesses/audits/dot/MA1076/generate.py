from pathlib import Path
p=Path(__file__).resolve().parent
# Apply atop MA1071's generated probe; MA1076 runs only isolated modes 0, 2, 8.
s=(p.parent/'ma1071/src/zeros3.go').read_text()
a=s.index('func hcLz4z3DecodeTraceH(')
b=s.index('// extLen reads',a)
q=s[a:b]
sig=q[:q.index('{')+1]
o=sig
n=sig+'''
 return hcLz4z3DecodeScratchH(block,hist,want,lim,trace,nil)
}
func hcLz4z3DecodeScratchH(block,hist []byte,want int,lim hcLz4z3Limits,trace bool,scratch []hcLz4z3Seq)([]byte,[]hcLz4z3Seq,error){
'''
assert q.count(o)==1
q=q.replace(o,n,1)
assert q.count('var seqs []hcLz4z3Seq')==1
q=q.replace('var seqs []hcLz4z3Seq','seqs := scratch[:0]',1)
s=s[:a]+q+s[b:]
o='type repPQCompressor struct {'
assert s.count(o)==1
s=s.replace(o,o+'\n ma1076LZ4Scratch []hcLz4z3Seq',1)
a=s.index('func (c *repPQCompressor) Analyze(')
b=s.index('// replayBrotliStream',a)
q=s[a:b]
o='body, seqs, err := hcLz4z3Decode(payload, int(want), hcLz4z3Limits{MaxDecoded: int(c.lim.MaxPage)})'
n='''var scratch []hcLz4z3Seq
        if ma1071Mode.Load()==8 {scratch=c.ma1076LZ4Scratch}
        body, seqs, err := hcLz4z3DecodeScratchH(payload,nil,int(want),hcLz4z3Limits{MaxDecoded:int(c.lim.MaxPage)},true,scratch)
        // The recipe is consumed synchronously by Replay and Marshal. No returned record borrows seqs.
        if ma1071Mode.Load()==8&&cap(seqs)<=4096&&len(seqs)>0 {
         c.ma1076LZ4Scratch=seqs[:0]
        }'''
assert q.count(o)==1
s=s[:a]+q.replace(o,n,1)+s[b:]
(p/'src'/'zeros3.go').write_text(s)

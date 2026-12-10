from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func hcLz4z3DecodeH(');b=s.index('// extLen reads',a)
q=s[a:b]
o='''func hcLz4z3DecodeH(block, hist []byte, want int, lim hcLz4z3Limits) ([]byte, []hcLz4z3Seq, error) {'''
assert q.count(o)==1
q=q.replace(o,o+'''
 return hcLz4z3DecodeTraceH(block,hist,want,lim,true)
}
func hcLz4z3DecodeTraceH(block, hist []byte, want int, lim hcLz4z3Limits,trace bool) ([]byte, []hcLz4z3Seq, error) {
 bulk:=ma1071Mode.Load()&1!=0
''',1)
q=q.replace('var seqs []hcLz4z3Seq','var seqs []hcLz4z3Seq\n parsed:=0',1)
q=q.replace('if len(seqs) >= lim.MaxSeqs {','if parsed >= lim.MaxSeqs {',1)
q=q.replace('if ip == len(block) {','parsed++\n\t\tif ip == len(block) {',1)
q=q.replace('seqs = append(seqs, hcLz4z3Seq{Lit: lit})','if trace {seqs = append(seqs, hcLz4z3Seq{Lit: lit})}',1)
q=q.replace('seqs = append(seqs, hcLz4z3Seq{Lit: lit, Match: ml, Off: off})','if trace {seqs = append(seqs, hcLz4z3Seq{Lit: lit, Match: ml, Off: off})}',1)
o='''		} else {
			for i := 0; i < ml; i++ { // overlapping copy repeats the last 'off' bytes'''
n='''        } else if bulk && ml>=8 {
          at:=len(out)
          out=append(out,out[at-off:at]...)
          for have:=off;have<ml;{
           k:=min(have,ml-have)
           out=append(out,out[at:at+k]...);have+=k
          }
		} else {
			for i := 0; i < ml; i++ { // overlapping copy repeats the last 'off' bytes'''
assert q.count(o)==1
s=s[:a]+q.replace(o,n,1)+s[b:]
o='''type hcBrotliz3Trace struct {'''
assert s.count(o)==1
s=s.replace(o,o+'\n ma1071NoCommands bool',1)
s=s.replace('if tr != nil && len(tr.Cmds) < hcBrotliz3_maxTraceCmds {','if tr != nil && !tr.ma1071NoCommands && len(tr.Cmds) < hcBrotliz3_maxTraceCmds {',1)
o='''type repPQCompressor struct {
	Codec int'''
assert s.count(o)==1
s=s.replace(o,o+'\n ma1071LZ4Streak,ma1071BRStreak uint8',1)
a=s.index('func (c *repPQCompressor) Analyze(');b=s.index('// replayBrotliStream',a)
q=s[a:b]
o='''		body, seqs, err := hcLz4z3Decode(payload, int(want), hcLz4z3Limits{MaxDecoded: int(c.lim.MaxPage)})'''
n='''        if ma1071Mode.Load()&2!=0&&c.ma1071LZ4Streak>=2 {
         if b,_,e:=hcLz4z3DecodeTraceH(payload,nil,int(want),hcLz4z3Limits{MaxDecoded:int(c.lim.MaxPage)},false);e==nil {
          if z,ok:=hcLz4z3PredictBlock(hcLz4z3PredDefault,b,1);ok&&bytes.Equal(z,payload) {
           ma1071FastL.Add(1)
           return b,repPQCompRec{ID:repPQCompLZ4Def},nil
          }
         }
         c.ma1071LZ4Streak=0;ma1071MissL.Add(1)
        }
'''+o
assert q.count(o)==1
q=q.replace(o,n,1)
o='''				return body, repPQCompRec{ID: p.comp}, nil // inline id: no recipe member'''
n='''                if p.id==hcLz4z3PredDefault {
                 if c.ma1071LZ4Streak<2 {c.ma1071LZ4Streak++}
                }else{c.ma1071LZ4Streak=0}
'''+o
assert q.count(o)==1
q=q.replace(o,n,1).replace('rc := hcLz4z3Analyze(body, seqs, true)','c.ma1071LZ4Streak=0\n\t\trc := hcLz4z3Analyze(body, seqs, true)',1)
o='''		body, tr, err := hcBrotliz3DecodeTrace(payload, int(want))'''
n='''        if ma1071Mode.Load()&4!=0&&c.ma1071BRStreak>=2&&c.brLast>0&&!repPQbrStreamOnly&&payload[0]&0xF==0xB {
         if b,e:=hcBrotliz3_decode(payload,int(want),&hcBrotliz3Trace{ma1071NoCommands:true});e==nil&&int64(len(b))==want {
          if z,e:=hcBrotliz3Encode(b,c.brLast,22);e==nil&&bytes.Equal(z,payload) {
           ma1071FastB.Add(1);c.brMiss=0
           return b,repPQCompRec{ID:uint8(repPQCompBrotli5+c.brLast-5)},nil
          }
         }
         c.ma1071BRStreak=0;ma1071MissB.Add(1)
        }
'''+o
assert q.count(o)==1
q=q.replace(o,n,1)
o='''					c.brLast, c.brMiss = q, 0'''
assert q.count(o)==1
q=q.replace(o,'''                    if c.ma1071BRStreak<2{c.ma1071BRStreak++}
'''+o,1).replace('if r, ok := hcBrotliz3Derive(payload, body, tr, c.brLast); ok {','c.ma1071BRStreak=0\n\t\tif r, ok := hcBrotliz3Derive(payload, body, tr, c.brLast); ok {',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])

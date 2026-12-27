from pathlib import Path
base=Path('/tmp/zs-base223/zeros3.go').read_text();s=base
d=Path('/tmp/zs-resume/studies/2190')
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
# Preserve one recipe parser and exactly its existing retained sequence/error semantics.
rep('''func hcLz4z3Unmarshal(b []byte, lim hcLz4z3Limits) (hcLz4z3Recipe, int, error) {
	lim = lim.norm()''','''func hcLz4z3Unmarshal(b []byte, lim hcLz4z3Limits) (hcLz4z3Recipe, int, error) {
	return hcLz4z3_unmarshal(b,lim,true)
}
func hcLz4z3_unmarshal(b []byte,lim hcLz4z3Limits,keep bool)(hcLz4z3Recipe,int,error){
	lim = lim.norm()''')
rep('''		r.Seqs = make([]hcLz4z3Seq, n)
		for k := range r.Seqs {
			l, ok := uv()''','''		if keep{r.Seqs = make([]hcLz4z3Seq, n)}
		for k:=uint64(0);k<n;k++{
			l, ok := uv()''')
rep('''			r.Seqs[k].Lit = int(l)
			if k == len(r.Seqs)-1 {''','''			if keep{r.Seqs[k].Lit = int(l)}
			if k == n-1 {''')
rep('''			r.Seqs[k].Match, r.Seqs[k].Off = int(m)+hcLz4z3_minMatch, int(o)''','''			if keep{r.Seqs[k].Match, r.Seqs[k].Off = int(m)+hcLz4z3_minMatch, int(o)}''')
# Add independent previous-window predictor exact from2166. Preserve full old
# Next for the writer and fallback HC frames.
p=Path('/tmp/zs-resume/studies/2166/stock_oracle_test.go').read_text()
code=p[p.index('func (l *hcLz4z3Linked) nextWindow2166'):].replace('nextWindow2166','nextWindow')
i=s.index('// linkRun replays the linked predictor lazily')
s=s[:i]+'// nextWindow is the absolute-offset fast predictor over the last maximum\n// match history plus the current block (references2166/2167).\n'+code+'\n'+s[i:]
scan='''// linkedFrameProfile reads only metadata in a disposable cursor. A frame
// with unsupported or changing profiles or invalid metadata retains the
// original replay, including its output/error ordering.
func hcLz4z3_linkedFrameProfile(r hcLz4z3_rd,d hcLz4z3_descriptor,nb uint64,lim hcLz4z3Limits)(pred,accel,last int,ok bool){
	last=-1;var size uint64
	for i:=uint64(0);i<nb;i++{
		tag,e:=r.take(1);if e!=nil||tag[0]>3||tag[0]&2!=0&&!d.bcks{return 0,0,-1,false}
		n,e:=r.uv(uint64(d.bmax));if e!=nil{return 0,0,-1,false}
		if n>uint64(lim.MaxDecoded)-size||size+n>math.MaxUint32{return 0,0,-1,false};size+=n
		if tag[0]&1==0{
			rc,k,e:=hcLz4z3_unmarshal(r.b[r.i:],lim,false);if e!=nil{return 0,0,-1,false};r.i+=k
			if hcLz4z3_isLinkPred(rc){
				if rc.Pred!=hcLz4z3PredLinkPrefix&&rc.Pred!=hcLz4z3PredLinkExt||rc.Accel<1||rc.Accel>65537{return 0,0,-1,false}
				if pred!=0&&(rc.Pred!=pred||rc.Accel!=accel){return 0,0,-1,false}
				pred,accel,last=rc.Pred,rc.Accel,int(i)
			}
		}
		if tag[0]&2!=0{if _,e=r.take(4);e!=nil{return 0,0,-1,false}}
	}
	return pred,accel,last,true
}

'''
i=s.index('func hcLz4z3_replayFrame(');s=s[:i]+scan+s[i:]
# Reuse the existing independently qualified incremental checksum helper from1881
# only within new bounded linked path; do not count separate independent optimization.
p=Path('/tmp/zs-resume/studies/1881/modified.go.txt').read_text()
helper=p[p.index('// Incremental xxHash32 preserves'):p.index('// =============================================================================',p.index('type hcLz4z3_xxh32State struct'))]
i=s.index('// =============================================================================\n// 16j. Pack protection sets')
s=s[:i]+helper+s[i:]
rep('''	var content []byte
	var lr hcLz4z3_linkRun
	for i := uint64(0); i < nb; i++ {''','''	var content []byte
	var lr hcLz4z3_linkRun
	var bounded bool
	var fast *hcLz4z3Linked
	last:=-1
	if !d.indep{pred,accel,end,ok:=hcLz4z3_linkedFrameProfile(*r,d,nb,lim);bounded,last=ok,end
		if bounded&&pred!=0{fast=&hcLz4z3Linked{Ext:pred==hcLz4z3PredLinkExt,Accel:accel}}
	}
	var frameBytes int64
	checksum:=hcLz4z3_newXXH32(0)
	for i := uint64(0); i < nb; i++ {''')
rep('''		if int64(len(content))+int64(n) > int64(lim.MaxDecoded) {
			return hcLz4z3ErrLimit
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(plain, p); err != nil {
			return hcLz4z3_recipeErr("payload ended inside a block: %v", err)
		}
		var blk []byte
		sz := uint32(n)
		start := len(content)
		content = append(content, p...)
		lr.ends = append(lr.ends, len(content))''','''		if frameBytes+int64(n) > int64(lim.MaxDecoded) {
			return hcLz4z3ErrLimit
		}
		start := len(content)
		var p []byte
		if bounded {content=slices.Grow(content,int(n));content=content[:start+int(n)];p=content[start:]}else{p=make([]byte,n)}
		if _, err := io.ReadFull(plain, p); err != nil {
			return hcLz4z3_recipeErr("payload ended inside a block: %v", err)
		}
		var blk []byte
		sz := uint32(n)
		var predicted []hcLz4z3Seq
		predOK:=false
		if bounded{
			if fast!=nil&&int(i)<=last{predicted,predOK=fast.nextWindow(content,int(frameBytes)-start,int(frameBytes)+int(n))}
			if d.ccks{checksum.add(p)}
		}else{content=append(content,p...);lr.ends=append(lr.ends,len(content))}
		frameBytes+=int64(n)''')
rep('''				if sq, err = lr.seqs(content, int(i), rc); err != nil {
					return err
				}''','''				if bounded{
					if !predOK{return hcLz4z3_recipeErr("linked predictor overflows the block budget")}
					sq=predicted
					if rc.Kind==hcLz4z3KindHybrid{
						if rc.Prefix>len(sq){return hcLz4z3_recipeErr("prefix %d beyond %d predicted sequences",rc.Prefix,len(sq))}
						sq=append(append([]hcLz4z3Seq(nil),sq[:rc.Prefix]...),rc.Seqs...)
					}
				}else if sq, err = lr.seqs(content, int(i), rc); err != nil {
					return err
				}''')
rep('''		*total += int64(n)
	}
	if err := hcLz4z3_put(w, []byte{0, 0, 0, 0});''','''		*total += int64(n)
		if bounded{keep:=min(len(content),hcLz4z3_maxOff);copy(content,content[len(content)-keep:]);content=content[:keep]}
	}
	if err := hcLz4z3_put(w, []byte{0, 0, 0, 0});''')
rep('''	case 1:
		c = hcLz4z3XXH32(content, 0)
	case 2:''','''	case 1:
		if bounded{c=checksum.sum32()}else{c=hcLz4z3XXH32(content,0)}
	case 2:''')
(d/'modified.go').write_text(s)
# Stock oracle exact source-derived earlier replay. Existing parser's retained
# mode is unchanged and used by both arms.
a=base[base.index('func hcLz4z3ReplayFrames('):base.index('// LZ4HC reference encoder',base.index('func hcLz4z3ReplayFrames('))]
a=a.replace('hcLz4z3ReplayFrames(', 'stockReplayFrames2190(').replace('hcLz4z3_replayFrame(', 'stockReplayFrame2190(')
(d/'stock_oracle_test.go').write_text('package main\nimport("encoding/binary";"io")\n'+a)

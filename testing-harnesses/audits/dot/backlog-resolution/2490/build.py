import pathlib,sys,subprocess
d=pathlib.Path(__file__).parent;w=d.parent
base=pathlib.Path(sys.argv[1]).read_text();s=base
def one(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b,1)
# Absolute HC predictor source addressing exactly as the independent reference.
r=(w/'2485/stock_oracle_test.go').read_text()
for a,b in [('hcState2485','hcLz4z3_hcState'),('hcRun2485','hcLz4z3_hcRun'),('hcOpt2485','hcLz4z3_hcOptSeqs'),('hcLinked2485','hcLz4z3HCLinked')]:r=r.replace(a,b)
def replace_region(a,b,new):
 global s
 i=s.index(a);j=s.index(b,i);s=s[:i]+new+s[j:]
i=r.index('type hcLz4z3_hcState');j=r.index('func hcLz4z3_hcRun',i)
replace_region('type hcLz4z3_hcState struct {','// HCSeqs returns',r[i:j]+'\n')
i=r.index('func hcLz4z3_hcRun');j=r.index('func hcLz4z3_hcOptSeqs',i)
f=r[i:j].replace('if !cont {','if !cont {\n h.base=0',1)
replace_region('func hcLz4z3_hcRun(','\nconst (\n\thcLz4z3_repUntested',f+'\n')
i=r.index('func hcLz4z3_hcOptSeqs');j=r.index('type hcLz4z3HCLinked',i)
replace_region('func hcLz4z3_hcOptSeqs(','// Linked-block predictors',r[i:j]+'\n')
# Existing normal linked caller stays on absolute zero-base source.
i=s.index('func (l *hcLz4z3HCLinked) Next(');j=s.index('\n}\n',i)+2;f=s[i:j];q='\tstart := l.pos';assert f.count(q)==1;f=f.replace(q,q+'\n l.h.base=0',1);s=s[:i]+f+s[j:]
i=r.index('func (l *hcLz4z3HCLinked) Next(');f=r[i:].replace('Next(content []byte, base, end int)','nextWindow(content []byte, base, end int)',1)
q='\tcont := l.h != nil';assert f.count(q)==1
f=f.replace(q,'''    startAbs:=l.pos
    needBase:=max(0,startAbs-(1<<16))
    if l.h!=nil&&!l.Ext{needBase=min(needBase,int(l.h.next-hcLz4z3_hcStart))}
    if base<0||base>needBase||end<startAbs||len(content)!=end-base||uint64(end)>math.MaxUint32-hcLz4z3_hcStart{return nil,false}
'''+q,1)
one('func hcLz4z3_newLinker(pred, accel int) (hcLz4z3_linker, error) {','// nextWindow retains the actual uninserted lag as well as the match window.\n'+f+'\nfunc hcLz4z3_newLinker(pred, accel int) (hcLz4z3_linker, error) {')
# Existing exact parser has a nonretaining pass; same prospectively overlapping
# helper as independent fast replay #476, but this candidate only admits HC.
one('''func hcLz4z3Unmarshal(b []byte, lim hcLz4z3Limits) (hcLz4z3Recipe, int, error) {
	lim = lim.norm()''','''func hcLz4z3Unmarshal(b []byte, lim hcLz4z3Limits) (hcLz4z3Recipe, int, error) {
	return hcLz4z3_unmarshal(b,lim,true)
}
func hcLz4z3_unmarshal(b []byte,lim hcLz4z3Limits,keep bool)(hcLz4z3Recipe,int,error){
	lim = lim.norm()''')
one('''		r.Seqs = make([]hcLz4z3Seq, n)
		for k := range r.Seqs {
			l, ok := uv()''','''		if keep{r.Seqs = make([]hcLz4z3Seq, n)}
		for k:=uint64(0);k<n;k++{
			l, ok := uv()''')
one('''			r.Seqs[k].Lit = int(l)
			if k == len(r.Seqs)-1 {''','''			if keep{r.Seqs[k].Lit = int(l)}
			if k == n-1 {''')
one('''			r.Seqs[k].Match, r.Seqs[k].Off = int(m)+hcLz4z3_minMatch, int(o)''','''			if keep{r.Seqs[k].Match, r.Seqs[k].Off = int(m)+hcLz4z3_minMatch, int(o)}''')
scan='''// A disposable nonretaining metadata pass admits only one valid HC linked
// profile. Every non-final block reaches the ordinary HC insertion step;
// unusual small-block chains, fast and all-explicit frames retain stock.
func hcLz4z3_hcFrameProfile(r hcLz4z3_rd,d hcLz4z3_descriptor,nb uint64,lim hcLz4z3Limits)(pred,accel,last int,ok bool){
 last=-1;var size uint64
 for i:=uint64(0);i<nb;i++{
  tag,e:=r.take(1);if e!=nil||tag[0]>3||tag[0]&2!=0&&!d.bcks{return 0,0,-1,false}
  n,e:=r.uv(uint64(d.bmax));if e!=nil{return 0,0,-1,false}
  if i+1<nb&&n<hcLz4z3_mfLimit+1{return 0,0,-1,false}
  if n>uint64(lim.MaxDecoded)-size||size+n>math.MaxUint32-hcLz4z3_hcStart{return 0,0,-1,false};size+=n
  if tag[0]&1==0{
   rc,k,e:=hcLz4z3_unmarshal(r.b[r.i:],lim,false);if e!=nil{return 0,0,-1,false};r.i+=k
   if hcLz4z3_isLinkPred(rc){
    if rc.Pred!=hcLz4z3PredLinkHC&&rc.Pred!=hcLz4z3PredLinkHCExt||hcLz4z3HCAttempts(rc.Accel)==0{return 0,0,-1,false}
    if pred!=0&&(rc.Pred!=pred||rc.Accel!=accel){return 0,0,-1,false}
    pred,accel,last=rc.Pred,rc.Accel,int(i)
   }
  }
  if tag[0]&2!=0{if _,e=r.take(4);e!=nil{return 0,0,-1,false}}
 }
 return pred,accel,last,pred!=0
}
'''
one('func hcLz4z3_replayFrame(w io.Writer, r *hcLz4z3_rd, plain io.Reader, lim hcLz4z3Limits, total *int64) error {',scan+'\nfunc hcLz4z3_replayFrame(w io.Writer, r *hcLz4z3_rd, plain io.Reader, lim hcLz4z3Limits, total *int64) error {')
p=(w/'1881/modified.go.txt').read_text()
helper=p[p.index('// Incremental xxHash32 preserves'):p.index('// =============================================================================',p.index('type hcLz4z3_xxh32State struct'))]
one('// =============================================================================\n// 16j. Pack protection sets',helper+'// =============================================================================\n// 16j. Pack protection sets')
one('''	var content []byte
	var lr hcLz4z3_linkRun
	for i := uint64(0); i < nb; i++ {''','''	var content []byte
	var lr hcLz4z3_linkRun
	var bounded bool
	var hc *hcLz4z3HCLinked
	last:=-1
	if !d.indep{pred,accel,end,ok:=hcLz4z3_hcFrameProfile(*r,d,nb,lim);bounded,last=ok,end
		if bounded{hc=&hcLz4z3HCLinked{Ext:pred==hcLz4z3PredLinkHCExt,Level:accel}}
	}
	var frameBytes int64
	checksum:=hcLz4z3_newXXH32(0)
	for i := uint64(0); i < nb; i++ {''')
one('''		if int64(len(content))+int64(n) > int64(lim.MaxDecoded) {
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
			if int(i)<=last{predicted,predOK=hc.nextWindow(content,int(frameBytes)-start,int(frameBytes)+int(n))}
			if d.ccks{checksum.add(p)}
		}else{content=append(content,p...);lr.ends=append(lr.ends,len(content))}
		frameBytes+=int64(n)''')
one('''				if sq, err = lr.seqs(content, int(i), rc); err != nil {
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
one('''		*total += int64(n)
	}
	if err := hcLz4z3_put(w, []byte{0, 0, 0, 0});''','''		*total += int64(n)
        if bounded{
            keep:=min(len(content),1<<16)
            // A long match can leave the insertion cursor well behind the
            // next block. Retain exactly that outstanding contiguous source;
            // external dictionary mode already clamps its native cursor.
            if int(i)<last&&!hc.Ext&&hc.h!=nil{
                keep=max(keep,min(len(content),int(frameBytes)-int(hc.h.next-hcLz4z3_hcStart)))
            }
            copy(content,content[len(content)-keep:]);content=content[:keep]
        }
	}
	if err := hcLz4z3_put(w, []byte{0, 0, 0, 0});''')
one('''	case 1:
		c = hcLz4z3XXH32(content, 0)
	case 2:''','''	case 1:
		if bounded{c=checksum.sum32()}else{c=hcLz4z3XXH32(content,0)}
	case 2:''')
out=pathlib.Path(sys.argv[2]);out.write_text(s);subprocess.run(['gofmt','-w',str(out)],check=True)
a=base[base.index('func hcLz4z3ReplayFrames('):base.index('// LZ4HC reference encoder',base.index('func hcLz4z3ReplayFrames('))]
a=a.replace('hcLz4z3ReplayFrames(', 'stockReplayFrames2490(').replace('hcLz4z3_replayFrame(', 'stockReplayFrame2490(')
(d/'stock_oracle_test.go').write_text('package main\nimport("encoding/binary";"io")\n'+a)
subprocess.run(['gofmt','-w',str(d/'stock_oracle_test.go')],check=True)

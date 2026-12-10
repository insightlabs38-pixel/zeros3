from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
s=s.replace('type repZShistory struct {','type repZShistory struct {\n\tma796Hint int64',1)
old='	nb := make([]byte, keep, need+min(h.window, 16<<20)+4*repZSmaxBlock)'
new='''	c := need+min(h.window,16<<20)+4*repZSmaxBlock
	if h.ma796Hint>0{c=max(need,min(c,h.ma796Hint))}
	nb := make([]byte,keep,c)'''
assert s.count(old)==1;s=s.replace(old,new)
s=s.replace('type repZSOptions struct {','type repZSOptions struct {\n\tma796Hint int64',1)
a=s.index('func ma793ParseSized(');b=s.index('func (p *repZSparser)',a)
seg=s[a:b]
mark='	if err := p.run();'
assert seg.count(mark)==1;s=s[:a]+seg.replace(mark,'	p.hist.ma796Hint=opt.ma796Hint\n'+mark)+s[b:]
a=s.index('func repZSReplayObserved(');b=s.index('units :=',a)
old=s[a:b]
s=s[:a]+old+'''	return ma796ReplayObserved(w,s,unitStream,plain,after,0)
}
func ma796ReplayObserved(w io.Writer,s *repZSSkeleton,unitStream io.Reader,plain io.Reader,after func(rf *repZSreplayFrame,fi,bi int,start int64)error,hint int64)(int64,error){
	'''+s[b:]
i=s.index('func ma796ReplayObserved(');a=s.index('hist: repZShistory{window: fh.window}',i)
s=s[:a]+s[a:].replace('hist: repZShistory{window: fh.window}','hist: repZShistory{window: fh.window,ma796Hint:hint}',1)
a=s.index('func ma793Frame(');b=s.index('func repSSreplayZstdFrame(',a)
seg=s[a:b]
old='res, err := ma793ParseSized(bytes.NewReader(payload), &plain, &units, repZSOptions{repZSLimits: repSSzstdLimits(lim), NoSeqModel: explicit}, buf)'
new='''var hint int64
	if explicit && ma796Enabled { hint=want }
	res,err:=ma793ParseSized(bytes.NewReader(payload),&plain,&units,repZSOptions{repZSLimits:repSSzstdLimits(lim),NoSeqModel:explicit,ma796Hint:hint},buf)'''
assert seg.count(old)==1
seg=seg.replace(old,new).replace('repSSreplayZstdFrame(&out, recipe, plain.Bytes(), lim)','ma796ReplaySST(&out, recipe, plain.Bytes(), lim,hint)')
s=s[:a]+'var ma796Enabled bool\n\n'+seg+s[b:]
a=s.index('func repSSreplayZstdFrame(');b=s.index('func repSSanalyzeZstdBlock(',a)
seg=s[a:b]
mark='func repSSreplayZstdFrame(w io.Writer, recipe []byte, body []byte, lim repSSLimits) error {'
seg=seg.replace(mark,mark+'''
	return ma796ReplaySST(w,recipe,body,lim,0)
}
func ma796ReplaySST(w io.Writer,recipe []byte,body []byte,lim repSSLimits,hint int64) error{
''')
old='	_, err := repZSReplay(w, skel, bytes.NewReader(units), bytes.NewReader(body), repSSzstdLimits(lim))'
new='''	if hint>0 {
		s,err:=repZSUnmarshal(skel,repSSzstdLimits(lim))
		if err!=nil{return err}
		_,err=ma796ReplayObserved(w,s,bytes.NewReader(units),bytes.NewReader(body),nil,hint)
		return err
	}
'''+old
assert seg.count(old)==1
p.unlink();p.write_text(s[:a]+seg.replace(old,new)+s[b:])

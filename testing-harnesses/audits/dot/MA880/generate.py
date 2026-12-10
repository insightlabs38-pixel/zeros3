from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func repSSEncode(");j=s.index("// Port source:",i);a=s[i:j]
sig="func repSSEncode(r io.ReaderAt, size int64, opt repSSOptions, emit repSSEmit) ([]byte, repSSSizes, repSSStats, error) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return ma880Encode(r,size,opt,emit,0)
}

var ma880Mode atomic.Bool
var ma880Reused atomic.Int64
var ma880Detected atomic.Int64

func ma880Encode(r io.ReaderAt,size int64,opt repSSOptions,emit repSSEmit,interval int)([]byte,repSSSizes,repSSStats,error) {
""",1)
old='''		ri, err := repSSrestartInterval(r, size, t, lim)
		if err != nil {
			return nil, repSSSizes{}, st, err
		}'''
assert a.count(old)==1
a=a.replace(old,'''ri:=interval
 if ri==0 {
  var err error
  ri,err=repSSrestartInterval(r,size,t,lim)
  if err!=nil{return nil,repSSSizes{},st,err}
 }else{ma880Detected.Add(1)}''',1)
s=s[:i]+a+s[j:]
i=s.index("func repSSrestartInterval(");j=s.index("// Port source:",i);a=s[i:j]
old='''		dec, _, err := repSSDecodeBlock(rb, lim)
		if err != nil {
			return 0, err
		}
		lay, err := repSSWalkBlock(dec, lim, nil)
		if err != nil {
			return 0, err
		}
		if len(lay.RestartIdx) >= 2 {
			return lay.RestartIdx[1] - lay.RestartIdx[0], nil
		}'''
assert a.count(old)==1
a=a.replace(old,'''q,e:=ma880RestartFromBlock(rb,lim)
 if e!=nil || q>0 {return q,e}''',1)
a+='''func ma880RestartFromBlock(rb *repSSRawBlock,lim repSSLimits)(int,error) {
 dec,_,err:=repSSDecodeBlock(rb,lim)
 if err!=nil{return 0,err}
 lay,err:=repSSWalkBlock(dec,lim,nil)
 if err!=nil{return 0,err}
 if len(lay.RestartIdx)>=2 {return lay.RestartIdx[1]-lay.RestartIdx[0],nil}
 return 0,nil
}

'''
s=s[:i]+a+s[j:]
i=s.index("} else if k == repKindSST {",s.index("func (b *repBuilder) encodeStructured("));j=s.index("\n\t} else {",i);a=s[i:j]
old="\t\tfor _, h := range t.Blocks {"
assert a.count(old)==1
a=a.replace(old,"""repeat:=ma880Mode.Load()
  interval,visited:=0,int64(0)
  var restartErr error
"""+old,1)
old='''			if e := b.budget.inspect(n); e != nil {
				return nil, e
			}'''
assert a.count(old)==1
a=a.replace(old,old+"""
   if repeat && interval==0 && restartErr==nil {
    interval,restartErr=ma880RestartFromBlock(rb,lim)
    visited++
   }""",1)
old="raw, _, _, err := repSSEncode(src, size, repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: target, Max: 64 << 10}, Limits: lim}, emit)"
assert a.count(old)==1
a=a.replace(old,"""if repeat {
   if restartErr!=nil {return nil,restartErr}
   if interval==0 {interval=16}
   ma880Reused.Add(visited)
  }
  raw,_,_,err:=ma880Encode(src,size,repSSOptions{Form:repSSFormUKV,Cutter:&repSSHashCutter{Target:target,Max:64<<10},Limits:lim},emit,interval)""",1)
s=s[:i]+a+s[j:]
Path("ma880/src/zeros3.go").write_text(s)

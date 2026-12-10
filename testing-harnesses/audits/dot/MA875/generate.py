from pathlib import Path
s=Path("df63/zeros3.go").read_text()
i=s.index("func repSSEncode("); j=s.index("// Port source:",i);a=s[i:j]
sig="func repSSEncode(r io.ReaderAt, size int64, opt repSSOptions, emit repSSEmit) ([]byte, repSSSizes, repSSStats, error) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return ma875Encode(r,size,opt,emit,nil,nil)
}

var ma875Mode atomic.Int32
var ma875TableReuse atomic.Int64
var ma875DigestReuse atomic.Int64

func ma875Encode(r io.ReaderAt,size int64,opt repSSOptions,emit repSSEmit,t *repSSTable,digests *[]repSSID)([]byte,repSSSizes,repSSStats,error) {
""",1)
old='''	t, err := repSSOpen(r, size, lim)
	if err != nil {
		return nil, repSSSizes{}, st, err
	}'''
assert a.count(old)==1
a=a.replace(old,'''if t==nil {
 var err error
 t,err=repSSOpen(r,size,lim)
 if err!=nil {return nil,repSSSizes{},st,err}
 } else {ma875TableReuse.Add(1)}''',1)
old='''	if _, err := repSSParseRecipe(b, lim); err != nil {
		return nil, repSSSizes{}, st, err
	}'''
assert a.count(old)==1
a=a.replace(old,'''p,err:=repSSParseRecipe(b,lim)
 if err!=nil {return nil,repSSSizes{},st,err}
 if digests!=nil {*digests=p.Digests;ma875DigestReuse.Add(1)}''',1)
s=s[:i]+a+s[j:]
old='''		raw, _, _, err := repSSEncode(src, size, repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: target, Max: 64 << 10}, Limits: lim}, emit)
		if err != nil {
			return nil, err
		}
		pr, err := repSSParseRecipe(raw, lim)
		if err != nil {
			return nil, err
		}
		rec = raw
		ids = pr.Digests'''
assert s.count(old)==1
s=s.replace(old,'''mode:=ma875Mode.Load()
 var known *repSSTable
 if mode&1!=0 {known=t}
 var dst *[]repSSID
 if mode&2!=0 {dst=&ids}
 raw,_,_,err:=ma875Encode(src,size,repSSOptions{Form:repSSFormUKV,Cutter:&repSSHashCutter{Target:target,Max:64<<10},Limits:lim},emit,known,dst)
 if err!=nil{return nil,err}
 if dst==nil{
  pr,err:=repSSParseRecipe(raw,lim)
  if err!=nil{return nil,err}
  ids=pr.Digests
 }
 rec=raw''',1)
Path("ma875/src/zeros3.go").write_text(s)

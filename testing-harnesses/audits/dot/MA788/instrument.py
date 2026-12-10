from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repSSWalkBlock(');b=s.index('// Port source:',a)
seg=s[a:b]
sig='func repSSWalkBlock(b []byte, lim repSSLimits, fn func(i int, key, val []byte) error) (*repSSLayout, error) {'
rep='''var ma788Single bool

func repSSWalkBlock(b []byte,lim repSSLimits,fn func(i int,key,val []byte) error)(*repSSLayout,error){
	if fn==nil {return ma788WalkBlock(b,lim,true,nil)}
	return ma788WalkBlock(b,lim,true,func(i int,key,val []byte,_ bool)error{return fn(i,key,val)})
}

func ma788WalkBlock(b []byte,lim repSSLimits,layout bool,fn func(i int,key,val []byte,restart bool)error)(*repSSLayout,error){
'''
assert seg.count(sig)==1
seg=seg.replace(sig,rep).replace('var key []byte','var key []byte\n\tvar visitorErr error')
seg=seg.replace('l.RestartIdx = append(l.RestartIdx, l.Entries)','if layout{l.RestartIdx = append(l.RestartIdx, l.Entries)}')
old='''		l.Shared = append(l.Shared, int(shared))
		if fn != nil {
			if err := fn(l.Entries, key, val); err != nil {
				return nil, err
			}
		}'''
new='''		if layout{l.Shared = append(l.Shared, int(shared))}
		if fn != nil && visitorErr == nil {
			if err := fn(l.Entries, key, val,isRestart); err != nil {
				if layout {return nil,err}
				visitorErr=err
			}
		}'''
assert seg.count(old)==1
seg=seg.replace(old,new).replace('	return l, nil\n}', '	if visitorErr!=nil {return nil,visitorErr}\n\treturn l,nil\n}')
s=s[:a]+seg+s[b:]
a=s.index('func repSSwalkMeta(');b=s.index('func repSSOpen(',a)
p1=s[a:b]
mark='	var lay *repSSLayout'
assert p1.count(mark)==1
p1=p1.replace(mark,'''	if ma788Single{
		_, err=ma788WalkBlock(dec,lim,false,func(_ int,key,val []byte,restart bool)error{return fn(key,val,restart)})
		return err
	}
'''+mark)
p.unlink();p.write_text(s[:a]+p1+s[b:])

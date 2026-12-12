from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func buildRemoteReadIndex(');b=s.index('func parseRemoteReadIndex(',a)
v=s[a:b].replace('func buildRemoteReadIndex(','func ma2002BuildRemoteReadIndex(',1)
x=v.index('	cited := map[[32]byte]bool{}');y=v.index('	var data, buf []byte',x)
v=v[:x]+'''	var cited map[[32]byte]bool
	if slices.ContainsFunc(entries,func(e packEntry)bool{
		return e.codec==packCodecDict||e.codec==packCodecNativeDict
	}){
		cited=map[[32]byte]bool{}
'''+v[x:y].split('\n',1)[1]+'\t}\n'+v[y:]
old='''			if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {
				return nil, err
			}'''
assert v.count(old)==1
v=v.replace(old,'''			copy(tbl,bh[:])
			if len(tbl)>len(bh) {
			 if _,err:=f.ReadAt(tbl[len(bh):],int64(e.off)+int64(len(bh)));err!=nil{return nil,err}
			}''',1)
p.write_text(s[:b]+v+s[b:])

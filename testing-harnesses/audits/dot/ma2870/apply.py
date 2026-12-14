from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) bindFencedRuns(')
b=s.index('// build derives runs',a)
x=s[a:b]
old='\tst := &packState{}'
assert x.count(old)==1
x=x.replace(old,old+'''
	if ma2870Arm.Load()&1!=0{
		good:=0
		for i:=range accts{
			a:=&accts[i]
			if a.ok&&a.rows==a.want{good++}
		}
		if good>0{st.packs=make([]packInfo,0,good)}
	}
''',1)
s=s[:a]+'var ma2870Arm atomic.Uint32\n\n'+x+s[b:]
a=s.index('func loadPackInventoryAfter(');b=s.index('// packIndexWorker parses',a)
x=s[a:b]
old='\tinfos := make([]packInfo, len(files))'
assert x.count(old)==1
x=x.replace(old,'''	var infos, combined []packInfo
	if ma2870Arm.Load()&2!=0&&len(base)>0&&len(files)>0&&len(files)<packIdxMask-len(base){
		combined=make([]packInfo,len(base)+len(files))
		copy(combined,base)
		infos=combined[len(base):]
	}else{
		infos=make([]packInfo,len(files))
	}
''',1)
old='''	st.packs = infos[:np]
	if len(base) > 0 {
		st.packs = append(slices.Clip(base), st.packs...)
	}
'''
assert x.count(old)==1
x=x.replace(old,'''	if combined!=nil{
		st.packs=combined[:len(base)+np]
		if cap(st.packs)-len(st.packs)>512 && cap(st.packs)>len(st.packs)+len(st.packs)/2 {
			st.packs=slices.Clone(st.packs)
		}
	}else{
'''+old+'''	}
''',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])

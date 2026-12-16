from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func usagesFromCounts(');j=s.index('\n}',i)+2;f=s[i:j]
f=f.replace('func usagesFromCounts(st *packState, counts []usageCount)', 'func usagesFromCountsSparse(st *packState, counts []usageCount,guard bool)')
x='''	us := make([]packUsage, len(st.packs))
	for i, p := range st.packs {
		u := &us[i]'''
assert f.count(x)==1
f=f.replace(x,'''	dropped:=0
	for i,w:= range st.gone {
		left:=len(st.packs)-64*i
		if left<=0{break}
		if left<64{w&=(1<<uint(left))-1}
		dropped+=bits.OnesCount64(w)
	}
	if dropped==0||guard&&dropped<len(st.packs)/8{return usagesFromCounts(st,counts)}
	us := make([]packUsage,0,len(st.packs)-dropped)
	for i,p:=range st.packs {
		if st.isGone(uint32(i)){continue}
		us=append(us,packUsage{})
		u:=&us[len(us)-1]''')
x='''	if st.gone != nil {
		us = slices.DeleteFunc(us, func(u packUsage) bool { return st.isGone(uint32(u.idx)) })
	}
'''
assert f.count(x)==1
f=f.replace(x,'')
q.write_text(s[:j]+'\n'+f+'\n'+s[j:])

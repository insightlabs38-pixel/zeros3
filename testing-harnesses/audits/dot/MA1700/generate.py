from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) reachabilityScanOpts(');b=s.index('// One unified chunk existence',a)
q=s[a:b]
o='verdicts := make([]*reachManifest, len(uniq))'
n='''blockVerdicts:=false
	if ma1700Blocks && !o.keepManifests && len(uniq)>reachBlock {
		dup:=0
		for _,n:=range refs {if n>1{dup++}}
		blockVerdicts=dup<=len(uniq)/8
	}
	slots:=len(uniq)
	if blockVerdicts{slots=min(slots,reachBlock)}
	verdicts:=make([]*reachManifest,slots)
	var earlier map[int]*reachManifest
	blockStart:=0
	putVerdict:=func(i int,v *reachManifest){
		verdicts[i-blockStart]=v
	}
	getVerdict:=func(i int)*reachManifest{
		if i<blockStart{return earlier[i]}
		return verdicts[i-blockStart]
	}
	dropVerdict:=func(i int){
		if i<blockStart{delete(earlier,i);return}
		verdicts[i-blockStart]=nil
	}'''
assert q.count(o)==1
q=q.replace(o,n)
q=q.replace('verdicts[i] = v // DF48','putVerdict(i,v) // DF48')
q=q.replace('verdicts[i] = s.analyzeManifest(st.uuid, st.sha, h)','putVerdict(int(i),s.analyzeManifest(st.uuid,st.sha,h))')
q=q.replace('v := verdicts[ui]','v := getVerdict(int(ui))')
q=q.replace('verdicts[st.aux] = nil //','dropVerdict(int(st.aux)) //')
q=q.replace('ue := min(ub+reachBlock, len(uniq))\n\t\tanalyzeBlock(ub, ue)','ue := min(ub+reachBlock, len(uniq))\n\t\tif blockVerdicts{blockStart=ub}\n\t\tanalyzeBlock(ub, ue)')
q=q.replace('mergeSteps(si, end)\n\t\tsi = end','''mergeSteps(si,end)
		if blockVerdicts && ue<len(uniq) {
			for j,v:=range verdicts[:ue-ub]{
				if v==nil{continue}
				if earlier==nil{earlier=make(map[int]*reachManifest)}
				earlier[ub+j]=v
			}
			clear(verdicts)
		}
		si=end''')
# keepManifests always selects the incumbent full buffer.
assert 'getVerdict(int(ui))' in q and 'clear(verdicts)' in q and 'dropVerdict(int(st.aux))' in q
s=s[:a]+'var ma1700Blocks bool\n\n'+q+s[b:]
p.write_text(s)

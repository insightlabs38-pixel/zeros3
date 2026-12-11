from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr479/src/zeros3.go').read_text()
a='var lr479Decorate atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar lr480InMark atomic.Bool')
a='deep, obs := o.deep, o.obs'
assert s.count(a)==1
s=s.replace(a,a+'\n lr480Active := lr480InMark.Load()&&lr478ReuseRanks.Load()&&o.mark==nil&&!deep')
a='res.ManifestSHA[st.uuid] = st.sha'
assert s.count(a)==1
s=s.replace(a,a+'''
                if lr480Active{
                   res.manTbl.put(st.sha,0)
                   if st.scope==scopeCurrent&&!st.jr{
                      res.lr478CurrentCount=res.manTbl.len()
                   }
                }
''')
a='si := 0\n\tfor ub := 0; ub < len(uniq); ub += reachBlock {'
assert s.count(a)==1
s=s.replace(a,'''if lr480Active{res.manTbl=newDigestTable(len(uniq))}
    '''+a)
a='res.manTbl = newDigestTable(len(res.ManifestSHA))'
i=s.index(a)
b='''for _, sha := range res.ManifestSHA {
		res.manTbl.put(sha, 0)
	}'''
j=s.index(b,i)+len(b)
s=s[:i]+'if !lr480Active{\n'+s[i:j]+'\n}'+s[j:]
(p/'src/zeros3.go').write_text(s)
t=(q/'lr479/src/lr479_rank_stage_test.go').read_text().replace('LR479','LR480')
a='lr479Decorate.Store(projected)'
assert t.count(a)==1
t=t.replace(a,'lr479Decorate.Store(true)\n lr480InMark.Store(projected)')
t=t.replace('defer lr479Decorate.Store(false)','defer lr479Decorate.Store(false)\n defer lr480InMark.Store(false)')
t=t.replace('decorate=%t','mark=%t')
(p/'src/lr480_rank_stage_test.go').write_text(t)

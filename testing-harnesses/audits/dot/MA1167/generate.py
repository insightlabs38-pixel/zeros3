from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
start=s.index('func (s *Store) screenRepackBenefit(')
end=s.index('\n}',start)+2
f=s[start:end].replace('var comp *packCompressor','var comp *packCompressor\n var scratch ma1167IndexScratch')
old='_, es, err := loadPackFile(st.packs[u.idx].path)'
assert f.count(old)==1
f=f.replace(old,'''var es []packEntry;var err error
 if ma1167Enabled.Load(){es,err=scratch.load(st.packs[u.idx].path,u.Records)}else{_,es,err=loadPackFile(st.packs[u.idx].path)}''',1)
s=s[:start]+(p/'helper.go.txt').read_text()+'\n'+f+s[end:]
(p/'src/zeros3.go').write_text(s)

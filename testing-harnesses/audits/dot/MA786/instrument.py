from pathlib import Path
d=Path(__file__).parent;p=d/'source'/'zeros3.go';s=p.read_text()
for f in ('scanJournalGroups','scanJournalRange'):
 a=s.index('func '+f+'(');b=s.index(' {\n',a)+3
 assert 'f io.ReaderAt' in s[a:b]
 s=s[:b]+'	f = ma786Replacement(f)\n'+s[b:]
a=s.index('func scanJournalGroups(')
p.unlink();p.write_text(s[:a]+(d/'reader.go.txt').read_text()+s[a:])

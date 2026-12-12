from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
for old in ('postingWindow','ma1938MergeWindow'):
 a=s.index(f'func (q *authSimilarityQuery) {old}(')
 b=s.index('\n}',a)+2
 v=s[a:b];name='ma1940Reuse' if old=='postingWindow' else 'ma1940MergeReuse'
 assert v.count('var scratch authSimilarityLookupScratch')==1
 assert v.count('&scratch')==1
 v=v.replace(f'{old}(feature uint64, limit int)',f'{name}(feature uint64, limit int,scratch *authSimilarityLookupScratch)').replace('var scratch authSimilarityLookupScratch','').replace('&scratch','scratch')
 s=s[:b]+'\n\n'+v+s[b:]
p.write_text(s)

from pathlib import Path
import re,json,hashlib
from collections import Counter
root=Path('.')
sources=list(root.glob('df-ideas-snapshot/*.md'))+list(root.glob('duet-ideas-snapshot/*.md'))
dot=root/'publish102/IDEAS.md'
sources.append(dot)
entries=[]
for p in sorted(sources):
    raw=p.read_text()
    if p==dot:
        # The pre-resolution portion is original Dot ideas; new dispositions
        # after this boundary are backlink evidence rather than additional ideas.
        raw=raw.split('- I-001 disposition (2026-12-22, DF125):')[0]
    lines=raw.splitlines()
    i=0; k=0
    sha=hashlib.sha256(raw.encode()).hexdigest()
    while i<len(lines):
        l=lines[i]; t=l.strip()
        kind=None; explicit=None
        if t.startswith('|') and re.match(r'^\|\s*(?:[A-Za-z]*[- ]?I[- ]?\d+[A-Za-z]?|[A-Z]+\d+[.:-][A-Za-z]*\d+[A-Za-z]?|\d+[A-Za-z]?)\s*\|',t,re.I):
            kind='table';explicit=t.split('|')[1].strip()
        elif re.match(r'^[-*] +\S|^\d+\. +\S',l):
            kind='bullet'
            ma=re.search(r'\b(?:MA|LR)\d+-IDEA-\d+|\bI-\d+',l)
            if ma:explicit=ma.group(0)
        elif p==dot and re.match(r'^### (?:MA|LR)\d+[-\w]*:',l):
            kind='heading';explicit=l.split(':')[0].removeprefix('### ')
        elif ('ROADMAP' in p.name or 'QUEUE' in p.name or 'DECISIONS' in p.name) and re.match(r'^#{2,4} ',l):
            kind='heading'
        if not kind:i+=1;continue
        j=i+1
        if kind!='table':
            while j<len(lines) and not (lines[j].startswith('#') or re.match(r'^[-*] +\S|^\d+\. +\S|^\|',lines[j])):j+=1
            while j>i+1 and not lines[j-1].strip():j-=1
        k+=1
        group='Dot' if p==dot else p.parent.name
        stem='Dot' if p==dot else p.stem
        entry={'source':str(p),'source_sha256':sha,'line':i+1,'kind':kind,'id':f'{stem}:{explicit or k}:{i+1}','explicit':explicit,'text':'\n'.join(lines[i:j]),'group':group}
        entries.append(entry);i=j
with (root/'backlog-index/index.jsonl').open('w') as f:
    for e in entries:f.write(json.dumps(e,ensure_ascii=False)+'\n')
print('Conservative source-span index (not resolved counts):',Counter(e['group'] for e in entries),'total',len(entries),'files',len(sources))
print('Table rows, headings, bullet sections',Counter(e['kind'] for e in entries))

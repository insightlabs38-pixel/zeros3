"""Conservative source-span inventory, never an automatic resolution verdict."""
from pathlib import Path
from collections import Counter
import csv,hashlib,json,re

root=Path(".")
prior=[json.loads(l) for l in (root/'backlog-index/index.jsonl').read_text().splitlines()]
entries={(e['source'],e['line']):e for e in prior}
dot=root/'publish102/IDEAS.md'
sources=sorted(list(root.glob('df-ideas-snapshot/*.md'))+list(root.glob('duet-ideas-snapshot/*.md'))+[dot])
for p in sources:
    raw=p.read_text()
    if p==dot:raw=raw.split('- I-001 disposition (2026-12-22, DF125):')[0]
    digest=hashlib.sha256(raw.encode()).hexdigest()
    for i,l in enumerate(raw.splitlines(),1):
        s=l.strip()
        # Earlier index omitted letter-only stable IDs such as D60-U.
        # Keep all plausible table identifiers, and explicit idea headings.
        explicit=None; kind=None
        if s.startswith('|') and s.count('|')>2:
            key=s.split('|')[1].strip().strip('*`')
            if re.fullmatch(r'(?:[A-Za-z]+\d+(?:[.:-][A-Za-z0-9]+)+|[A-Za-z]+[- ]?I[- ]?\d+[A-Za-z]?|I\d+[A-Za-z]?|\d+[A-Za-z]?)',key,re.I):
                explicit=key;kind='table'
        elif s.startswith('#') and (m:=re.search(r'\b(?:D|DF|F|MA|LR)\d+[-.][A-Za-z0-9-]+\b',s)):
            explicit=m.group();kind='heading'
        if kind and (str(p),i) not in entries:
            group="Dot" if p==dot else p.parent.name
            stem="Dot" if p==dot else p.stem
            entries[(str(p),i)]={'source':str(p),'source_sha256':digest,'line':i,'kind':kind,'id':f'{stem}:{explicit}:{i}','explicit':explicit,'text':l,'group':group}
out=sorted(entries.values(),key=lambda e:(e['source'],e['line']))
with (root/'backlog-index/index-v2.jsonl').open('w') as f:
    for e in out:f.write(json.dumps(e,ensure_ascii=False)+'\n')
ledger=(root/'publish145/IDEAS.md').read_text().splitlines()
# Exact textual backlinks are candidate evidence, not dispositions. An idea
# mentioned in the original Dot ledger is in scope but not necessarily reviewed.
boundary=next((i for i,s in enumerate(ledger) if s.startswith('- I-001 disposition (2026-12-22, DF125):')),len(ledger))
with (root/'backlog-index/review-queue.tsv').open('w') as f:
    w=csv.writer(f,delimiter='\t',lineterminator='\n')
    w.writerow(['id','source','line','explicit','aliases','review_state','candidate_ledger_lines','candidate_units','title'])
    for e in out:
        aliases=[]
        x=e['explicit']
        if x and len(x)>1:
            p=Path(e['source']).stem
            if re.fullmatch(r'I\d+[A-Za-z]?',x) and re.fullmatch(r'DF\d+',p):
                aliases=['D'+p[2:]+'-'+x,p+'-'+x]
            elif re.fullmatch(r'I\d+[A-Za-z]?',x) and re.fullmatch(r'F\d+',p):
                aliases=[p+'-'+x,p+'-I'+x[1:].zfill(3)]
            else:aliases=[x]
        pat=re.compile(r'(?<![A-Z0-9-])(?:'+ '|'.join(re.escape(v) for v in aliases)+r')(?![A-Z0-9-])',re.I) if aliases else None
        hits=[(i+1,l) for i,l in enumerate(ledger) if i>=boundary and pat and pat.search(l)]
        units=sorted({v for _,line in hits for v in re.findall(r'backlog-resolution/(\d+)-',line)})
        w.writerow([e['id'],e['source'],e['line'],x or '',','.join(aliases),'candidate-evidence-review' if hits else 'manual-review-needed',','.join(str(i) for i,_ in hits),','.join(units),e['text'].splitlines()[0][:220]])
print('prior',len(prior),'expanded',len(out),'additional spans',len(out)-len(prior),'files',len(sources))
print(Counter(e['group'] for e in out))

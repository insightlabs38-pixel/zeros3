import json,statistics,collections,sys,pathlib,hashlib
p,q=map(pathlib.Path,sys.argv[1:]);a=json.loads(p.read_text());b=json.loads(q.read_text());assert len(a)==len(b)==70
strip=lambda r:{k:v if k not in ('stock','adaptive') else {x:y for x,y in v.items() if x!='ns'} for k,v in r.items()}
assert [strip(r) for r in a]==[strip(r) for r in b]
groups=collections.defaultdict(list)
for r in a+b:groups[(r['name'],r['memory'])].append(r)
out=[]
for (name,mem),rs in sorted(groups.items()):
 assert len(rs)==10;ratios=[r['adaptive']['ns']/r['stock']['ns'] for r in rs];old=[r['stock']['ns'] for r in rs];new=[r['adaptive']['ns'] for r in rs]
 out.append(dict(name=name,memory=mem,pairs=len(rs),stockMedianNS=statistics.median(old),adaptiveMedianNS=statistics.median(new),medianPairedRatio=statistics.median(ratios),minRatio=min(ratios),maxRatio=max(ratios),stockBytes=rs[0]['stock']['bytes'],adaptiveBytes=rs[0]['adaptive']['bytes'],stockCalls=rs[0]['stock']['calls'],adaptiveCalls=rs[0]['adaptive']['calls']))
print(json.dumps(dict(firstSHA256=hashlib.sha256(p.read_bytes()).hexdigest(),secondSHA256=hashlib.sha256(q.read_bytes()).hexdigest(),structuralReplayExact=True,groups=out),sort_keys=True,separators=(',',':')))

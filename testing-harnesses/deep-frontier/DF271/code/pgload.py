import sys,json
src,out=sys.argv[1:3]
if out.endswith('.pkg'):
    d=json.load(open(src)); rows=d['rows']
    with open(out,'w') as o:
        for i,r in enumerate(rows,1): o.write(f"{r['project']}\t{r['download_count']}\t{i}\n")
    print(len(rows), d.get('last_update'))
else:
    bad=0
    with open(out,'w') as o:
        for l in open(src,encoding='utf-8',newline='\n'):
            l=l.rstrip('\n'); d=json.loads(l)
            if '\\u0000' in l: bad+=1; continue
            o.write(d['id'].replace('\\','\\\\')+'\t'+l.replace('\\','\\\\').replace('\t','\\t')+'\n')
    print(src,'left out for \\u0000, which jsonb has not:',bad)

import sys
rows=[l.rstrip('\n').split('\t') for l in sys.stdin]
keep=sys.argv[1].split(',') if len(sys.argv)>1 else rows[0]
idx=[rows[0].index(k) for k in keep]
rows=[[r[i] if i<len(r) else '' for i in idx] for r in rows]
w=[max(len(r[i]) for r in rows) for i in range(len(rows[0]))]
for r in rows: print(' '.join(x.ljust(w[i]) for i,x in enumerate(r)))

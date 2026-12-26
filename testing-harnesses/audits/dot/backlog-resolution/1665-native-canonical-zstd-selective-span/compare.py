import re,statistics,collections,sys
d=collections.defaultdict(list)
for line in open(sys.argv[1]):
 if 'scope1665 family=' not in line:continue
 f=dict(re.findall(r'(\w+)=([^\s]+)',line))
 if 'stock' not in f:continue
 k=tuple(f[x]for x in ['family','explicit','kind','off','n','stock'])
 d[k].append(tuple(int(f[x])for x in ['ns','alloc','plain','units','out']))
print('family\texplicit\tkind\toffset\tlength\tstock\tn\tmedian_ms\tallocation\tplain_bytes\tunits\tout_bytes')
for k,v in d.items():print('\t'.join((*k,str(len(v)),f'{statistics.median(x[0] for x in v)/1e6:.6f}',*(str(int(statistics.median(x[i]for x in v))) for i in range(1,5)))))

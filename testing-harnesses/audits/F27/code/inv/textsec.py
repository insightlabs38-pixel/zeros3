import re,csv,sys,bisect,collections
src=open('/home/user/eng/zeros3.go').read().split('\n')
secs=[]
for l in src[83:160]:
    m=re.match(r'//\s+(\d+)\s+(.*)',l)
    if m: secs.append((int(m.group(1)),m.group(2)))
secs.sort(); starts=[s[0] for s in secs]
def sec(line): return secs[bisect.bisect_right(starts,line)-1]
inv=[r for r in csv.DictReader(open('inv.tsv'),delimiter='\t') if r['kind']=='func']
byname={r['name']:int(r['start']) for r in inv}
# coverage: executed functions in union of runs (cover -func output)
execd=set()
for f in sys.argv[1:]:
    for l in open(f):
        m=re.match(r'zeros3/zeros3.go:(\d+):\s+\S+\s+([\d.]+)%',l)
        if m and float(m.group(2))>0: execd.add(int(m.group(1)))
size=collections.Counter(); ex=collections.Counter(); unk=0
for l in open('nm.txt'):
    p=l.split()
    if len(p)<4 or p[2]!='T' or not p[3].startswith('main.'): continue
    sym=p[3][5:]; n=int(p[1])
    base=re.sub(r'\.func\d+(\.\d+)*$','',sym); base=re.sub(r'\.(gowrap|deferwrap)\d+$','',base)
    base=re.sub(r'\[.*?\]','',base)
    m=re.match(r'\(\*?([A-Za-z0-9_]+)\)\.(.+)',base)
    key=f"{m.group(1)}.{m.group(2)}" if m else base
    line=byname.get(key)
    if line is None: unk+=n; continue
    s=sec(line); size[s]+=n
    if line in execd: ex[s]+=n
T=sum(size.values()); E=sum(ex.values())
print("start\ttextKB\texecKB\tsection")
for s in secs:
    if size[s]: print(f"{s[0]}\t{size[s]/1024:.0f}\t{ex[s]/1024:.0f}\t{s[1][:60]}")
print(f"TOTAL\t{T/1024:.0f}\t{E/1024:.0f}\tunmapped {unk/1024:.0f} KB")

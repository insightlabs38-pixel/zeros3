# toc_fix.py FILE BASEREF: rewrite the line numbers of FILE's table of contents: each entry's header line is looked up
# by its text in BASEREF's version of the file (the header the old number pointed at) and found again after a divider.
import re,subprocess,sys
path,base=sys.argv[1],sys.argv[2]
old=subprocess.run(['git','show',f'{base}:{path.split("/")[-1]}'],capture_output=True,text=True,cwd='/'.join(path.split('/')[:-1]) or '.').stdout.split('\n')
new=open(path).read().split('\n')
ent=re.compile(r'^//\s+(\d+)    (.*)$')
# candidate header lines in the new file: lines right after a divider
hdr={}
for i in range(1,len(new)):
    if new[i-1].startswith('// ====') and not new[i].startswith('// ===='):
        hdr.setdefault(new[i],[]).append(i+1)
out=[];changed=0
for i,l in enumerate(new):
    m=ent.match(l)
    if m and i<200:
        n=int(m.group(1)); text=old[n-1] if n-1<len(old) else None
        c=[1] if n==1 else hdr.get(text,[])
        if len(c)!=1: sys.exit(f'entry {m.group(2)!r}: header {text!r} found {len(c)} times')
        if c[0]!=n: changed+=1
        l=l[:2]+re.sub(r'^\s+\d+',lambda x:' '*(len(x.group(0))-len(str(c[0])))+str(c[0]),l[2:],count=1)
    out.append(l)
open(path,'w').write('\n'.join(out))
print('entries renumbered:',changed)

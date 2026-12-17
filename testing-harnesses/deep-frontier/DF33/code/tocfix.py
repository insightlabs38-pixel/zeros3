import re,subprocess,sys
# tocfix.py FILE REV : renumber the Source/Test map entries of FILE by finding each entry's titled line
# (taken from FILE at REV, where the map was valid) in the working copy, in order.
f,rev=sys.argv[1],sys.argv[2]
old=subprocess.run(['git','show',f'{rev}:{f}'],capture_output=True,text=True,check=True).stdout.split('\n')
new=open(f).read().split('\n')
ent=re.compile(r'^(//\s+)(\d+)(\s+\S.*)$')
bar=re.compile(r'^//\s*=+\s*$')
i0=next(i for i,l in enumerate(new) if re.match(r'^//\s*(Source map|Test map)\s*$',l))
pos=0; changed=0
for i in range(i0+1,len(new)):
    m=ent.match(new[i])
    if not m:
        if new[i].startswith('//') and i>i0+3 and not new[i].strip('/ '): continue
        if not new[i].startswith('//'): break
        continue
    n=int(m.group(2)); title=old[n-1]
    if n==1: continue
    j=next(k for k in range(max(pos,i+1),len(new)) if new[k]==title and bar.match(new[k-1]))
    if j+1!=n: changed+=1
    new[i]=m.group(1)+str(j+1).rjust(len(m.group(2)))+m.group(3) if len(str(j+1))<=len(m.group(2)) else m.group(1)+str(j+1)+m.group(3)
    pos=j+1
open(f,'w').write('\n'.join(new)); print('renumbered',changed)

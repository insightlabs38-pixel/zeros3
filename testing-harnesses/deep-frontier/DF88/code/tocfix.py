# Regenerate zeros3.go "Source map" line numbers (DF82 tool, reused by DF88): python3 tocfix.py zeros3.go <rev whose map was valid>
import re,subprocess,sys
new_path, base_rev = sys.argv[1], sys.argv[2]
old = subprocess.run(['git','show',base_rev+':zeros3.go'],capture_output=True,text=True,check=True).stdout.split('\n')
new = open(new_path).read().split('\n')
start = next(i for i,l in enumerate(new) if l.strip()=='// Source map')
ent = re.compile(r'^//\s+(\d+)\s{2,}(\S.*)$')
changed=0
for i in range(start, start+200):
    m = ent.match(new[i])
    if not m: continue
    n=int(m.group(1))
    if n==1: continue
    text = old[n-1]
    cands=[j+1 for j,l in enumerate(new) if l==text and j>0 and new[j-1].startswith('// ====')]
    if len(cands)!=1: sys.exit(f"entry {m.group(2)}: {len(cands)} candidates")
    if cands[0]!=n:
        width=len(m.group(0))-len(m.group(0).lstrip('/ ').lstrip())  # unused
        pre=new[i][:new[i].index(m.group(1))+len(m.group(1))]
        numfield = pre[2:]  # after '//'
        newnum=str(cands[0]).rjust(len(numfield))
        new[i]='//'+newnum+new[i][len(pre):]
        changed+=1
open(new_path,'w').write('\n'.join(new))
print("entries updated:",changed)

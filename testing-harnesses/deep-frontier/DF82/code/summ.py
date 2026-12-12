import json,sys,statistics as st,collections
rows=[json.loads(l) for l in open(sys.argv[1]) if l.startswith('{')]
by=collections.defaultdict(list)
for r in rows: by[(r['Epoch'],r['Arm'])].append(r)
epochs=[]
for r in rows:
    if r['Epoch'] not in epochs: epochs.append(r['Epoch'])
print("%-14s %9s %9s %9s %6s %6s | %8s %8s | %6s %6s | %s"%("epoch","base ms","cand ms","A/A ms","c/b","aa/c","allocB","allocC","heapB","heapC","cand graph / usage"))
for e in epochs:
    g=lambda a,k: st.median([x[k] for x in by[(e,a)]]) if by[(e,a)] else float('nan')
    b,c,c2=g('base','CPU'),g('cand','CPU'),g('cand2','CPU')
    print("%-14s %9.0f %9.0f %9.0f %6.2f %6.2f | %8.1f %8.1f | %6d %6d | %s %s"%(e,b,c,c2,c/b,c2/c,g('base','AllocMiB'),g('cand','AllocMiB'),g('base','HeapMiB'),g('cand','HeapMiB'),by[(e,'cand')][0]['Graph'][:22],by[(e,'cand')][0].get('Usage','')))

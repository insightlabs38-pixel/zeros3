#!/usr/bin/env python3
# ab.py WORKLOAD ROUNDS OUTDIR : interleaved A/B with A/A and ablation arms.
import subprocess, sys, os, time
W='/home/user/w122'
def tickscript(n, tick):
    s=[]
    for _ in range(n): s += [f'tick:{tick}','snap','ocycle','prune:4','dropsnap']
    return ','.join(s + ['tick:87600h','ocycle','dissect:end'])
WL={
 'z1': ('synth:zipf:20000:45000:1:0.5:1','loop:3:putN:15000;snap;ocycle;prune:2;dropsnap;delburst:20,ocycle,dissect:end'),
 'req': (W+'/data/requests/manifest.tsv', tickscript(12,'4320h')),
 'django': (W+'/data/django/manifest.tsv', tickscript(21,'8760h')),
 # held-out, named before any measurement of the candidate:
 'sqla': (W+'/data/sqla/manifest.tsv', tickscript(21,'8760h')),
 'z4': ('synth:zipf:4000:60000:7:0.3:1','loop:3:putN:20000;snap;ocycle;prune:3;dropsnap;delburst:10,ocycle,dissect:end'),
}
ARMS={'A':('lab-base.test',[]),'B':('lab-cand.test',[]),'A2':('lab-base.test',[]),'B0':('lab-cand.test',['DF122_SEAL=0'])}
ORD=[['A','B','A2','B0'],['B','A2','B0','A'],['A2','B0','A','B'],['B0','A','B','A2']]
wl=sys.argv[1]; rounds=int(sys.argv[2]); out=sys.argv[3]; os.makedirs(out,exist_ok=True)
man,script=WL[wl]
for r in range(rounds):
    for arm in ORD[r%4]:
        b,env=ARMS[arm]
        f=f'{out}/{wl}-r{r}-{arm}.txt'
        t=time.time()
        subprocess.run([W+'/run1.sh',W+'/'+b,man,script,f]+env,check=True)
        print(wl,r,arm,round(time.time()-t,1),flush=True)

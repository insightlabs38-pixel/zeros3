# genplan.py FAMILY POLICY ARMS... : prints a frozen-rule plan (rep1 P,A,B..; rep2 reversed; rep3 forward without R=2 arms)
import sys, os
RB=int(os.environ.get('REPBASE','0'))
M='ZEROS3_F34_SEEK_MEMO=1'; ZS='ZEROS3_F34_ZIP_SEEK=1'; NE='ZEROS3_F34_NESTED_RANGES=1'; MR='ZEROS3_MODEL_RANGES=1'
ARMS={ # arm: (store tag, binary, env)
 'P':('b1','pin',''), 'P2':('b1','pin2',''), 'A':('b1','c3',''), 'MEMO':('b1','c3',M), 'ZS':('b1','c3',ZS), 'MR':('b1','c3',MR),
 'ZI':('zi1','c3',''), 'ZIM':('zi1','c3',M), 'ZIN':('zi1','c3',NE),
 'U4':('u4','c3',''), 'U8':('u8','c3',''), 'U32':('u32','c3',''), 'XH':('xh','c3',''),
}
fam,pol=sys.argv[1],sys.argv[2]; arms=sys.argv[3:]
cstore=None
for a in list(arms):
    if a.startswith('C='): cstore=a[2:]; arms.remove(a); arms.append('C')
ziplike = fam in ('d-wheel','d-pywheel','h-wheel','h-pywheel') and pol=='strong'
def line(a,r):
    if a=='C': st,b,e=cstore,'c3',' '.join([ZS,M,NE,MR])
    else: st,b,e=ARMS[a]
    ms = 45 if (ziplike and st=='b1' and a in ('P','P2','A','MEMO','MR')) else 60
    return f"{fam}.{pol}.{a}.r{r+RB} {fam}.{pol}.{st} {b} {ms} {e}".rstrip()
def r2(a): return ziplike and a in ('P','P2','A','MEMO','MR')
order=[a for a in arms if a not in ('P','P2')]
out=[]
for p in ('P','P2'):
    if p in arms: out.append(line(p,1))
out += [line(a,1) for a in order]
out += [line(a,2) for a in reversed(order)]
out += [line(a,3) for a in order if not r2(a)]
print('\n'.join(out))

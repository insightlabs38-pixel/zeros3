import lzma,sys,os,hashlib
for r in sys.argv[1:]:
    seen=set(); L=[]
    for d,_,fs in os.walk(r):
        for f in fs:
            p=os.path.join(d,f); b=open(p,'rb').read(); h=hashlib.sha256(b).digest()
            if h in seen: continue
            seen.add(h); L.append((os.path.relpath(p,r).split('/')[0],-len(b),b))
    L.sort(key=lambda x:(x[0],x[1]),reverse=False)
    z=lzma.compress(b''.join(x[2] for x in L),format=lzma.FORMAT_XZ,filters=[{'id':lzma.FILTER_LZMA2,'preset':6,'dict_size':192<<20}])
    print('XZ %-16s %d'%(os.path.basename(r),len(z)),flush=True)

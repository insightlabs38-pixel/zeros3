import os,random,sys
# deterministic text-like tree: N files of SIZE KB drawn from Go std sources
import glob
src=[p for p in glob.glob('/usr/local/go/src/**/*.go',recursive=True)] or [p for p in glob.glob(os.popen('go env GOROOT').read().strip()+'/src/**/*.go',recursive=True)]
src=[p for p in src if os.path.isfile(p)]; src.sort(); random.seed(126)
out=sys.argv[1]; total=int(sys.argv[2])*1000000; sz=int(sys.argv[3])*1000
os.makedirs(out,exist_ok=True); i=n=0
random.shuffle(src); buf=b''.join(open(p,'rb').read() for p in src)
print(len(buf))
while n<total:
    o=(n)%(max(1,len(buf)-sz)); d=buf[o:o+sz]
    open(f'{out}/f{i:05d}','wb').write(d); n+=len(d); i+=1

import pathlib,sys,hashlib,os,math,time,json,collections
base=pathlib.Path(sys.argv[1]);B=4096;z=bytes(B)
paths=[('repeat',base/'zs-erofs3448/source/repeat.bin'),('random-real',base/'zs-erofs3448/source/large.bin'),('sparse-real',base/'zs-erofs3448/sparse3472/source/sparse.bin'),('dense-sparse-copy',base/'zs-composefs3503/objects/b6/58077dffa6cd833dc9dab1f96e5c62b8ff236be7668270bcb72487eca23b7c'),('archive-real',base/'zs-dot.xdz0Ui/resume0216/df58.tar.gz'),('engine-ELF',base/'zs-dot.xdz0Ui/ma1-path-engine'),('go-toolchain-ELF',base/'zs-dot.xdz0Ui/toolchain/go/bin/go'),('ext4-real',base/'zs-extfs3384/ext4.img'),('fixed-vhdx-real',base/'zs-qemu-normal3368/vhdx-fixed-2m.img')]
rows=[]
for name,p in paths:
 st=p.stat();n=st.st_size;count=math.ceil(n/B);fd=os.open(p,os.O_RDONLY);sc=[]
 try:
  def block(i):return os.pread(fd,min(B,n-i*B),i*B).ljust(B,b'\0')
  for k in [32,128,512]:
   indexes=sorted({i*(count-1)//max(1,min(k,count)-1) for i in range(min(k,count))}|{count-1})
   pool=set();zeros=0;repeats=0;beg=time.perf_counter_ns()
   for i in indexes:
    b=block(i)
    if b==z:zeros+=1
    elif b in pool:repeats+=1
    else:pool.add(b)
   sc.append(dict(sample=k,visits=len(indexes),zero=zeros,repeats=repeats,read_upper_bytes=len(indexes)*B,wall_ns=time.perf_counter_ns()-beg))
  beg=time.perf_counter_ns();pool=set();holes=0;dups=0;h=hashlib.sha256()
  for i in range(count):
   b=block(i);h.update(b[:min(B,n-i*B)])
   if b==z:holes+=1
   elif b in pool:dups+=1
   else:pool.add(b)
  # Price exact per-file local block sharing; not a substitute for
  # global cross-file pool reuse or full rounded metadata placement.
  plain=count*B;chunk=len(pool)*B+math.ceil(count*4/32)*32
  rows.append(dict(name=name,source_sha=h.hexdigest(),size=n,host_allocated=st.st_blocks*512,rows=count,zeros=holes,repeats=dups,unique=len(pool),plain_padded_bytes=plain,chunk_plus_table_bytes=chunk,raw_opportunity=plain-chunk,stock_scan_ns=time.perf_counter_ns()-beg,samples=sc))
 finally:os.close(fd)
print(json.dumps(rows,indent=2))

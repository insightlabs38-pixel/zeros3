import os,tempfile,time,statistics,sys
def probe(root):
 equal=both=0;delta=[];elapsed=[];checks=0
 for i in range(20):
  fd,path=tempfile.mkstemp(dir=root,prefix='stamp-probe-')
  try:
   os.pwrite(fd,b'init',0);prev=os.fstat(fd)
   for j in range(64):
    t=time.monotonic_ns();os.pwrite(fd,j.to_bytes(4,'little'),0)
    cur=os.fstat(fd);elapsed.append(time.monotonic_ns()-t)
    checks+=1;equal+=cur.st_ctime_ns==prev.st_ctime_ns
    both+=cur.st_ctime_ns==prev.st_ctime_ns and cur.st_mtime_ns==prev.st_mtime_ns
    delta.append(cur.st_ctime_ns-prev.st_ctime_ns);prev=cur
  finally:os.close(fd);os.unlink(path)
 print(root,'checks',checks,'equal_ctime',equal,'equal_both',both,'median_ctime_delta_ns',statistics.median(delta),'median_write_stat_ns',statistics.median(elapsed))
for root in sys.argv[1:]:probe(root)
# Idealized coarse rounded-down timestamp; next ordinary write 1ms after
# diskSettled observes ctime older than 25ms. No Linux-specific claim.
for grain in (1,10,25,100,1000,2000):
 same=0
 for phase in range(grain*100):
  age=phase/100
  settled=max(age,25.01)
  same+=int((settled+1)//grain)==0
 print('model grain_ms',grain,'equal fraction',same/(grain*100))

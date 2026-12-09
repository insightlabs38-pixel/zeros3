"""Compare materialization only, with matched fsync and ext4 receipts."""
import os, random, tempfile, time
from pathlib import Path

N=2<<20
ZERO=bytes(64<<10)
def counters():
 return {k.strip(":"):int(v) for k,v in (r.split() for r in Path("/proc/self/io").read_text().splitlines())}
def once(label):
 before=counters()
 with tempfile.TemporaryDirectory() as dd:
  p=Path(dd);st=time.monotonic_ns();cpu=time.thread_time_ns()
  with (p/"reserve.tmp").open("xb",buffering=0) as f:
   if label=="alloc":os.posix_fallocate(f.fileno(),0,N)
   else:
    for _ in range(32):
     assert f.write(ZERO)==len(ZERO)
   os.fsync(f.fileno())
  os.replace(p/"reserve.tmp",p/"reserve")
  d=os.open(p,os.O_RDONLY|os.O_DIRECTORY)
  try:os.fsync(d)
  finally:os.close(d)
  cpu=time.thread_time_ns()-cpu;elapsed=time.monotonic_ns()-st;after=counters()
  x=p/"reserve"
  assert x.stat().st_blocks*512==N and x.read_bytes()==bytes(N)
  return elapsed,cpu,after["write_bytes"]-before["write_bytes"],after["syscw"]-before["syscw"]
if __name__=="__main__":
 rng=random.Random(362)
 print("round lane wall_ns thread_cpu_ns process_write_bytes write_syscalls")
 for i in range(24):
  lanes=["writeA","writeB","alloc"];rng.shuffle(lanes)
  for kind in lanes:print(i,kind,*once(kind),flush=True)

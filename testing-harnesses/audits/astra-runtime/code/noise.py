"""Bracket a single signed process with the same CPU-only reference.
Do not overlap the probes with the measured process. Guest steal is
aggregate across allowed CPUs, not an attribution to a specific task.
Time and CPU are descriptive controls only. Never correct a result by
scaling it by the reference speed."""
import os,resource,subprocess,sys,time,zlib
from pathlib import Path
affinity={'cpu'+str(n) for n in os.sched_getaffinity(0)}
def counters():
    rows=[list(map(int,f[1:9])) for line in Path('/proc/stat').read_text().splitlines()
          if (f:=line.split()) and f[0] in affinity]
    return len(rows),sum(map(sum,rows)),sum(r[7] for r in rows)
# Fixed literal/copy CPU control. Warm pages once in the parent.
data=bytes(range(256))*4096
packed=zlib.compress(data,1)
def ref(when):
    assert zlib.decompress(packed)==data
    w=time.monotonic_ns()
    cpu=time.process_time_ns()
    for i in range(96):
        if zlib.decompress(packed)!=data:
            raise RuntimeError("reference")
    c=(time.process_time_ns()-cpu)/1e6
    elapsed=(time.monotonic_ns()-w)/1e6
    print('probe='+when,'zlib='+zlib.ZLIB_RUNTIME_VERSION,'MiB=96',
          f'cpuMS={c:.3f} wallMS={elapsed:.3f}',flush=True)
ref('before')
n,a,b=counters()
subprocess.run(sys.argv[1:],check=True)
m,c,d=counters()
u=resource.getrusage(resource.RUSAGE_CHILDREN)
print('process',*(f'{k}={getattr(u,"ru_"+k)}' for k in
      'utime stime maxrss minflt majflt inblock oublock nvcsw nivcsw'.split()))
print(f'guestCPUs={n} endCPUs={m} ticks={c-a} stealTicks={d-b}')
ref('after')

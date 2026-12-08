import pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1])
fmt=r'MA620 shape=(\w+) rules=\d+ sample=(\d+) reps=2 cpuNS=(\d+) wallNS=(\d+) allocB=(\d+) report=([0-9a-f]{64})'
print('cpu\tshape\tarm\tmedian_cpu_ns\tmedian_wall_ns\tmedian_alloc_B\treport_sha256')
reports={}
for pin in sorted(root.glob('pin-*')):
 for f in sorted(pin.glob('*.log')):
  for shape in ('ordinary','wide','dense'):
   rr=[x for x in re.findall(fmt,f.read_text()) if x[0]==shape]
   assert len(rr)==9 and sorted(int(x[1]) for x in rr)==list(range(9)),(f,shape)
   checks={x[-1] for x in rr}
   assert len(checks)==1
   h=checks.pop()
   assert h==reports.setdefault(shape,h),(f,shape)
   print(pin.name,shape,f.stem,*(int(statistics.median(int(x[i]) for x in rr)) for i in (2,3,4)),h,sep='\t')
assert len(reports)==3

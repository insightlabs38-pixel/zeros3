import pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1])
rx=r'MA(630|620) shape=(\S+) (?:rules=\d+ )?sample=(\d+) (?:reps=\d+ )?cpuNS=(\d+) wallNS=(\d+) allocB=(\d+) report=([a-f0-9]{64})'
par={}
print('cpu\tgroup\tshape\tarm\tCPU_ns\twall_ns\talloc_B\treport')
for pin in sorted(p.glob('pin-*')):
 for f in sorted(pin.glob('*.log')):
  d={}
  for g,sh,s,c,w,a,h in re.findall(rx,f.read_text()):
   assert h==par.setdefault((g,sh),h),(f,g,sh)
   d.setdefault((g,sh),[]).append((int(s),int(c),int(w),int(a)))
  for (g,sh),r in sorted(d.items()):
   assert sorted(x[0] for x in r)==list(range(7 if g=='630' else 9))
   print(pin.name,g,sh,f.stem,*(int(statistics.median(x[i] for x in r)) for i in (1,2,3)),par[g,sh],sep='\t')

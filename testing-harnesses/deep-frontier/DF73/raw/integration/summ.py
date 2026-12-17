import sys,re,statistics as st,collections
d=collections.defaultdict(list)
for f in sys.argv[1:]:
  for l in open(f):
    m=re.match(r'(\S+?)\.test:(\S+) r\d+ (Benchmark\S+)-\d+\s+\d+\s+(\d+) ns/op',l)
    if m: d[(m.group(3),m.group(1))].append(int(m.group(4)))
benches=sorted({b for b,_ in d})
for b in benches:
  base=st.median(d[(b,'base')])
  row=[f"{b:40s} base {base/1e6:8.2f} ms"]
  for a in ('baseAA','comb'):
    if (b,a) in d: row.append(f"{a} {st.median(d[(b,a)])/base:.3f}x")
  print('  '.join(row))

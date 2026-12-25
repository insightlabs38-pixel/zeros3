from pathlib import Path
import re,statistics,sys,collections
def ms(s):
 for unit,k in [('ns',1e-6),('µs',1e-3),('us',1e-3),('ms',1),('s',1000)]:
  if s.endswith(unit):return float(s[:-len(unit)])*k
rows=collections.defaultdict(list);family=None;size=None
for l in Path(sys.argv[1]).read_text().splitlines():
 m=re.search(r'family=(\S+) source=',l)
 if m:family=m[1];size='large'
 m=re.search(r'family=(\S+) small=(\d+) records=',l)
 if m:family=m[1];size=m[2]
 m=re.search(r'mode=(\d+) rep=(\d+) native_pack=(\d+) dictionary_payload=(\d+) hits=(\d+) later_hits=(\d+) later_sample=(\d+) wall=(\S+)',l)
 if m:rows[(family,size,int(m[1]))].append([*map(int,m.groups()[2:7]),ms(m[8])])
 m=re.search(r'small=\d+ mode=(\d+) rep=(\d+) native_pack=(\d+) dictionary_payload=(\d+) probe_bytes=(\d+) reused=(\d+) wall=(\S+)',l)
 if m:rows[(family,size,int(m[1]))].append([*map(int,m.groups()[2:6]),ms(m[7])])
print('family,size,mode,samples,pack,dictionary,hits_or_probe_bytes,later_hits_or_reused,later_sample_or_wall_ms,wall_ms_if_large')
for k,v in rows.items():print(','.join(map(str,[*k,len(v),*[statistics.median(col) for col in zip(*v)]])))

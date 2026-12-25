from pathlib import Path
import re,sys,collections
p=Path(sys.argv[1]);native={};arms=collections.defaultdict(dict);family=None;mode=None
for l in p.read_text().splitlines():
 m=re.search(r'=== RUN   TestBacklogRootChain471Multi/(\S+)',l)
 if m:family=m[1]
 m=re.search(r'native_complete_pack_bytes=(\d+) native_unique_cdc_chunks=(\d+) stored_dict_payload=(\d+)',l)
 if m:native[family]=tuple(map(int,m.groups()))
 m=re.search(r'group=(\d+) anchor=(\w+) wire=(\d+) unique_records=(\d+) root_refs=(\d+) encode=(\S+)',l)
 if m:
  mode=(int(m[1]),m[2]);arms[family][mode]={'wire':int(m[3]),'unique':int(m[4]),'refs':int(m[5]),'encode':m[6],'ranges':collections.defaultdict(list)}
 m=re.search(r'root=(\d+) range_size=(\d+) queries=(\d+) records=(\d+) max_records=(\d+) stored=(\d+) wall=(\S+)',l)
 if m:
  arms[family][mode]['ranges'][int(m[2])].append(tuple(map(int,m.groups()[:6]))+(m[7],))
for f,modes in arms.items():
 print(f,'native pack/uniqueCDC/dict payload',native.get(f))
 for mode,a in modes.items():
  print(' ',mode,a['wire'],a['unique'],a['refs'],a['encode'],'vs group1',round(a['wire']/modes[(1,'false')]['wire'],5) if (1,'false') in modes else '?')
  for size,v in a['ranges'].items():print('  range',size,'roots',len(v),'queries',sum(x[2] for x in v),'records',sum(x[3] for x in v),'max',max(x[4] for x in v),'stored',sum(x[5] for x in v))

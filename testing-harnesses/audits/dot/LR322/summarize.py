import pathlib,re,sys,collections
p=pathlib.Path(sys.argv[1])
print('cohort\tlane\troots\tlogical\tcharged\tcomponent_charged\tmax_decoded\tmax_encoded\tcold_worst\tsurvivor_bytes\tsurvivor_shared')
for f in sorted(p.glob('*.log')):
 assert f.read_text().splitlines()[-1]=='PASS'
 r=collections.defaultdict(list)
 for parts in re.findall(r'LR321 lane=(\w+) roots=(\d+) logical=(\d+) full=(\d+) shared=(\d+) maxDecoded=(\d+) maxEncoded=(\d+) coldWorst=(\d+) survivor=(\d+) survivorShared=(\d+) encodeNS=\d+ exact=true',f.read_text()):
  r[parts[0]].append(parts[1:])
 assert len(r)==5 and all(len(x)==2 and x[0]==x[1] for x in r.values())
 for lane,rows in r.items():print(f.stem,lane,*rows[0],sep='\t')

import re,statistics,collections,json,sys
x=collections.defaultdict(list)
for line in open(sys.argv[1]):
 m=re.search(r'paired (\w+) repeat=(\d+) memo=(\w+) pass=(\d+) elapsed_ns=(\d+) allocated=(\d+) hits=(\d+) encoded=(\d+) avoided=(\d+)',line)
 if m:
  name,rep,memo,phase,*v=m.groups();x[name,memo,int(phase)].append(list(map(int,v)))
print(json.dumps([{"name":k[0],"memo":k[1]=="true","pass":k[2],"samples":len(x[k]),**dict(zip(["median_elapsed_ns","median_allocated","median_hits","median_encoded","median_avoided"],[statistics.median([v[i] for v in x[k]]) for i in range(5)]))} for k in sorted(x)],indent=2))

from pathlib import Path
import re
P=Path(__file__).parent
data={}
for line in (P/'return532-native.txt').read_text().splitlines():
 if 'client_return_input=' not in line:continue
 m=re.search(r'family=(\S+) hold=(\w+) original_remote=(\d+) reserved_bytes=(\d+) client_return_input=(\d+) ingest\(get,put,del,getB,putB\)=\[([^]]+)\] place=\[([^]]+)\] proof=\[([^]]+)\].*final_remote=(\d+)',line)
 if not m:raise ValueError(line)
 family,held,orig,res,client,ing,place,proof,final=m.groups()
 ints=lambda x:list(map(int,x.split()))
 data[family,held]=[int(orig),int(res),int(client),ints(ing),ints(place),ints(proof),int(final)]
p_npm=65/884
for family in ('ELF','DEX'):
 a,b=data[family,'false'],data[family,'true']
 assert a[2]==b[2] and a[3]==b[3]
 held=b[1];extra=b[6]-a[6]
 save_put=a[4][4]-b[4][4]
 save_get=a[4][3]-b[4][3]
 extra_proof=b[5][3]-a[5][3]
 g=save_get-extra_proof
 assert min(held,extra,save_put,g)>0
 print(f'{family} held={held} final_extra={extra} avoided_putB={save_put} avoided_getB={save_get} excess_proof_getB={extra_proof} net_getB={g} avoided_put_requests={a[4][1]-b[4][1]} avoided_get_requests_net={a[4][0]-b[4][0]-(b[5][0]-a[5][0])}')
 for prob in (1,.5,.1,p_npm):
  for days in (7,30,90):
   for after in (0,30,90):
    # Fixed TTL cost for misses and hits; extra retained bytes after return.
    # No charge for compute or requests; actual provider pricing is separate.
    byte_days=held*days+prob*extra*after
    print(f' p={prob:.6f} hold_days={days} extra_after_days={after} threshold_equal_put_get_price_in_storage_days={byte_days/(prob*(save_put+g)):.3f} get_only={byte_days/(prob*g):.3f} put_only={byte_days/(prob*save_put):.3f}')

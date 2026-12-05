import json,sys
for l in open(sys.argv[1]):
    r=json.loads(l)
    if r.get('kind')=='F20_APPLY': print('apply',r['epoch'],r['puts'],r['deletes'],r['prunes'],round(r['cpu_s'],1)); continue
    ru=r.get('reuse') or {}
    ru={k:v for k,v in ru.items() if v} if isinstance(ru,dict) else ru
    print(r.get('phase'),r.get('epoch'),r.get('bin'),r.get('rc'),round(r.get('cpu_s',0),2),round(r.get('wall_s',0),2),r.get('plancache'),r.get('alloc'),r.get('changes'),r.get('plan_sha'),ru, r.get('stderr','')[:300])

from decimal import Decimal as D
from model import *
p={'storage_gib_month':'2','cpu_core_hour':'3','egress_gib':'4','read_million':'5','write_million':'7','physical_write_gib':'11','memory_gib_hour':'13'}
a,m=delta_cost(p,{'storage_byte_days':GIB*30,'core_seconds':3600,'outbound_bytes':-GIB,'read_requests':1000000,'write_requests':None,'physical_write_bytes':GIB,'memory_byte_hours':GIB})
assert a=={'storage_byte_days':D(2),'core_seconds':D(3),'outbound_bytes':D(-4),'read_requests':D(5),'physical_write_bytes':D(11),'memory_byte_hours':D(13)} and m==['write_requests']
assert months_to_balance(p,GIB,3600)==D('1.5')
assert months_to_balance(p,0,3600) is None
q=list(scenarios(p,D(30),D(1)))
assert len(q)==10 and q[0]['break_even_months_proxy']>0 and q[-1]['known_net']>0 and q[-2]['known_net']>0
assert q[6]['known_net']<0 and q[7]['known_net']<0
assert all('core_seconds' in x['unpriced_terms'] for x in q[2:])
print('exact units, signs, unknown costs and threshold assertions PASS')

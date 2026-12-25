"""Reference-only resource-price sheet. Deltas are candidate minus incumbent.
Positive delta costs money; negative saves money. Decimal for exact units.
No default provider or current price assumption, no native policy.
"""
from decimal import Decimal as D
import json,argparse
GIB=D(2)**30;HOUR=D(3600);MONTH_DAYS=D(30)
ZERO=D(0)
def dec(x):return D(str(x))
def delta_cost(price,usage):
    # Any missing required measurements remain explicitly unpriced.
    units={'storage_byte_days':('storage_gib_month',GIB*MONTH_DAYS),
           'core_seconds':('cpu_core_hour',HOUR),
           'outbound_bytes':('egress_gib',GIB),
           'read_requests':('read_million',D(10)**6),
           'write_requests':('write_million',D(10)**6),
           'physical_write_bytes':('physical_write_gib',GIB),
           'memory_byte_hours':('memory_gib_hour',GIB)}
    costs={};missing=[]
    for key,val in usage.items():
        if key not in units:raise ValueError("unknown resource "+key)
        if val is None:missing.append(key);continue
        p,scale=units[key]
        if p not in price or price[p] is None:missing.append(p);continue
        cost=dec(val)*dec(price[p])/scale
        costs[key]=cost
    return costs,missing
def months_to_balance(price,saved_bytes,one_off_core_seconds,extra_bytes=0):
    if saved_bytes<=0 or dec(price['storage_gib_month'])<=0:return None
    c=dec(one_off_core_seconds)*dec(price['cpu_core_hour'])/HOUR
    return (c+dec(extra_bytes)*dec(price['physical_write_gib'])/GIB)/(dec(saved_bytes)*dec(price['storage_gib_month'])/GIB)
def scenarios(price,days,core_fraction):
    # 478 default-budget final epoch physical and compression-only elapsed
    # difference; a hypothetical core fraction, not measured process CPU.
    for family,saved,elapsed in [('ELF',77824,D('0.047907710')),('DEX',57344,D('0.007957965'))]:
        usage={'storage_byte_days':-dec(saved)*days,'core_seconds':elapsed*core_fraction}
        c,m=delta_cost(price,usage)
        yield {'case':'478 '+family,'cost_components':c,'unpriced_terms':m,'known_net':sum(c.values(),ZERO),
               'break_even_months_proxy':months_to_balance(price,saved,elapsed*core_fraction),
               'qualification':'compression wall proxy only; lifetime not observed'}
    # 338 actual bytes before/after old retained root release. One month
    # of old retained overhead followed by caller specified days after release.
    for fraction,inc,fold,extra,overwrite in [(10,4279711,3868157,69506,61328-376),(30,4279871,3014797,58940,48208-880),(70,4279894,1311882,24997,22000-914),(95,4279672,242034,32575,5616-229)]:
        saved=inc-fold;usage={'storage_byte_days':dec(extra)*MONTH_DAYS-dec(saved)*days,
                             'physical_write_bytes':None,'core_seconds':None}
        c,m=delta_cost(price,usage)
        yield {'case':'338 fold '+str(fraction)+'%','cost_components':c,'unpriced_terms':m,'known_net':sum(c.values(),ZERO),
               'storage_only_days_after_30_day_retention':MONTH_DAYS*dec(extra)/dec(saved),
               'logical_extra_metadata_bytes':overwrite,'qualification':'metadata writes measured logical bytes; physical writes and CPU unpriced; no lifetime claim'}
    # If wrapper is sent once in place of all individual full bundle files,
    # hypothetical outbound cost difference. Actual tool did not transmit.
    for code,original,shared in [('479 7 roots',14194515,2034208),('479 17 roots',34471940,2043928),('484 4 roots',1856937,1857666),('484 6 roots',3020573,3021566)]:
        c,m=delta_cost(price,{'outbound_bytes':dec(shared-original),'core_seconds':None,'write_requests':None})
        yield {'case':code,'cost_components':c,'unpriced_terms':m,'known_net':sum(c.values(),ZERO),
               'qualification':'counterfactual one transfer; reference wrapper is not a production format'}
def main():
    p=argparse.ArgumentParser();p.add_argument('price_file');p.add_argument('--days',default='30');p.add_argument('--core-fraction',default='1');args=p.parse_args()
    price=json.load(open(args.price_file));days=dec(args.days);fraction=dec(args.core_fraction)
    if days<0 or not ZERO<=fraction<=D(1):raise ValueError('nonnegative days and core fraction in [0,1]')
    for k,v in price.items():
        if v is not None and dec(v)<0:raise ValueError("negative price assumption")
    for x in scenarios(price,days,fraction):print(json.dumps(x,default=str,sort_keys=True))
if __name__=='__main__':main()

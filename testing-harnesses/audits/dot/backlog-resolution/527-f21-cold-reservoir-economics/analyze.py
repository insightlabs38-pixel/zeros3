from pathlib import Path
from collections import defaultdict
import csv,math
P=Path(__file__).parent
def read(name):
    with (P/name).open() as f:return list(csv.DictReader(f,delimiter='\t'))
GIB_MONTH=2**30*30
# Use the exact original F21 measured pricing rows. The cold base must remain
# available after it serves its dependent, until the dependent is released.
# A TTL is causal: an arrival later than TTL is a miss, but holding cost is paid.
for fname in ('step1_step1-arrivals.tsv','step1_archive-arrivals.tsv'):
    rows=read(fname);assert len(rows)==96 and all(int(r['read_bad'])==0 for r in rows)
    for basis in ('m','p'):
        print(f'profile={fname} basis={basis} n={len(rows)}')
        for horizon in (30,90,180,365,730,math.inf):
            hot=hold=cpu=0.;hits=0
            for r in rows:
                before,after=float(r['T_before_d']),float(r['T_after_d'])
                c=float(r['C_'+basis]);s=float(r['G_live_'+basis])-float(r['G_nat_'+basis])
                assert abs(s-c-float(r['net_after_'+basis]))<1e-9
                if before<=horizon:
                    hits+=1;hot+=s*after;hold+=c*(before+after);cpu+=float(r['dcpu_s'])
                else:hold+=c*horizon
            h,b=hot/GIB_MONTH,hold/GIB_MONTH;cpu/=3600
            print(f' ttl_days={horizon} observed_hits={hits} hot_GiBmonth={h:.8f} cold_GiBmonth={b:.8f} price_ratio_ceiling={h/b:.6f} extra_CPUh={cpu:.6f} CPU_price_ceiling_at_free_cold={h/cpu if cpu else math.inf:.6f}')
            for u in (0,.25,1,4):
                # Sensitivity only: additional non-returning cohort's cost is unknown.
                # u multiplies the measured aggregate held byte-time, not measured hit rate.
                ratio=h/(b*(1+u))
                v=[h-p*b*(1+u) for p in (.01,.05,.1,.2,.5,1)]
                print(f'  unseen_hold_cost_multiple={u} price_ratio_ceiling={ratio:.6f} net_storage='+','.join(f'{z:.6f}' for z in v))
# Full F20 public-release-order trace (not dates). A stable version is retired
# from keep-last-2 upon its second successor. Only events after that point
# count as a late return. Exclude whole rank-inconsistent package sequences in
# the primary calculation rather than quietly repairing prior source data.
d=defaultdict(list)
for r in read('f20-lines-arrivals.tsv'):d[r['package']].append(r)
valid={};invalid=[]
for pkg,rs in d.items():
    versions=[rs[0]['base']]+[r['version'] for r in rs]
    pos={v:i for i,v in enumerate(versions)}
    errs=sum(r['base'] not in pos or i-pos.get(r['base'],i)!=int(r['base_publish_rank']) for i,r in enumerate(rs,1))
    if errs:invalid.append((pkg,errs));continue
    assert len(pos)==len(versions)
    refs=defaultdict(list)
    for i,r in enumerate(rs,1):refs[r['base']].append(i)
    events=[]
    for i,v in enumerate(versions[:-2]):
        prune=i+2;follow=len(versions)-1-prune
        hits=[x-prune for x in refs[v] if x>prune]
        events.append((follow,min(hits) if hits else None))
    valid[pkg]=events
print('rank_excluded',invalid)
for group,packs in [('all_rank_verified',list(valid)),('F21_rank_verified',[p for p in ('axios','express','protobufjs','react','typescript') if p in valid])]:
    ev=[x for p in packs for x in valid[p]]
    print(f'group={group} packages={len(packs)} pruned_candidates={len(ev)}')
    for h in (4,8,16,32,64,128):
        eligible=[x for x in ev if x[0]>=h]
        hits=sum(x[1] is not None and x[1]<=h for x in eligible)
        print(f' release_horizon={h} complete_exposure={len(eligible)} right_censored={len(ev)-len(eligible)} later_return={hits} no_use={len(eligible)-hits} no_use_share={(len(eligible)-hits)/len(eligible):.6f}')
    print(' observed_any_late_return',sum(x[1] is not None for x in ev),'observed_no_late_return',sum(x[1] is None for x in ev))

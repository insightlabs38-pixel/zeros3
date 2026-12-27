"""Reference: approximate integer preview + exact lossless residual on actual native scientific fields."""
import sys,math,json,hashlib
from pathlib import Path
import numpy as np
ns={};src=Path(sys.argv[1]).read_text();exec(src[:src.index('for p in sorted(Path(sys.argv[1])')],ns)
zs,uz,shuffle,ush,parse=ns['zs'],ns['unzip'],ns['shuffle'],ns['unshuffle'],ns['parse']
rng=np.random.default_rng(2309)
def qencode(a,e):
 r=a/(2*e)
 if not np.isfinite(r).all() or np.max(np.abs(r))>=2**62:return None
 codes=np.rint(r).astype('<i8');q=(codes.astype('<f8')*(2*e)).astype('<f8')
 err=q-a
 if not np.isfinite(q).all():return None
 return codes,q,err
def test(p):
 fields,ratios,blocks,rawfiles,headers,fs=parse(p);records=[]
 for key,b in sorted(blocks.items()):
  raw=b['raw'];a=np.frombuffer(raw,dtype='<f8');field=fields[key[2]]
  exact=min(len(zs(raw)),len(zs(shuffle(raw))))+37
  rec={'key':key,'field':field,'bytes':len(raw),'exact_wire':exact}
  if not np.isfinite(a).all() or np.ptp(a)==0:
   rec['status']='opaque-or-constant';records.append(rec);continue
  e0=float(np.ptp(a))*1e-3
  if e0<=0 or not math.isfinite(e0):rec['status']='unsupported-bound';records.append(rec);continue
  sample=a[rng.choice(len(a),size=min(len(a),2048),replace=False)]
  uniq,count=np.unique(sample,return_counts=True);j=int(np.argmax(count));modal=float(uniq[j]);mass=float(count[j]/len(sample))
  bound=e0
  if modal!=0 and mass>=.10:
   n=math.ceil(abs(modal)/(2*e0));candidate=abs(modal)/(2*n)
   if .99*e0<=candidate<=e0:bound=candidate
  a0=qencode(a,e0);a1=qencode(a,bound)
  if a0 is None or a1 is None:rec['status']='unsupported-codes';records.append(rec);continue
  rec['modal_sample_mass']=mass;rec['bound_ratio']=bound/e0
  for arm,(ee,z) in enumerate(((e0,a0),(bound,a1))):
   codes,q,err=z
   # Strict actual error bound for every finite value, not only sample.
   if np.max(np.abs(err))>e0:rec['status']='strict-error-refused';break
   packed_codes=zs(shuffle(codes.tobytes()))
   residue=np.bitwise_xor(np.frombuffer(raw,dtype='<u8'),q.view('<u8')).tobytes()
   packed_resid=zs(shuffle(residue))
   # Exact independent decoder, no floating approximation treated as original.
   cc=np.frombuffer(ush(uz(packed_codes)),dtype='<i8');qq=(cc.astype('<f8')*(2*ee)).astype('<f8')
   rr=np.frombuffer(ush(uz(packed_resid)),dtype='<u8')
   restored=np.bitwise_xor(qq.view('<u8'),rr).tobytes()
   assert restored==raw
   rec['arm'+str(arm)]={'max_abs_error':float(np.max(np.abs(err))),'mean_bias_over_bound':float(np.mean(err)/e0),'rmse_over_bound':float(np.sqrt(np.mean(err**2))/e0),'preview_wire':len(packed_codes)+45,'residual_wire':len(packed_resid)+37,'exact_combined_wire':len(packed_codes)+len(packed_resid)+82}
  else:rec['status']='exact-with-preview'
  records.append(rec)
 ok=[r for r in records if r['status']=='exact-with-preview'];changed=[r for r in ok if r['bound_ratio']<1]
 result={'fixture':p.name,'source_sha':hashlib.sha256(p.read_bytes()).hexdigest(),'planes':len(records),'qualified':len(ok),'bound_changed':len(changed),'exact_baseline_on_qualified':sum(r['exact_wire'] for r in ok),'preview_wire_on_qualified':sum(r['arm1']['preview_wire'] for r in ok),'combined_exact_on_qualified':sum(r['arm1']['exact_combined_wire'] for r in ok),'exact_combined_wins':sum(r['arm1']['exact_combined_wire']<r['exact_wire'] for r in ok),'status_counts':{x:sum(r['status']==x for r in records) for x in set(r['status'] for r in records)},'changed_median_abs_bias_before':float(np.median([abs(r['arm0']['mean_bias_over_bound']) for r in changed])) if changed else None,'changed_median_abs_bias_after':float(np.median([abs(r['arm1']['mean_bias_over_bound']) for r in changed])) if changed else None,'records':records}
 print(json.dumps(result,sort_keys=True))
for f in sys.argv[2:]:test(Path(f))

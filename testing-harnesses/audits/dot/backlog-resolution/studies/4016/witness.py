import pathlib,sys,json,importlib.util,hashlib
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,p):
 s=importlib.util.spec_from_file_location(name,p);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
numeric=load('n4009',base/'4009/experiment.py')
nullable=load('n4014',base/'4014/experiment.py')
cross=load('n4012',base/'4012/experiment.py')
m=numeric.m
# Canonical field order equivalent to 4009 (count, finite bounds, null flag).
# This is the same already-qualified nullable source metadata calculation.
old=nullable.nullable
def canonical(a,b):
 data,counts,empty=old(a,b);out=[]
 for raw in m.m.fields(data)[7]:
  f=m.raws(raw);out.append(m.bf(7,b''.join(v for k in (1,3,10)for n,v in f if n==k)))
 return b''.join(out),counts,empty
nullable.nullable=canonical
def main(root):
 import contextlib,io
 root=pathlib.Path(root);root.mkdir(parents=True,exist_ok=True);cases=[]
 for cohort,mod in [('ordinary',numeric),('nullable',nullable),('cross-block',cross)]:
  d=root/cohort;d.mkdir(exist_ok=True);buf=io.StringIO()
  with contextlib.redirect_stdout(buf):mod.main(d)
  receipt=json.loads(buf.getvalue())
  for f in receipt['files']:
   codec=f['codec'];paths=[d/f'{codec}-{i}.orc'for i in range(2)];merged=d/f'{codec}-merged.orc'
   b=merged.read_bytes();info=m.tail(b);source=[]
   for p in paths:
    raw=p.read_bytes();source.append({'path':str(p.relative_to(root)),'sha':hashlib.sha256(raw).hexdigest(),'bytes':len(raw)})
   cases.append({'cohort':cohort,'codec':codec,'sources':source,'merged':str(merged.relative_to(root)),'sha':hashlib.sha256(b).hexdigest(),'bytes':len(b),'stripeBytes':info['bodyEnd']-3})
 print(json.dumps({'cases':cases},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])

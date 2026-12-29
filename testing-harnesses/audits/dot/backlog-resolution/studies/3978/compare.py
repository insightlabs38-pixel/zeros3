import json,sys
a,b=map(lambda p:json.load(open(p)),sys.argv[1:3])
assert len(a)==len(b)==2
for x,y in zip(a,b):
 assert set(x)==set(y)
 for k in x:
  if not k.endswith('NS'):assert x[k]==y[k],k
print('Exact non-timing receipts match')

import json,sys
K=sys.argv[1].split(',')
r=json.load(sys.stdin)
print(sys.argv[2] if len(sys.argv)>2 else '', ' '.join(f'{k}={r.get(k)}' for k in K))

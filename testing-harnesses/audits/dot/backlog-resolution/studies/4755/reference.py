import json
p=json.load(open('studies/4753/out/reference.json'));q=json.load(open('studies/4754/out/reference.json'));q[0]['profile']='v2.0.0-no-vacuum';p+=q;z=json.load(open('studies/4756/out/reference.json'));z[0]['profile']='v2.0.0-large-delete';p+=z
print(json.dumps(p,separators=(',',':')))

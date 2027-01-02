import json,numpy as np,time
from fastembed import TextEmbedding
m=TextEmbedding('sentence-transformers/all-MiniLM-L6-v2',threads=4)
T=[json.loads(l)['definition'] for l in open('pend.jsonl')]
order=sorted(range(len(T)),key=lambda i:len(T[i])); t=time.time()
out=np.zeros((len(T),384),'<f4')
for k,v in enumerate(m.embed([T[i] for i in order],batch_size=256)):
    out[order[k]]=v
    if k%10000==0: print(k,time.time()-t,flush=True)
out.tofile('vec.f32')
Q=["a large wild cat with stripes","feeling of intense joy","device for measuring temperature","to move quickly on foot","a musical instrument with strings","someone who studies the stars","small body of standing water","dishonest person who steals","a disease caused by a virus","unit of electric current","covering for the head","the act of refusing to work","a building where books are kept","hot liquid rock","a person who rules a country","tool for cutting wood","soft cheese made in france","to speak very quietly","part of a flower","ancient warship"]
np.array(list(m.embed(Q)),dtype='<f4').tofile('q.f32'); json.dump(Q,open('q.json','w')); print('done',time.time()-t)

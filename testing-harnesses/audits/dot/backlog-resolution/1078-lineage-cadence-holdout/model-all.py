import collections,datetime,json,math,pathlib,statistics
p=pathlib.Path(__file__).parent
r=json.loads((p/'descriptor-receipts.json').read_text())
valid={"application/vnd.oci.image.layer.v1.tar+gzip","application/vnd.docker.image.rootfs.diff.tar.gzip"}
def features(x):
 d=collections.defaultdict(lambda: {"pos":[],"manifest":set(),"n":None})
 for m in x["images"]:
  if not m["platform"].startswith("linux;"):continue
  for j,l in enumerate(m["layers"]):
   if l["mime"] not in valid:continue
   e=d[l["id"]];assert e["n"] is None or e["n"]==l["n"]
   e["n"]=l["n"];e["pos"].append(j/max(1,len(m["layers"])-1));e["manifest"].add(m["platform"])
 return {k:{"size":v["n"],"ordinal":min(3,int(statistics.mean(v["pos"])*4)),"platforms":min(3,len(v["manifest"]))} for k,v in d.items()}
def stamp(x):return datetime.datetime.fromisoformat(x["date"])
events=sorted(r,key=stamp)
curr={};ages={};ever=collections.defaultdict(set);pending={};seen=[];train=[];pred=[];reports=[]
def estimate(rows,feat,keys,weighted=False):
 matches=[z for z in rows if all(z[k]==feat[k] for k in keys)]
 # fixed shrinkage in units of eight average count/byte samples; no fit on future holdout
 def wt(z):return max(1,z["size"]) if weighted else 1
 scale=(sum(wt(z) for z in rows)/len(rows)) if rows else 1
 prior=(sum(wt(z)*z["y"] for z in rows)+0.5*scale)/(sum(wt(z) for z in rows)+scale) if rows else .5
 scale=(sum(wt(z) for z in rows)/len(rows)) if rows else 1
 den=sum(wt(z) for z in matches)
 return (sum(wt(z)*z["y"] for z in matches)+8*scale*prior)/(den+8*scale)
model={"global":([],False),"family":(["family"],False),"ordinal":(["ordinal"],False),"size":(["band"],True),"family-ordinal":(["family","ordinal"],False),"shared":(["known_elsewhere","cross"],True),"family-size":(["family","band"],True),"prior-present":(["prior_present"],False),"prior-age":(["age"],True),"family-age":(["family","age"],True)}
for ev in events:
 f=ev["family"];t=stamp(ev);new=features(ev);prev=curr.get(f)
 if f in pending:
  for z in pending.pop(f):
   z["y"]=int(z["id"] in new);z["resolved"]=t.isoformat();train.append(z)
   if "p" in z:pred.append(z)
 # label resolution at this observed update precedes forecasts of newly born refs here
 births=[]
 if prev is not None:
  for k,v in new.items():
   b={"id":k,"family":f,"epoch":ev["epoch"],"born":t.isoformat(),"size":v["size"],"band":max(0,int(math.log2(max(1,v["size"])))//4),"ordinal":v["ordinal"],"platforms":v["platforms"],"known_elsewhere":int(bool(ever[k]-{f})),"cross":int(any(k in x for g,x in curr.items() if g!=f)),"prior_present":int(k in prev),"age":min(3,ages.get((f,k),0)),"train_n":len(train)}
   b["p"]={"always-hot":1.0,"always-cold":0.0}
   for name,(keys,weighted) in model.items(): b["p"][name]=estimate(train,b,keys,weighted)
   births.append(b)
  pending[f]=births
 for k in list(ages):
  if k[0]==f and k[1] not in new:del ages[k]
 for k in new:ages[(f,k)]=ages.get((f,k),0)+1
 curr[f]=new
 for k in new:ever[k].add(f)
 reports.append({"family":f,"epoch":ev["epoch"],"at":t.isoformat(),"births":len(births),"training_labels":len(train)})
def score(rows):
 if not rows:return None
 out={"count":len(rows),"bytes":sum(z["size"] for z in rows),"retained_count":sum(z["y"] for z in rows),"retained_bytes":sum(z["y"]*z["size"] for z in rows),"models":{}}
 for name in rows[0]["p"]:
  o={}
  for suffix,wt in [("count",lambda z:1),("bytes",lambda z:max(1,z["size"]))]:
   den=sum(wt(z) for z in rows)
   o["brier_"+suffix]=sum(wt(z)*(z["p"][name]-z["y"])**2 for z in rows)/den
   o["accuracy_"+suffix]=sum(wt(z)*((z["p"][name]>=.5)==bool(z["y"])) for z in rows)/den
  out["models"][name]=o
 return out
out={"reports":reports,"all_evaluable":score(pred),"october_observations":score([z for z in pred if z["epoch"]==1]),"november_holdout":score([z for z in pred if z["epoch"]==2]),"censored_final":sum(map(len,pending.values())),"predictions":pred}
# Causality invariant: every resolved training event is observed, timestamps in strict order;
# predictions for same source report never depend on subsequent births in that report.
assert all(stamp({"date":z["born"]})<stamp({"date":z["resolved"]}) for z in pred)
(p/"results-all.json").write_text(json.dumps(out,indent=2))
print(json.dumps({k:v for k,v in out.items() if k not in ("reports","predictions")},indent=2))

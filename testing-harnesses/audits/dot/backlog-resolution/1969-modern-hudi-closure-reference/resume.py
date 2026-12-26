import produce as p
import pathlib,json,hashlib
from hudi import HudiTable
root=p.root;allreceipts=[]
def save(): (root/"producer-receipts.json").write_text(json.dumps({"version":p.__version__,"snapshots":allreceipts},indent=2)+"\n")
# Reconstruct the first four already-produced exact immutable captures without
# repeating writes. Original actual selected/full byte receipted lines retained.
initial={int(x.split()[1]):x.split() for x in (root.parent/"out/produce-initial.txt").read_text().splitlines() if x.startswith("cow-v9 ")}
for name,kind,version in [("cow-v9","cow",9),("mor-v9","mor",9),("cow-v8","cow",8)]:
 path=root/name;expected={}
 def apply(tab):
  for x in tab.to_pylist():expected[x["id"]]=x
 stages=[p.rows("actual-major-old",0,1800,"alpha space",1),p.rows("actual-near-old",20000,1200,"unicode-β",1),p.rows("actual-near-new",20000,125,"unicode-β",2),p.rows("stable-edit-old",30000,301,"pct%literal",1)]
 if name=="cow-v9":
  for i,tab in enumerate(stages,1):
   apply(tab);dst=root/"captures"/name/str(i);t=HudiTable(str(dst));actual=p.data(t)
   assert len(actual)==len(expected) and p.digest(actual)==p.digest(expected.values())
   slices=[]
   for sl in t.get_file_slices():
    slices.append({"file_id":p.val(sl,"file_id"),"partition":p.val(sl,"partition_path"),"base":p.val(sl,"base_file_relative_path"),"logs":p.val(sl,"log_files_relative_paths"),"creation":p.val(sl,"creation_instant_time")})
   active={x for s in slices for x in ([s["base"]] if s["base"] else [])+s["logs"]}
   rec=[]
   for f in sorted(dst.rglob("*")):
    if f.is_file():rec.append({"path":str(f.relative_to(dst)),"bytes":f.stat().st_size,"sha256":hashlib.sha256(f.read_bytes()).hexdigest()})
   line=initial[i];assert sum(x["bytes"] for x in rec)==int(line[-2])
   allreceipts.append({"table":name,"step":i,"requested":line[2],"completion":line[3],"rows":len(actual),"digest":p.digest(actual),"slices":slices,"selected":rec,"all_count":None,"all_bytes":int(line[-1]),"selected_bytes":int(line[-2]),"data_files":len(active),"metadata_files":len(rec)-len(active)})
   save()
  t=HudiTable(str(path))
 else:
  t=HudiTable.create(str(path),record_key="id",partition_by="part",ordering_fields="revision",table_type=kind,table_version=version,metadata_table_enabled=True,record_index_enabled=True,hive_style_partitioning=True,hudi_options={"hoodie.clean.automatic":"false","hoodie.compact.inline":"false"})
  for i,tab in enumerate(stages,1):
   r=t.upsert(tab) if i==3 else t.append(tab);apply(tab);allreceipts.append(p.capture(name,path,t,i,r,expected));save()
 r=t.delete("row_id < 53");expected={k:v for k,v in expected.items() if v["row_id"]>=53}
 allreceipts.append(p.capture(name,path,t,5,r,expected));save()
 if kind=="mor":
  r=t.compact();allreceipts.append(p.capture(name,path,t,6,r,expected));save()
print("actual captured steps",len(allreceipts))

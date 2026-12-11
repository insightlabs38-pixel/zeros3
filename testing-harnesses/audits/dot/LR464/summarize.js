"use strict";
const fs=require("node:fs");
const records=fs.readFileSync(process.argv[2]||"raw/replay.ndjson","utf8").trim().split("\n").map(JSON.parse);
const cells=new Map();
for(const r of records){
  const k=[r.family,r.target,r.maxPacks,r.schedule].join("/");
  if(!cells.has(k))cells.set(k,new Map());
  const row=cells.get(k);
  if(row.has(r.policy))throw Error("duplicate policy");
  row.set(r.policy,r);
}
if(cells.size!==24)throw Error("expected 24 fixed comparison cells");
const last=r=>r.phases.at(-1).physical;
console.log("cell policy delta_copy_bytes delta_final_bytes delta_peak_bytes");
for(const [k,row] of cells){
  if(row.size!==5)throw Error("incomplete cell: "+k);
  const stock=row.get("stock");
  for(const [p,r] of row){
    if(r.phases.length!==stock.phases.length || r.phases.some((s,i)=>s.live!==stock.phases[i].live))throw Error("liveness divergence");
    console.log(k,p,r.carry-stock.carry,last(r)-last(stock),r.peak-stock.peak);
  }
}

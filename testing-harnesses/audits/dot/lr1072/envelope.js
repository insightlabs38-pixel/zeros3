"use strict";
const fs=require("node:fs"),{createHash}=require("node:crypto");
function evaluate(writes,reads){
  const choices=[];
  for(const shape of ["localized","spread"]){
    for(const mode of ["rank-recluster","fixed-prefix"]){
      for(const q of ["late-hit","unchanged-hit","absent","equal-mix"]){
        const mix=q==="equal-mix"?["late-hit","unchanged-hit","absent"]:[q];
        const avg=(m,key)=>mix.map(query=>reads.find(r=>r.shape===shape&&r.mode===m&&r.query===query)[key]).reduce((x,y)=>x+y,0)/mix.length;
        const cost=m=>writes.find(r=>r.shape===shape&&r.layout===m).additional_whole_parquet_bytes;
        const writeDelta=cost(mode)-cost("append-tail");
        for(const writeWeight of [0.25,1,4])for(const readOpPenalty of [0,16384,65536]){
          const readSave=avg("append-tail","bytes")-avg(mode,"bytes")+readOpPenalty*(avg("append-tail","calls")-avg(mode,"calls"));
          const tie=readSave>0?writeDelta*writeWeight/readSave:null;
          const beatsAfter=tie===null?null:Math.floor(tie)+1;
          choices.push({shape,mode,query:q,writeDelta,writeWeight,readOpPenalty,readSave,beatsAfter});
        }
      }
    }
  }
  return choices;
}
const pinned={"write":"f8b3e8cda439a8a458f778b9ebb3b96d058fc4f0","read":"fd36f2cb4d2d574fbc5402b5282e6fb204438d6b"};
function rows(path,sha){
 const b=fs.readFileSync(path);
 if(createHash("sha1").update("blob "+b.length+"\0").update(b).digest("hex")!==sha)throw Error("receipt Git blob mismatch");
 return b.toString("utf8").trim().split("\n").map(JSON.parse);
}
process.stdout.write(JSON.stringify(evaluate(rows(process.argv[2],pinned.write),rows(process.argv[3],pinned.read)),null,2)+"\n");

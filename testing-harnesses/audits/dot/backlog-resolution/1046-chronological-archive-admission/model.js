// Pure chronological model; no user traffic collected and no store writes.
// Trace time is VLD B artifact milliseconds; region and last answer ignored.
function demand1046(data,name) {
 const rows=data.trimEnd().split(/\r?\n/); const header=rows.shift();
 if(header!=="timestamp,op,issue_region,obj_key,size,answer_region")throw Error("header");
 let last=-1; const parsed=rows.map((line,i)=>{
   const f=line.split(",");const t=Number(f[0]),n=Number(f[4]);
   if(f.length!==6||!Number.isSafeInteger(t)||t<last||!Number.isSafeInteger(n)||n<0||!["PUT","GET","DELETE"].includes(f[1]))throw Error("row "+i);
   last=t;return {t,op:f[1],id:f[3],n};
 });
 const h=3600000, result={name,rows:parsed.length,last,panels:[]};
 for(const frac of [.25,.5,.75]){
   const cut=Math.floor(last*frac),known=new Map();let unobserved=0;
   for(const r of parsed){if(r.t>=cut)break;if(r.op==="PUT")known.set(r.id,{n:r.n,birth:r.t,last:r.t,reads:0});
     else if(r.op==="DELETE")known.delete(r.id); else {const o=known.get(r.id);if(o){o.last=r.t;o.reads++}else unobserved++}}
   const outcomes=new Map([...known].map(([id,o])=>[id,{...o,stop:last,gets:0,requestBytes:0,first:null}]));
   const valid=new Set(known.keys());let laterUnobserved=0,gets=0,requestBytes=0,versionSizeMismatch=0;
   for(const r of parsed){if(r.t<cut)continue;
    if(r.op!=="GET"){if(valid.delete(r.id))outcomes.get(r.id).stop=r.t;continue}
    if(!valid.has(r.id)){laterUnobserved++;continue;}
    const o=outcomes.get(r.id);o.gets++;o.requestBytes+=r.n;if(r.n!==o.n)versionSizeMismatch++;
    if(o.first===null)o.first=r.t;gets++;requestBytes+=r.n;
   }
   const total=[...outcomes.values()].reduce((s,o)=>s+o.n,0);
   const totalByteHours=[...outcomes.values()].reduce((s,o)=>s+o.n*(o.stop-cut)/h,0);
   for(const threshold of [1,6,24,48]){
    const policies={
      "all":()=>true,
      "birth-only":o=>cut-o.birth>=threshold*h,
      "last-activity":o=>cut-o.last>=threshold*h,
      "never-read":o=>cut-o.birth>=threshold*h&&o.reads===0,
      "prior-read-required":o=>cut-o.last>=threshold*h&&o.reads>0,
      "future-oracle-no-read":o=>o.gets===0,
      "none":()=>false,
    };
    for(const [policy,select] of Object.entries(policies)){
      let cold=0,coldBytes=0,coldByteHours=0,coldGets=0,coldRequestBytes=0,readBack=0,readBackBytes=0,first24=0,recallByteHours=0;
      for(const o of outcomes.values())if(select(o)){cold++;coldBytes+=o.n;coldByteHours+=o.n*(o.stop-cut)/h;coldGets+=o.gets;coldRequestBytes+=o.requestBytes;
        if(o.gets){readBack++;readBackBytes+=o.n;if(o.first-cut<=24*h)first24++;}
        recallByteHours+=o.n*((o.first===null?o.stop:o.first)-cut)/h;
      }
      if(coldBytes>total||coldGets>gets||coldRequestBytes>requestBytes||readBack>cold||coldByteHours>totalByteHours*1.00000001)throw Error("conservation");
      result.panels.push({frac,cut,threshold,policy,known:known.size,unobserved,laterUnobserved,versionSizeMismatch,total,totalByteHours,gets,requestBytes,cold,coldBytes,coldByteHours,coldGets,coldRequestBytes,readBack,readBackBytes,first24,recallByteHours,
        // Unitless byte-hour / requested byte: multiply by independently calibrated net cost per byte-hour to price a read premium. Null when there is no read.
        breakEvenByteHoursPerReadByte:coldRequestBytes?coldByteHours/coldRequestBytes:null,
        // hypothetical immediate one-time return to hot tier, not native migration economics
        breakEvenBeforeRecallByteHoursPerObjectByte:readBackBytes?recallByteHours/readBackBytes:null});
    }
   }
 }
 return result;
}
if(typeof require!=="undefined" && require.main===module){const fs=require("fs");console.log(JSON.stringify(process.argv.slice(2).map(p=>demand1046(fs.readFileSync(p,"utf8"),p)),null,2))}

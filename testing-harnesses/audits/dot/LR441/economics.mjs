// Pass completed LR436, LR437 and LR438 focused receipts in that order.
import {readFileSync} from "node:fs";
const files=process.argv.slice(2);
if(files.length!==3)throw Error("need LR436, LR437, LR438 logs");
const parser=s=>s.split("\n").filter(l=>l.includes(" frac=")).map(l=>Object.fromEntries(l.trim().split(/\s+/).slice(1).map(x=>{const [k,v]=x.split("=");return [k,/^-?\d+$/.test(v)?Number(v):v]})));
const rs=files.flatMap((f,i)=>parser(readFileSync(f,"utf8")).map(x=>({...x,family:i===2?"multi":x.frac<0?"single":"shape"})));
for(const [g,rows] of Object.entries(Object.groupBy(rs,r=>r.family))){
 const m={};
 for(const p of ["all","screen","strata","dispersion"]){
  let a=rows.filter(x=>x.policy===p);if(!a.length)continue;
  m[p]={n:a.length,saved:a.reduce((acc,r)=>acc+r.allocated_before-r.allocated_after,0),written:a.reduce((acc,r)=>acc+r.written,0),probe:a.reduce((acc,r)=>acc+r.probe,0)};
 }
 const base=m.screen;
 for(const [p,row] of Object.entries(m)){
  const dp=row.probe-base.probe,dw=row.written-base.written,ds=row.saved-base.saved;
  console.log(g,p,JSON.stringify({...row,delta:{saved:ds,written:dw,probe:dp},incrementalWritePerSaved:ds>0?dw/ds:null}));
 }
}

// See README: ordinal service rank, not time. FIFO grouping boundary candidate
// never splits a submission or transfers durability to a different chunk.
const cuts=(sub,bLimit,rLimit=Infinity)=>{
 const out=[];let g=[],bytes=0,rows=0;
 for(const r of sub){
  if(g.length&&((bytes>0&&bytes+r.seg>bLimit)||rows+r.roots>rLimit)){
   out.push(g);g=[];bytes=rows=0;
  }
  g.push(r);bytes+=r.seg;rows+=r.roots;
 }
 if(g.length)out.push(g);
 return out;
};
const classify=(groups)=>{
 const blocked=[];let maxRoots=0,offset=0;
 for(const g of groups){
  const roots=g.reduce((a,b)=>a+b.roots,0);
  maxRoots=Math.max(maxRoots,roots);
  for(const {roots:own,kind} of g)if(kind==="put") blocked.push(offset+roots-own);
  offset+=roots;
 }
 return {barriers:groups.length,maxRoots,putRootsBeforeGroupReady:blocked};
};
const results=[];
for(const size of [64,256,1000])for(const where of ["put-first","put-middle","put-last"]){
 const del=Array.from({length:7},()=>({kind:"delete",roots:size,seg:0}));
 const puts=Array.from({length:4},()=>({kind:"put",roots:1,seg:10000}));
 if(where==="put-first")del.unshift(...puts); else if(where==="put-last")del.push(...puts);else del.splice(3,0,...puts);
 const entry={size,where,stock:classify(cuts(del,8*1024*1024)),rowBound1024:classify(cuts(del,8*1024*1024,1024)),rowBound256:classify(cuts(del,8*1024*1024,256))};
 results.push(entry);
}
console.log(JSON.stringify({schema:"lr1160/ordinal-fifo-v1",scenarios:results},null,2));

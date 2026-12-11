
const configs=[["FIFO",0,0],["2touch",0,1],["P4",4,0],["P8",8,0],["P16",16,0],["P4-G",4,2],["P8-G",8,2],["P16-G",16,2]];
const sizes=[48,63,64,65,80];
const shapes=["fit","repeat-scan","sparse-scan","burst","late-shift","cyclic","mixed-weight","oscillate"];
function trace(shape,seed,c){
 let x=seed|0,r=n=>{x^=x<<13;x^=x>>>17;x^=x<<5;return(x>>>0)%n};
 const out=[];
 for(let j=0;j<6000;j++){
  if(shape==="fit") out.push(r(c-1));
  if(shape==="repeat-scan") out.push(j%5===0?r(16):100+j%(c*3+7));
  if(shape==="sparse-scan") out.push(j%5===0?r(16):100+j);
  if(shape==="burst") out.push(j%19<12?1000+Math.floor(j/19):r(24));
  if(shape==="late-shift")out.push(j%4===0?10000+j:Math.floor(j/750)*32+r(24));
  if(shape==="cyclic")out.push(j%(c+1));
  if(shape==="mixed-weight")out.push(j%5===0?4*r(36):4*(100+j%(c*2))+1);
  if(shape==="oscillate")out.push(j%2===0?(Math.floor(j/153)%2)*64+r(32):1000+j%(c+17));
 }
 return out;
}
function trial(tape,c,[_,p,g]){
 const active=new Map,prob=new Map,ghost=new Map;
 let fit=true, bytes=0, misses=0, shifts=0, ops=0;
 const oldest=m=>m.keys().next().value;
 const evict=()=>active.delete(oldest(active));
 const remember=(k,v)=>{ghost.delete(k);ghost.set(k,v);if(ghost.size===2*c+1)ghost.delete(oldest(ghost))};
 const cap=()=>{if(active.size+prob.size>c||ghost.size>2*c)throw Error("capacity exceeded")};
 for(let i=0;i<tape.length;i++){
  const k=tape[i];
  if(active.has(k))continue;
  if(prob.has(k)){
   prob.delete(k);active.set(k,i);ops++;continue;
  }
  const cost=k%4===0?176312:58168;
  bytes+=cost;misses++;if(i>=750&&i%750<64)shifts+=cost;
  if(fit&&active.size<c){active.set(k,i);continue;}
  fit=false;
  if(!p){
   if(g&&!ghost.delete(k)){remember(k,i);continue;}
   evict();active.set(k,i);continue;
  }
  const watermark=active.values().next().value??-Infinity;
  const old=ghost.get(k);ghost.delete(k);
  if(old!==undefined&&(g!==2||old>watermark)){
   if(active.size+prob.size===c)evict();
   active.set(k,i);
  }else{
   if(prob.size===p){
    const q=oldest(prob), ts=prob.get(q);
    prob.delete(q);
    if(g!==2||ts>watermark)remember(q,ts);
   }else if(active.size+prob.size===c)evict();
   prob.set(k,i);
  }
  cap();
 }
 return [bytes,misses,shifts,ops];
}
function run(){
 let log="shape,cap,policy,medianByteRatio,medianMissRatio,medianTransitionByteRatio,medianPromotions\n";
 const med=a=>[...a].sort((x,y)=>x-y)[Math.floor(a.length/2)];
 for(const sh of shapes)for(const c of sizes){
  const report=new Map(configs.map(x=>[x[0],[]]));
  for(let seed=811;seed<822;seed++){
   const t=trace(sh,seed,c),ref=trial(t,c,configs[0]);
   for(const cf of configs){const x=trial(t,c,cf);report.get(cf[0]).push([...x.slice(0,3).map((v,i)=>ref[i] === 0 ? NaN : v/ref[i]),x[3]]);}
  }
  for(const [p,data] of report)log+=[sh,c,p,...[0,1,2,3].map(i=>Number.isNaN(med(data.map(v=>v[i])))?'NA':med(data.map(v=>v[i])).toFixed(4))].join(",")+"\n";
 }
 return log;
}
if(typeof process!=="undefined"&&typeof console!=="undefined")console.log(run().trimEnd());


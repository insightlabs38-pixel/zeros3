console.log(JSON.stringify((()=>{
const N=8192;
const split=[32,128,512];
let initial=17764;
const next=()=> (initial=(Math.imul(initial,1664525)+1013904223)>>>0);
function fixture(shape){
  initial=17764;
  return Array.from({length:N},(_,k)=>{
    const n=shape==="protected-width"?1+(k<96?31:3):16;
    const age=shape==="clustered"?(k<512?100:20):shape==="scattered"?((next()%16===0)?100:20):shape==="one-outlier-per-page"?(k%32===0?100:20):20;
    return Array.from({length:n},(_,i)=>shape==="clock-step-protected"&&k%32===0&&i===n-1?100:age-Math.floor(i/4));
  });
}
function route(rows,limit,shape,touched,hot){
  const p=fixture(shape), from=13,to=N-37, keep=shape==="protected-width"?4:1,cut=60;
  initial=7821;
  const overlay=new Map();
  while(overlay.size<touched){
    const k=next()%N;
    if(!overlay.has(k))overlay.set(k, k%5===0?[125,120,20]:(k&1)?[20]:[]);
  }
  let flags=0,decoded=0,keys=0,examined=0,retired=0,baseKeys=0,baseExamined=0,baseRetired=0;
  const direct=(list)=>list.slice(0,Math.max(0,list.length-keep)).filter(x=>x>cut).length;
  for(let k=from;k<to;k++){
    const list=overlay.get(k)??p[k];
    if(list.length){baseKeys++;baseExamined+=list.length;baseRetired+=direct(list);}
  }
  for(let x=0;x<N;x+=rows){
    const hi=Math.min(N,x+rows); if(x>=to||hi<=from)continue;
    const full=x>=from&&hi<=to, verified=(x/rows)%limit<hot; let width=0,age=-Infinity,count=0,dirty=false;
    for(let k=x;k<hi;k++){
      width=Math.max(width,p[k].length); age=Math.max(age,...p[k]); count+=p[k].length; dirty ||= overlay.has(k);
    }
    if(full&&verified&&!dirty&&(width<=keep||age<=cut)){
      flags++;keys+=hi-x;examined+=count;
      continue;
    }
    for(let k=Math.max(x,from);k<Math.min(hi,to);k++){
      const list=overlay.get(k)??p[k];
      if(list.length){keys++;examined+=list.length;retired+=direct(list);decoded+=list.length;}
    }
  }
  if(keys!==baseKeys||examined!==baseExamined||retired!==baseRetired)throw Error("inexact "+shape);
  return {shape,rows,overlay:touched,warmPercent:Math.round(100*hot/limit),pageWitnessBytes:Math.ceil(N/rows)*40,skippablePages:flags,recordsInScope:baseExamined,decoded,selected:retired};
}
const results=[];
for(const shape of ["clustered","scattered","one-outlier-per-page","protected-width","clock-step-protected"])
 for(const stride of split)
  for(const scenario of [[0,4,4],[82,4,4],[82,4,2],[0,4,0]])
    results.push(route(stride,scenario[1],shape,scenario[0],scenario[2]));
return results;
})(),null,2));

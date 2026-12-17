console.log(JSON.stringify((function(){
// LR1214 deterministic research model, not engine timings.
const day=86400000000000;
const cap=Number(2n**63n-1n)/day; // time.Duration MaxInt64 upper bound expressed in days.
const week=7;
function clean(size,live,age,p){
  if(size<=0||live>=size)return false;
  const w=p.storage/1e9*7/30.4375,k=p.read/1e9/w;
  const r=(3*p.get+2*p.put)/1000/w, a=Math.max(age/week,0);
  return (size-live)*Math.min((p.horizon||364)/7,Math.max(a,1)) >
      2*k*Math.max(live,0)+r+size*Math.max(0,p.min/7-a);
}
const profiles=[
 ["short",.03,0,.0004,.003,0,6.9999],
 ["readFree",.025,0,.0004,.005,0,0],
 ["colder",.008,.01,.0006,.01,30,90],
 ["archive",.0012,.06,.003,.04,180,364],
 ["perverse",1e-320,1e-300,0,0,1.25,7.25],
].map(([name,storage,read,get,put,min,horizon])=>({name,storage,read,get,put,min,horizon}));
const ages=[null,-30,0,1,6.999999,7,7.000001,20,35,100,180,364,3650,cap];
let seed=1214;
const rand=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return (seed>>>8)%n;};
const age=v=>v==null?0:Math.max(0,v);
let results=[];
for(const p of profiles)for(const width of [1,4,16,64])for(const mode of ["mixed","cohort","young-end","young-start"]){
  let stock=0,end=0,early=0,chosen=0,fixed=0,avoidedEarly=0,allAmbig=0;
  for(let i=0;i<5120;i++){
    const size=10000+rand(1000000000)*width;
    const live=Math.floor(size*(i%31)/30);
    const coh=ages[rand(ages.length)];
    const list=Array.from({length:width},(_,j)=>mode==="mixed"?ages[rand(ages.length)]:mode==="cohort"?coh:(mode==="young-end"?j===width-1:j===0)?ages[rand(8)]:ages[8+rand(ages.length-8)]);
    const want=clean(size,live,Math.min(...list.map(age)),p);
    if(want)chosen++;
    stock+=width;
    const lo=clean(size,live,0,p),hi=clean(size,live,cap,p);
    if(lo===hi){
      if(lo!==want)throw Error("endpoint parity");
      fixed++;
      continue;
    }
    allAmbig+=width;
    let a=cap, b=cap, endpoint,firstFalse;
    for(const v of list){end++;a=Math.min(a,age(v));if(a===0)break;}
    endpoint=clean(size,live,a,p);
    for(const v of list){
      early++;
      const cur=age(v);
      if(cur>=b)continue;
      b=cur;
      if(!clean(size,live,b,p)){firstFalse=false;break;}
    }
    firstFalse??=clean(size,live,b,p);
    if(endpoint!==want||firstFalse!==want)throw Error(`mismatch ${p.name} ${width} ${mode} #${i}`);
    if(b>0&&!firstFalse&&!want)avoidedEarly++;
  }
  results.push({price:p.name,width,mode,total:5120,stock,allAmbig,end,early,chosen,fixed,avoidedEarly});
}
return results;
})(), null, 2));

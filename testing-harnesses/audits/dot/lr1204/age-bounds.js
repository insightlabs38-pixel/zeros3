// LR1204: price formula over a fixed live-byte roster, not an S3 emulator.
function clean(p,size,live,tDays) {
  if(size<=0||live>=size)return false;
  const week=p.store/1e9*7/30.4375;
  const k=p.read/1e9/week;
  const r=(3*p.get+2*p.put)/1000/week;
  const w=Math.max(0,tDays/7), h=(p.horizon||364)/7;
  const keep=(size-live)*Math.min(h,Math.max(w,1));
  const rewrite=2*k*Math.max(0,live)+r+size*Math.max(0,p.minimum/7-w);
  return keep>rewrite;
}
let profiles=0, decisions=0, fixed=0, variable=0, boundary=0;
for(const store of [Number.MIN_VALUE,0.002,0.02,17]){
for(const read of [0,0.003,0.1,10]){
for(const get of [0,0.001,0.01]){
for(const put of [0,0.004,0.05]){
for(const minimum of [0,7,30,90]){
for(const horizon of [0,1,7,30,364,1000]){
 const p={store,read,get,put,minimum,horizon};profiles++;
 for(const size of [1,24576,7*2**20,256*2**20]){
  for(const live of [0,1,Math.floor(size/4),Math.floor(size*.95),size]){
   const last=Math.max((horizon||364),minimum,7);
   const lo=clean(p,size,live,0), hi=clean(p,size,live,last);
   if(lo&&!hi)throw Error("monotone direction");
   if(lo===hi)fixed++;else variable++;
   const checks=[0,1,6.9999,7,7.00001,minimum,last*.3,last*.8,last,last+1];
   for(const age of checks) {
      const val=clean(p,size,live,age);decisions++;
      if(lo===hi&&val!==lo)throw Error("age-independent classification mismatched");
      if(age===minimum||age===last)boundary++;
   }
  }
 }
}}}}}}
console.log(JSON.stringify({profiles,objectPricePairsFixed:fixed,objectPricePairsVariable:variable,decisions,boundary,equalitiesViolated:0}));

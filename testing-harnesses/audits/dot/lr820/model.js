// LR820: diagnostic model, not ZeroS3 code or physical disk measurement.
function trial(flavor,seed,placement){
 const policy='all',limit=Infinity,guard='spotless';
 const threshold=0.75;
 const MAX=1<<20, N=50000, E=32, OPS=2300, HOT=N/10, groups=[], decisions=new Map(), history=new Map(), truth=new Map();
 let copied=0,reclaimed=0,compacts=0,trimmed=0,next=0,rng=seed>>>0,high=0,read=0,maxRead=0,maxWrite=0,maxDebt=0;
 const rand=()=>{rng=(Math.imul(rng,1664525)+1013904223)>>>0;return rng};
 const epochs=[], future=Array.from({length:N},()=>[]),used=new Int32Array(N);
 const prev=new Int32Array(N).fill(-1000000),last=new Int32Array(N).fill(-1000000),ema=new Float64Array(N).fill(32);
 for(let tick=0;tick<E;tick++){
  const events=[];
  for(let i=0;i<OPS;i++){
   let k;
   const choice=rand()>>>16;
   if(flavor==="uniform")k=rand()%N;
   else if(flavor==="stable")k=(choice%10)<8?rand()%HOT:rand()%N;
   else{
    const base=(Math.floor(tick/9)*HOT*2)%N;
    k=(choice%10)<8?(base+rand()%HOT)%N:rand()%N;
   }
   const dead=(rand()>>>16)%5===0;
   events.push([k,dead]);future[k].push(tick);
  }
  epochs.push(events);
 }
 let tick=-1,splitReclaims=0,forcedSeals=0,peakGroups=0,largeFalseCold=0,largeFalseHot=0;
 const vlen=x=>{let n=1;while(x>=128){x=Math.floor(x/128);n++}return n};
 const entryOver=ent=>33+vlen(ent.at)+vlen(ent.size);
 const total=g=>16+g.used+(g.sealed?13+vlen(g.frames.length)+g.over+16:0);
 const physical=g=>Math.ceil(total(g)/4096)*4096;
 const newGroup=()=>{const g={id:next++,used:0,over:0,live:0,tombs:0,sealed:false,frames:[],dead:false};groups.push(g);return g};
 let active=newGroup();
 function append(k,gen,dead,size){
  if(active.used>0 && 16+active.used+size>MAX){active.sealed=true;active=newGroup()}
  const old=decisions.get(k);
  if(old)old.g.live-=old.size;
  const e={k,gen,dead,size,g:active,at:16+active.used};
  active.used+=size;active.over+=entryOver(e);active.live+=size;active.tombs+=Number(dead);active.frames.push(e);
  decisions.set(k,e);
  let p=history.get(k);if(!p){p=[];history.set(k,p)}p.push(e);
 }
 function eligible(g){
  if(!g.sealed||g.dead) return false;
  if(guard==="spotless"&&g.live===g.used&&g.tombs===0)return false;
  return g.live<threshold*(guard==="frames"?g.used:total(g)-16);
 }
 function gc(){
  if(16+active.used>(64<<10)&&active.live<threshold*active.used){active.sealed=true;active=newGroup()}
  const candidates=groups.filter(eligible);
  const debt=candidates.reduce((sum,g)=>sum+physical(g),0);
  maxDebt=Math.max(maxDebt,debt);
  if(policy==="dead")candidates.sort((a,b)=>(physical(b)-b.live)-(physical(a)-a.live)||a.id-b.id);
  if(policy==="ratio")candidates.sort((a,b)=>(b.live>0?physical(b)/b.live:Infinity)-(a.live>0?physical(a)/a.live:Infinity)||a.id-b.id);
  const chosen=[];
  let passRead=0,passWrite=0;
  for(const g of candidates){
   if(passRead+total(g)>limit)continue;
   chosen.push(g); passRead+=total(g);
  }
  // Native survivor serialization remains in original group order.
  const victims=new Set(chosen.sort((a,b)=>a.id-b.id));
  if(!victims.size)return;
  read+=passRead;maxRead=Math.max(maxRead,passRead);
  const keep=[];
  for(const g of victims)for(const e of g.frames){
   if(decisions.get(e.k)!==e)continue;
   if(e.dead&&!history.get(e.k).some(h=>!h.g.dead&&!victims.has(h.g))){
    decisions.delete(e.k);trimmed++;continue;
   }
   keep.push(e);
  }
  const copy=e=>{append(e.k,e.gen,e.dead,e.size);copied+=e.size;passWrite+=e.size};
  const cold=[],hot=[];
  if(placement!=="stock"){
   for(const e of keep){
    const actual=(future[e.k][used[e.k]]??Infinity)-tick<=4;
    const predict=e.gen>=3&&last[e.k]>=0&&tick-last[e.k]<=8&&ema[e.k]<=6;
    if(!e.dead&&predict&&!actual)largeFalseHot+=e.size;
    if(!e.dead&&!predict&&actual)largeFalseCold+=e.size;
    const short=e.dead||predict;
    (short?hot:cold).push(e);
   }
  }
  if(cold.reduce((x,e)=>x+e.size,0)>=(256<<10) && hot.reduce((x,e)=>x+e.size,0)>=(256<<10)){
   splitReclaims++;
   const seal=()=>{if(active.used){active.sealed=true;active=newGroup();forcedSeals++}};
   seal();cold.forEach(copy);seal();hot.forEach(copy);
  }else keep.forEach(copy);
  maxWrite=Math.max(maxWrite,passWrite);
  high=Math.max(high,groups.reduce((x,g)=>x+(g.dead?0:physical(g)),0));
  for(const g of victims){g.dead=true;reclaimed+=physical(g);compacts++}
  for(const g of victims)g.frames.length=0;
  peakGroups=Math.max(peakGroups,groups.filter(g=>!g.dead).length);;
 }
 function edit(k,dead){
  const old=truth.get(k),gen=old?old.gen+1:1;
  truth.set(k,{gen,dead});
  append(k,gen,dead,dead?(45+vlen(gen)):(96+k%23+vlen(gen)));
 }
 function validate(){
  for(const [k,e] of truth){
   const d=decisions.get(k);
   if(e.dead){if(d&&!d.dead)throw Error("retired key returned")}
   else if(!d||d.dead||d.gen!==e.gen||d.g.dead)throw Error("live key changed");
  }
 }
 for(let i=0;i<N;i++)edit(i,false);
 for(tick=0;tick<E;tick++){
  for(const [k,dead] of epochs[tick]){
   if(last[k]>=0) {
    const gap=Math.max(1,tick-last[k]);
    ema[k]=used[k]===1?gap:0.75*ema[k]+0.25*gap;
   }
   prev[k]=last[k];last[k]=tick;used[k]++;
   edit(k,dead);
  }
  gc();validate();
  high=Math.max(high,groups.reduce((x,g)=>x+(g.dead?0:physical(g)),0));
 }
 const retainedBefore=groups.reduce((x,g)=>x+(g.dead?0:physical(g)),0);
 const copiedBefore=copied;
 const drain=[];
 for(let j=0;j<3;j++,tick++){
  const before=copied;
  gc();validate();drain.push(copied-before);
 }
 const replay=new Map();
 for(const g of groups)if(!g.dead)for(const e of g.frames)replay.set(e.k,e);
 for(const [k,truthEntry] of truth){
  const e=replay.get(k);
  if(truthEntry.dead){if(e&&!e.dead)throw Error("disk replay exposed retired key")}
  else if(!e||e.dead||e.gen!==truthEntry.gen)throw Error("disk replay changed latest frame");
 }
 const retained=groups.reduce((x,g)=>x+(g.dead?0:physical(g)),0);
 const finalDebt=groups.filter(eligible).reduce((sum,g)=>sum+physical(g),0);
 const tombs=[...replay.values()].filter(e=>e.dead).length;
 return {policy,guard,placement,splitReclaims,forcedSeals,peakGroups,largeFalseCold,largeFalseHot,retainedBefore,copiedBefore,drain,limit: Number.isFinite(limit)?limit:null,copied,reclaimed,retained,high,compacts,trimmed,read,maxRead,maxWrite,maxDebt,finalDebt,tombs,live:[...truth.values()].filter(x=>!x.dead).length};
}
function run(){
 const rows=[];
 for(const flavor of ["uniform","stable","rotation"])for(const seed of [200341,788101]){
  const arms=[
    trial(flavor,seed,"stock"),
    trial(flavor,seed,"history"),
  ];
  if(!arms.every(x=>x.live===arms[0].live))throw Error("live count differs");
  rows.push({flavor,seed,arms});
 }
 return rows;
}
if(typeof process!=="undefined")console.log(JSON.stringify(run(),null,2));

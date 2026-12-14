// LR812: deterministic diagnostic model, not ZeroS3 code.
function trial(flavor,seed,policy,threshold){
 const MAX=1<<20, N=50000, E=32, OPS=2300, HOT=N/10, groups=[], decisions=new Map(), history=new Map(), truth=new Map();
 let copied=0,reclaimed=0,compacts=0,trimmed=0,next=0,rng=seed>>>0,high=0;
 const rand=()=>{rng=(Math.imul(rng,1664525)+1013904223)>>>0;return rng};
 const vlen=x=>{let n=1;while(x>=128){x=Math.floor(x/128);n++}return n};
 const entryOver=ent=>33+vlen(ent.at)+vlen(ent.size);
 const total=g=>16+g.used+(g.sealed?13+vlen(g.frames.length)+g.over+16:0);
 const physical=g=>Math.ceil(total(g)/4096)*4096;
 const newGroup=()=>{const g={id:next++,used:0,over:0,live:0,sealed:false,frames:[],dead:false};groups.push(g);return g};
 let active=newGroup();
 function append(k,gen,dead,size){
  if(active.used>0 && 16+active.used+size>MAX){active.sealed=true;active=newGroup()}
  const old=decisions.get(k);
  if(old)old.g.live-=old.size;
  const e={k,gen,dead,size,g:active,at:16+active.used};
  active.used+=size;active.over+=entryOver(e);active.live+=size;active.frames.push(e);
  decisions.set(k,e);
  let p=history.get(k);if(!p){p=[];history.set(k,p)}p.push(e);
 }
 function gc(){
  if(16+active.used>(64<<10)&&active.live<threshold*active.used){active.sealed=true;active=newGroup()}
  const victims=new Set(groups.filter(g=>g.sealed&&!g.dead&&g.live<threshold*(total(g)-16)));
  if(!victims.size)return;
  const keep=[];
  for(const g of victims)for(const e of g.frames){
   if(decisions.get(e.k)!==e)continue;
   if(e.dead&&!history.get(e.k).some(h=>!h.g.dead&&!victims.has(h.g))){
    decisions.delete(e.k);trimmed++;continue;
   }
   keep.push(e);
  }
  if(policy==="generation")keep.sort((a,b)=>a.gen-b.gen);
  for(const e of keep){append(e.k,e.gen,e.dead,e.size);copied+=e.size}
  high=Math.max(high,groups.reduce((x,g)=>x+(g.dead?0:physical(g)),0));
  for(const g of victims){g.dead=true;reclaimed+=physical(g);compacts++}
  for(const g of victims)g.frames.length=0;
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
 for(let tick=0;tick<E;tick++){
  for(let i=0;i<OPS;i++){
   let k;
   const choice=rand()>>>16;
   if(flavor==="uniform")k=rand()%N;
   else if(flavor==="stable")k=(choice%10)<8?rand()%HOT:rand()%N;
   else{
    const base=(Math.floor(tick/9)*HOT*2)%N;
    k=(choice%10)<8?(base+rand()%HOT)%N:rand()%N;
   }
   edit(k,(rand()>>>16)%5===0);
  }
  gc();validate();
  high=Math.max(high,groups.reduce((x,g)=>x+(g.dead?0:physical(g)),0));
 }
 const replay=new Map();
 for(const g of groups)if(!g.dead)for(const e of g.frames)replay.set(e.k,e);
 for(const [k,truthEntry] of truth){
  const e=replay.get(k);
  if(truthEntry.dead){if(e&&!e.dead)throw Error("disk replay exposed retired key")}
  else if(!e||e.dead||e.gen!==truthEntry.gen)throw Error("disk replay changed latest frame");
 }
 const retained=groups.reduce((x,g)=>x+(g.dead?0:physical(g)),0);
 return {policy,copied,reclaimed,retained,high,compacts,trimmed,live:[...truth.values()].filter(x=>!x.dead).length};
}
function run(){
 const rows=[];
 for(const threshold of [0.75,0.50])for(const flavor of ["uniform","stable","rotation"])for(const seed of [3919,87203,121001]){
  const a=trial(flavor,seed,"victim-order",threshold),b=trial(flavor,seed,"generation",threshold);
  if(a.live!==b.live)throw Error("traces differ");
  rows.push({flavor,seed,threshold,stock:a,candidate:b,relative:{copied:b.copied/a.copied,retained:b.retained/a.retained,peak:b.high/a.high}});
 }
 return rows;
}
// CLI reproduction (Node or compatible JS runtime):
if (typeof process !== 'undefined') console.log(JSON.stringify(run(),null,2));

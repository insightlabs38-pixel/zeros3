// 16 KiB proof-grid admission model. File accounting only.
const rows=(()=>{

// Means from LR569, file-level calls and bytes per 18 reads.
// Build bytes one-pass from LR572 (build syscalls deliberately unpriced).
const profiles=[
 {id:0,cost:1784183,charge:5208,base:[1804692,2783910,11190752],idx:[281299,1677753,10404198],calls0:[18,18,18],calls1:[20,31,36]},
 {id:2,cost:1787815,charge:5040,base:[1431897,2564926,10980217],idx:[325103,1706719,10348889],calls0:[18,18,18],calls1:[18,32,36]}
];
function generator(seed){
 let n=seed>>>0;
 return (m)=>{n=(Math.imul(n,1664525)+1013904223)>>>0;return m?Math.floor(n/4294967296*m):0;};
}
function trace(kind){
 const r=generator(783),q=[];
 let put=(key,width,epoch=0)=>q.push({key:key+'@'+epoch,which:key%2,width});
 for(let i=0;i<1600;i++){
  if(kind==='cold') {put(i>>2,r(5)<4?0:1);continue;}
  if(kind==='stable'){
   if(r(10)<8)put(r(6),r(10)<9?0:1);else put(100+(i>>2),r(3));
  }
  if(kind==='turnover'){
   const phase=i>>7;
   if(r(10)<8)put(phase*6+r(6),r(10)<9?0:1,phase);
   else put(1000+(i>>2),r(3),phase);
  }
  if(kind==='wide'){
   if(r(10)<8)put(r(6),r(10)<7?2:1);else put(500+i,2);
  }
 }
 return q;
}
function replay(q,budget,policy){
 const active=new Map(),score=new Map();
 let bytes=0,body=0,reads=0,built=0,evictions=0,hits=0,resident=0;
 const effective=(x,t)=>x?.signal ? x.signal*Math.exp((x.last-t)/96):0;
 for(let t=0;t<q.length;t++){
  const {key,which,width}=q[t];
  const p=profiles[which],state=score.get(key)??{cost:0,narrow:0};
  const saved=(p.base[width]-p.idx[width])/18;
  state.signal=effective(state,t)+(width===0?1:0);state.last=t;
  let hit=active.get(key);
  if(!hit){
   let admit=policy==='eager'||(policy==='threshold12'&&state.narrow>=12&&width===0)||(policy==='payback'&&state.cost>=p.cost&&width===0)||(policy==='guarded'&&state.cost>=p.cost&&width===0);
   if(policy==='guarded'&&resident+p.charge>budget){
    const coldest=[...active.keys()].sort((a,b)=>effective(score.get(a),t)-effective(score.get(b),t))[0];
    if(!coldest||state.signal<2*effective(score.get(coldest),t))admit=false;
   }
   if(admit&&p.charge<=budget){
    while(resident+p.charge>budget){
     const k=policy==='guarded'?[...active.keys()].sort((a,b)=>effective(score.get(a),t)-effective(score.get(b),t))[0]:active.keys().next().value;
     resident-=active.get(k).charge;
     active.delete(k);evictions++;
    }
    active.set(key,p);resident+=p.charge;built++;bytes+=p.cost;
    hit=p;state.cost=0;state.narrow=0;
   }
  }
  if(hit){active.delete(key);active.set(key,hit);hits++;}
  const n=(hit?p.idx[width]:p.base[width])/18;
  body+=n;bytes+=n;reads+=(hit?p.calls1[width]:p.calls0[width])/18;
  if(!hit){state.cost+=saved;if(width===0)state.narrow++;}
  score.set(key,state);
 }
 return {reads:Math.round(reads),body:Math.round(body),fileBytesWithBuild:Math.round(bytes),built,evictions,hits};
}
return ['cold','stable','turnover','wide'].flatMap(pattern=>[16384,32768].flatMap(budget=>['never','eager','threshold12','payback','guarded'].map(policy=>({pattern,budget,policy,...replay(trace(pattern),budget,policy)}))));

})();
console.log(JSON.stringify(rows,null,2));

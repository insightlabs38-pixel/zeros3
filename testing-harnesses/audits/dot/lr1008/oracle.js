// LR1008: exact shared-base retirement with finite staging budget.
let seed=0x10084166;
function rnd(n){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return (seed>>>8)%n;}
function val(v,chosen){
 let gain=0,stage=0;
 for(const i of chosen){gain-=v.cost[i];stage+=v.stage[i];}
 for(const r of v.res)if(!r.pinned&&r.roots.every(i=>chosen.has(i)))gain+=r.bytes;
 return {gain,stage};
}
function pareto(points){
 points.sort((a,b)=>a.stage-b.stage||b.gain-a.gain);
 const keep=[];let max=-Infinity;
 for(const p of points)if(p.gain>max){keep.push(p);max=p.gain;}
 return keep;
}
function closureComponents(v){
 const p=v.cost.map((_,i)=>i);
 function root(i){while(p[i]!==i){p[i]=p[p[i]];i=p[i];}return i;}
 const alive=v.res.filter(x=>!x.pinned);
 for(const r of alive)for(const i of r.roots)p[root(i)]=root(r.roots[0]);
 const comps=new Map();
 for(let i=0;i<p.length;i++){
  const a=root(i);if(!comps.has(a))comps.set(a,{roots:[],res:[]});
  comps.get(a).roots.push(i);
 }
 for(const r of alive)comps.get(root(r.roots[0])).res.push(r);
 return [...comps.values()];
}
function exactPartition(v){
 const comps=closureComponents(v);
 let frontier=[{gain:0,stage:0,picks:[]}],visited=0,statePairs=0,maxFrontier=1;
 for(const {roots,res} of comps){
   if(roots.length>20)return {defer:true,components:comps.length,maxComponent:Math.max(...comps.map(c=>c.roots.length))};
   const ids=new Map(roots.map((r,i)=>[r,i]));
   const edges=res.map(e=>({bits:e.roots.reduce((a,r)=>a|(1<<ids.get(r)),0),bytes:e.bytes}));
   const local=[];
   for(let m=0;m<(1<<roots.length);m++){
     visited++;
     let gain=0,stage=0,picks=[];
     for(let j=0;j<roots.length;j++)if(m&(1<<j)){const r=roots[j];picks.push(r);gain-=v.cost[r];stage+=v.stage[r];}
     if(stage>v.cap)continue;
     for(const e of edges)if((m&e.bits)===e.bits)gain+=e.bytes;
     local.push({gain,stage,picks});
   }
   const next=[],localFrontier=pareto(local);
   for(const a of frontier)for(const b of localFrontier){
     statePairs++;
     if(a.stage+b.stage<=v.cap)next.push({gain:a.gain+b.gain,stage:a.stage+b.stage,picks:[...a.picks,...b.picks]});
   }
   frontier=pareto(next);maxFrontier=Math.max(maxFrontier,frontier.length);
 }
 const best=frontier.at(-1);
 const check=val(v,new Set(best.picks));
 if(best.gain!==check.gain||best.stage!==check.stage||best.stage>v.cap)throw Error("infeasible or incorrectly credited set");
 return {gain:best.gain,stage:best.stage,components:comps.length,maxComponent:Math.max(...comps.map(c=>c.roots.length)),visited,statePairs,maxFrontier};
}
function brute(v) {
 let best={gain:0,stage:0};
 for(let m=1;m<(1<<v.cost.length);m++){
   const set=new Set(v.cost.map((_,i)=>i).filter(i=>m&(1<<i)));
   const s=val(v,set);
   if(s.stage<=v.cap&&(s.gain>best.gain||s.gain===best.gain&&s.stage<best.stage))best=s;
 }
 return best;
}
function fixture(n,groups,bridges){
 const size=n/groups;
 if(!Number.isInteger(size))throw Error("bad fixture geometry");
 const v={cost:Array.from({length:n},()=>1+rnd(10)),stage:Array.from({length:n},()=>5+rnd(9)),cap:n*4,res:[]};
 for(let c=0;c<groups;c++){
   for(let r=0;r<2*size;r++){
     const set=new Set();
     for(let k=1+rnd(4);k;k--)set.add(c*size+rnd(size));
     v.res.push({roots:[...set],bytes:2+rnd(25),pinned:rnd(5)===0});
   }
 }
 for(let c=0;c<groups-1;c++){
   v.res.push({roots:[c*size,(c+1)*size],bytes:7,pinned:bridges==="pinned"});
   if(bridges==="none")v.res.pop();
 }
 return v;
}
const rows=[];
for(const [n,g,b,t] of [[12,3,"none",96],[12,3,"active",96],[12,3,"pinned",96],[24,6,"none",128],[48,8,"none",128],[48,8,"pinned",128],[48,8,"active",128]]){
 const s={roots:n,groups:g,bridges:b,trials:t,knownExact:0,deferred:0,maxComponent:0,peakFrontier:0,visited:0,statePairs:0};
 for(let i=0;i<t;i++){
   const v=fixture(n,g,b),p=exactPartition(v);
   s.maxComponent=Math.max(s.maxComponent,p.maxComponent);
   if(p.defer){s.deferred++;continue;}
   if(n<=12){const e=brute(v);if(e.gain!==p.gain||e.stage!==p.stage)throw Error("decomposition did not match");s.knownExact++;}
   s.peakFrontier=Math.max(s.peakFrontier,p.maxFrontier);s.visited+=p.visited;s.statePairs+=p.statePairs;
 }
 rows.push(s);
}
console.log(JSON.stringify(rows,null,2));


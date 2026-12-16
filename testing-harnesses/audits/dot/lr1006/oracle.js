// LR1004: exact set valuation for a retirement batch, abstract byte units only.
// Run: node oracle.js
let state=0x10044166;
function u(n){state=(Math.imul(state,1664525)+1013904223)>>>0;return (state>>>8)%n;}
function worth(mask,v){
  if(mask===0)return {gain:0,staging:0};
  let gain=0,staging=0;
  for(let r=0;r<v.cost.length;r++)if(mask&(1<<r)){gain-=v.cost[r];staging+=v.stage[r];}
  for(const resource of v.shared){
    if(!resource.pinned && (mask&resource.mask)===resource.mask)gain+=resource.size;
  }
  return {gain,staging};
}
function exact(v){
 let best={mask:0,gain:0,staging:0};
 for(let m=1;m<(1<<v.cost.length);m++){
   const p=worth(m,v);
   if(p.staging<=v.cap && (p.gain>best.gain || p.gain===best.gain && p.staging<best.staging)){
      best={mask:m,...p};
   }
 }
 return best;
}
function greedy(v,bundles){
 let mask=0,b=worth(0,v);
 for(;;){
   let next=mask,g=b;
   for(const x of bundles){
      const m=mask|x;
      if(m===mask)continue;
      const p=worth(m,v);
      if(p.staging<=v.cap && p.gain>g.gain){next=m;g=p;}
   }
   if(next===mask)return {mask,...b};
   mask=next;b=g;
 }
}
const hand={cost:[4,5],stage:[6,6],shared:[{mask:3,size:13,pinned:false}],cap:12};
if(exact(hand).gain!==4||greedy(hand,[1,2]).gain!==0||greedy(hand,[1,2,3]).gain!==4)throw Error("shared-base witness");
if(exact({...hand,cap:11}).gain!==0||exact({...hand,shared:[{mask:3,size:13,pinned:true}]}).gain!==0)throw Error("headroom or live pin");

const den=16;
function relaxed(v,lambda){
 const roots=v.cost.length,shared=v.shared.filter(x=>!x.pinned);
 const S=roots+shared.length,T=S+1,N=T+1,adj=Array.from({length:N},()=>[]);
 let reward=0;
 function edge(a,b,cap){
    const j=adj[a].length,k=adj[b].length;
    adj[a].push({to:b,cap,rev:k});adj[b].push({to:a,cap:0,rev:j});
 }
 for(const x of shared)reward+=x.size*den;
 const force=reward+1;
 for(let r=0;r<roots;r++)edge(r,T,v.cost[r]*den+lambda*v.stage[r]);
 for(let j=0;j<shared.length;j++){
   const x=shared[j];edge(S,roots+j,x.size*den);
   for(let r=0;r<roots;r++)if(x.mask&(1<<r))edge(roots+j,r,force);
 }
 let flow=0;
 for(;;){
   const depth=Array(N).fill(-1),q=[S];depth[S]=0;
   for(let i=0;i<q.length;i++)for(const e of adj[q[i]])if(e.cap>0&&depth[e.to]===-1){depth[e.to]=depth[q[i]]+1;q.push(e.to);}
   if(depth[T]===-1){
      let mask=0;
      for(let r=0;r<roots;r++)if(depth[r]!==-1)mask|=1<<r;
      const w=worth(mask,v);
      if(w.gain*den-lambda*w.staging!==reward-flow)throw Error("exact cut objective disagrees");
      return {mask,...w,scaled:reward-flow};
   }
   const at=Array(N).fill(0);
   function dfs(u,cap){
      if(u===T)return cap;
      while(at[u]<adj[u].length){
         const e=adj[u][at[u]];
         if(e.cap>0&&depth[e.to]===depth[u]+1){
             const f=dfs(e.to,Math.min(cap,e.cap));
             if(f){e.cap-=f;adj[e.to][e.rev].cap+=f;return f;}
         }
         at[u]++;
      }
      return 0;
   }
   for(;;){const f=dfs(S,force);if(f===0)break;flow+=f;}
 }
}
const rows=[];
for(const n of [4,6,8,10]){
 const s={n,trials:512,positive:0,budgetTightDual:0,primalExact:0,certified:0,oracleGain:0,primalGain:0,upperGain:0,bundleGain:0,fusedGain:0,cutsImproveBundle:0,bundleCertified:0};
 for(let j=0;j<s.trials;j++){
   const v={cost:Array.from({length:n},()=>3+u(10)),stage:Array.from({length:n},()=>6+u(11)),shared:[],cap:8+u(n*10)};
   for(let i=0;i<n*2;i++){
      let mask=1<<u(n);
      for(let k=u(4);k;k--)mask|=1<<u(n);
      v.shared.push({mask,size:2+u(19),pinned:u(5)===0});
   }
   const e=exact(v);
   const unbound=exact({...v,cap:1e9}),f=relaxed(v,0);
   if(f.gain!==unbound.gain)throw Error("unconstrained cut not optimal");
   let upper=Infinity,primal=0;
   for(let lambda=0;lambda<=64;lambda++){
      const c=lambda===0?f:relaxed(v,lambda);
      upper=Math.min(upper,Math.floor((c.scaled+lambda*v.cap)/den));
      if(c.staging<=v.cap)primal=Math.max(primal,c.gain);
      if(upper<=primal)break;
   }
   if(upper<e.gain||primal>e.gain)throw Error("bound contradicted exact oracle");
   if(e.gain>0)s.positive++;
   if(upper===e.gain)s.budgetTightDual++;
   if(primal===e.gain)s.primalExact++;
   if(upper===primal)s.certified++;
   const choices=Array.from({length:n},(_,r)=>1<<r);
   for(const x of v.shared)if(!x.pinned)choices.push(x.mask);
   const bundle=greedy(v,[...new Set(choices)]).gain;
   const fused=Math.max(primal,bundle);
   if(fused>e.gain)throw Error("combined bound");
   s.oracleGain+=e.gain;s.primalGain+=primal;s.upperGain+=upper;
   s.bundleGain+=bundle;s.fusedGain+=fused;
   if(primal>bundle)s.cutsImproveBundle++;
   if(fused===upper)s.bundleCertified++;
 }
 rows.push(s);
}
console.log(JSON.stringify(rows,null,2));

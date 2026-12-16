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
const rows=[];
for(const n of [4,6,8,10]){
 let s={n,trials:1024,positive:0,individualMiss:0,bundleMiss:0,greedyMissedPositive:0,bundleMissedPositive:0,optimalGain:0,individualGain:0,bundleGain:0};
 for(let j=0;j<s.trials;j++){
   const v={cost:Array.from({length:n},()=>3+u(10)),stage:Array.from({length:n},()=>6+u(11)),shared:[],cap:8+u(n*10)};
   for(let i=0;i<n*2;i++){
      let mask=1<<u(n);
      for(let k=u(4);k;k--)mask|=1<<u(n);
      v.shared.push({mask,size:2+u(19),pinned:u(5)===0});
   }
   const singles=Array.from({length:n},(_,i)=>1<<i);
   const allowed=[...new Set([...singles,...v.shared.filter(x=>!x.pinned).map(x=>x.mask)])];
   const e=exact(v),g=greedy(v,singles),b=greedy(v,allowed);
   if(g.gain>e.gain||b.gain>e.gain||g.staging>v.cap||b.staging>v.cap)throw Error("invalid batch");
   if(e.gain>0)s.positive++;
   if(g.gain<e.gain)s.individualMiss++;
   if(b.gain<e.gain)s.bundleMiss++;
   if(e.gain>0&&g.gain===0)s.greedyMissedPositive++;
   if(e.gain>0&&b.gain===0)s.bundleMissedPositive++;
   s.optimalGain+=e.gain;s.individualGain+=g.gain;s.bundleGain+=b.gain;
 }
 rows.push(s);
}
console.log(JSON.stringify(rows,null,2));

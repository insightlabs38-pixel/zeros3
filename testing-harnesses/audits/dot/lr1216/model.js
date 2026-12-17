console.log(JSON.stringify((function(){
// LR1216 abstract staging ledger: no host mounts or allocations.
const shape=[
 ["same",[0,0,0]], ["splitWarm",[0,1,0]], ["splitCold",[0,0,1]], ["separate",[0,1,2]]
];
const cap=[8,12,16], need=[1,3,5,7];
function plan(ds, budgets, rows, kind){
 let slots=[0,0,0], real=[0,0,0], kept=0;
 let exact=[];
 for (const {d,t} of rows){
   if(!d.some(Boolean)) {kept++;exact.push(true);continue;}
   const total=d.reduce((a,b)=>a+b,0), order=[];
   if(kind==="stock"){
     for(let i=0;i<3;i++)if(d[i])order.push([i,ds[i],total]);
   } else {
     const amount=new Map();
     for(let i=0;i<3;i++) if(d[i]) amount.set(ds[i],kind==="dedup"?total:(amount.get(ds[i])??0)+d[i]);
     for(const [slot,n] of amount)order.push([slot,slot,n]);
   }
   if(order.some(([slot,g,n])=>slots[slot]+n>budgets[g])) {exact.push(false);continue;}
   for(const [slot,g,n] of order) slots[slot]+=n;
   for(let i=0;i<3;i++)real[ds[i]]+=d[i];
   kept++;
   exact.push(true);
 }
 return {kept, accepted:exact, over:real.some((n,i)=>n>budgets[i]), excess:Math.max(...real.map((n,i)=>n-budgets[i]),0)};
}
const one=(tier,n)=>({d:Array.from({length:3},(_,i)=>i===tier?n:0),t:tier});
const rows=[{d:[0,0,0],t:0},...need.flatMap(n=>[0,1,2].map(t=>one(t,n)))];
let results=[];
for(const [name,ds] of shape)for(const steps of ["local","moved"]){
 let totals={name,steps,cases:0,unsafeStock:0,unsafeDomain:0,conservativeDomain:0,changedPlans:0,maxStockOver:0,stockMore:0,domainMore:0};
 for (const c of cap) for (const d of cap) for (const e of cap) {
  const budget=[c,d,e];
  for(let r=0;r<19712;r++){
   let x=r, seq=[];
   for(let j=0;j<4;j++){seq.push(rows[x%rows.length]);x=Math.floor(x/rows.length);}
   if(steps==="moved"){
    seq=seq.map(({d,t},j)=>{
      if((r+j)%3!==0||d[t]<3)return {d,t};
      const v=d.slice();v[t]--;v[(t+1+(r%2))%3]++;return {d:v,t};
    });
   }
   const a=plan(ds,budget,seq,"stock"),b=plan(ds,budget,seq,"dedup"),o=plan(ds,budget,seq,"exact");
   totals.cases++;
   if(a.over)totals.unsafeStock++;
   if(b.over)totals.unsafeDomain++;
   if(!b.over && b.kept<o.kept)totals.conservativeDomain++;
   if(a.accepted.some((v,i)=>v!==b.accepted[i]))totals.changedPlans++;
   if(a.kept>b.kept)totals.stockMore++;
   if(a.kept<b.kept)totals.domainMore++;
   totals.maxStockOver=Math.max(totals.maxStockOver,a.excess);
   if(o.over||b.over||(steps==="local"&&b.accepted.some((v,i)=>v!==o.accepted[i])))throw Error("counterexample");
  }
 }
 results.push(totals);
}
return { results, minimal: {
 split:plan([0,1,2],[10,10,10],[one(0,6),one(1,6)],"stock"),
 sameStock:plan([0,0,0],[10,10,10],[one(0,6),one(1,6)],"stock"),
 sameDomain:plan([0,0,0],[10,10,10],[one(0,6),one(1,6)],"dedup")
}};
})(), null, 2));

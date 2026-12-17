console.log(JSON.stringify((function(){
// LR1224: measured MA4966 bytes, synthetic release dates, no real invoice.
const sizes=[63556,81692,81692,81692,81692,81692];
const bundleMeasured=472657,floor=128*1024,n=sizes.length;
const local=[...sizes.keys()].map(x=>[x]);
const full=[sizes.map((_,i)=>i)];
function partitions(acc,next){
 if(next===n)return [acc];
 const output=partitions([...acc,[next]],next+1);
 for(let i=0;i<acc.length;i++)output.push(...partitions(acc.map((g,j)=>j===i?[...g,next]:g),next+1));
 return output;
}
const candidates=partitions([],0);
if(candidates.length!==203)throw Error("incomplete partition space");
const psize=g=>g.length===1?sizes[g[0]]:g.length===n?bundleMeasured:g.reduce((a,i)=>a+sizes[i],0)+641;
const bytes=g=>Math.max(floor,psize(g));
function score(p,ages,min,grace,horizon,req){
 return p.reduce((v,g)=>{
   const expiry=Math.max(...g.map(i=>ages[i]))+grace;
   const billedDays=Math.min(horizon,Math.max(min,expiry));
   return v+bytes(g)*billedDays+req;
 },0);
}
const fixtures=[
 ["same-date",[50,50,50,50,50,50]],
 ["mixed",[7,8,9,90,90,180]],
 ["one-pin",[5,5,5,8,8,365]],
 ["two-cohorts",[7,90,8,90,30,90]],
 ["uncoordinated",[120,25,90,8,40,140]],
];
const rows=[];
for(const [name,ages] of fixtures)
for(const min of [0,30,90])
for(const grace of [0,7])
for(const req of [0,320000]){
 const horizon=365;
 const separate=score(local,ages,min,grace,horizon,req);
 const grouped=score(full,ages,min,grace,horizon,req);
 let best=Infinity,plan;
 for(const p of candidates){
  const val=score(p,ages,min,grace,horizon,req);
  if(val<best){best=val;plan=p;}
 }
 if(best>Math.min(separate,grouped))throw Error("oracle");
 rows.push({name,ages,min,grace,req,separate,grouped,best,plan});
}
const snapshot=[];
for(let surviving=0;surviving<=n;surviving++){
 const stock=surviving*floor, grouped=surviving?bundleMeasured:0;
 snapshot.push({surviving,stock,grouped,delta:grouped-stock});
}
return {snapshot,rows};
})(),null,2));

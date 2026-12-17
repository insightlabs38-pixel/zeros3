import assert from "node:assert/strict";
// Fixed snapshot: all member packs are live and cost-clean eligible, one tier.
// source and staged units are abstract; floor estimates are not publish authority.
const types=[[12,2],[16,8],[24,4],[10,7]];
const groupings=[[0,0,1,1,1,2],[0,1,0,1,2,1],[0,1,2,0,1,1]];
function run(){
 const counts={count:[0,0,0,0,0],bytes:[0,0,0,0,0]};
 let witness=null;
 for(let n=0;n<4**6;n++){
  const ps=Array.from({length:6},(_,i)=>types[(n>>>(2*i))&3]);
  const w=Array.from({length:64},(_,m)=>ps.reduce(([s,b,k],p,i)=>
   m&(1<<i)?[s+p[1],b+p[0],k+1]:[s,b,k],[0,0,0]));
  for(const g of groupings) {
   const gm=[0,0,0];
   g.forEach((j,i)=>gm[j]|=1<<i);
   for(const kind of ["count","bytes"]){
    const rank=ps.map((_,i)=>i).sort((i,j)=>{
     const [a,b]=ps[i],[c,d]=ps[j];
     return (kind==="count"?0:(c-d)*a-(a-b)*c) || (c-d)-(a-b);
    });
    for(const cap of kind==="count"?[2,3,5]:[24,38,56,76]){
     const fits=(m)=>w[m][kind==="count"?2:1]<=cap;
     let first=0;
     for(const i of rank)if(fits(first|1<<i))first|=1<<i;
     for(const stage of [5,9,16,28,48]){
      let base=0;
      for(const i of rank)if(first&(1<<i)&&w[base|1<<i][0]<=stage)base|=1<<i;
      let residual=false;
      for(let i=0;i<6;i++)if(!(base&(1<<i))&&fits(base|1<<i)&&w[base|1<<i][0]<=stage)residual=true;
      // An admission dropped by stage can still block a later admissible pack.
      // If no drop occurred, stock is maximal under the source constraint.
      if(first===base)assert.equal(residual,false);
      for(const protectedGroup of [-1,0,1,2]){
       const row=counts[kind];
       row[0]++;
       row[1]+=first!==base;
       row[2]+=residual;
       const can=(m)=>fits(m)&&w[m][0]<=stage;
       const value=m=>gm.reduce((sum,c,i)=>sum+(i!==protectedGroup&&(m&c)===c?w[c][1]:0),0);
       const baseVal=value(base);
       const better=gm.filter((m,i)=>i!==protectedGroup&&m!==0)
         .map(m=>m|base).filter(m=>can(m)&&value(m)>baseVal);
       // Exact independent exhaustive oracle: any improving superset must
       // complete a previously unfinished, unprotected group. By monotonic
       // feasibility the missing members of one such group fit on their own.
       let oracle=false;
       for(let m=0;m<64;m++)if((m&base)===base&&can(m)&&value(m)>baseVal){oracle=true;break;}
       assert.equal(oracle,better.length>0);
       row[3]+=oracle;
       row[4]+=Boolean(oracle&&protectedGroup>=0);
       if(!witness&&oracle&&protectedGroup<0&&kind==="bytes"){
        const best=better.sort((a,b)=>value(b)-value(a)||w[a][0]-w[b][0])[0];
        witness={ps,g,rank,cap,stage,first,base,best,weights:[w[first],w[base],w[best]],baseVal,bestVal:value(best)};
       }
      }
     }
    }
   }
  }
 }
 console.log(JSON.stringify({columns:["cases","stageDrop","anyFeasibleExtra","completedUnprotectedGroup","completionWithAnotherGroupProtected"],counts,witness},null,2));
}
run();

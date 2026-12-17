console.log(JSON.stringify((function(){
// LR1228: static zero-copy source retention oracle, not an unlink algorithm.
let seed=1228;
const U=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return (seed>>>8)%n;};
function solve(packs,protectedMask,alreadySafe){
 const need=protectedMask & ~alreadySafe, P=packs.length;
 const cover=kept=>packs.reduce((m,p,i)=>m|((kept>>i&1)?p.verifiedCompatible:0),alreadySafe);
 const cost=kept=>packs.reduce((n,p,i)=>n+((kept>>i&1)?p.size:0),0);
 if((cover((1<<P)-1)&protectedMask)!==protectedMask)return {park:true};
 let common=0;
 for(let bit=1;bit<=need;bit<<=1){
   if(!(need&bit))continue;
   let m=0;
   for(let i=0;i<P;i++)if(packs[i].verifiedCompatible&bit)m|=1<<i;
   if((m&(m-1))===0)common|=m;
 }
 let first=common;
 for(let bit=1;bit<=need;bit<<=1){
   if(!(need&bit)||cover(first)&bit)continue;
   let j=packs.findIndex(p=>p.verifiedCompatible&bit);
   if(j<0)throw Error("witness lost");
   first|=1<<j;
 }
 let greedy=common;
 function count(a){let n=0;for(;a;a&=a-1)n++;return n;}
 while((cover(greedy)&protectedMask)!==protectedMask){
   const left=need&~cover(greedy);
   let pick=-1,n=0,size=1;
   for(let i=0;i<P;i++){
     const c=count(packs[i].verifiedCompatible&left);
     if(c*size>n*packs[i].size){pick=i;n=c;size=packs[i].size;}
   }
   if(pick<0)throw Error("witness lost");
   greedy|=1<<pick;
 }
 let exact=-1,best=Infinity;
 for(let i=0;i<1<<P;i++){
   const c=cost(i);
   if(c<best&&(cover(i)&protectedMask)===protectedMask){exact=i;best=c;}
 }
 if(exact<0||best>cost(greedy)||best>cost(first))throw Error("oracle");
 if((cover(greedy)&protectedMask)!==protectedMask||(cover(first)&protectedMask)!==protectedMask)throw Error("invalid retirement");
 const total=cost((1<<P)-1);
 return {park:false,best,first:cost(first),greedy:cost(greedy),total};
}
const cases=[];
for(const mode of ["disjoint","overlapping","many-duplicates","mixed-verified"])
for(const n of [6,9,12]){
 const o={mode,n,loops:256,park:0,uniqueSourceCases:0,greedyExact:0,firstExact:0,bestFree:0,greedyFree:0,firstFree:0,maxGreedyKeepOver:0,maxFirstKeepOver:0};
 for(let t=0;t<o.loops;t++){
   const D=3+U(6),all=(1<<D)-1;
   const packs=[];
   for(let i=0;i<n;i++){
     let present=mode==="disjoint"?1<<(i%D):U(1<<D);
     if(mode==="overlapping")present|=1<<(i%D);
     if(mode==="many-duplicates")present|=(1<<(i%D))|(1<<((i+1)%D));
     const v=mode==="mixed-verified"?present & U(1<<D):present;
     packs.push({size:8+U(900),verifiedCompatible:v});
   }
   const existing=t%4===0?U(1<<D):0;
   const v=solve(packs,all,existing);
   if(v.park){o.park++;continue;}
   if(v.best===v.total)o.uniqueSourceCases++;
   o.greedyExact+=+(v.greedy===v.best);
   o.firstExact+=+(v.first===v.best);
   o.bestFree+=v.total-v.best;
   o.greedyFree+=v.total-v.greedy;
   o.firstFree+=v.total-v.first;
   o.maxGreedyKeepOver=Math.max(o.maxGreedyKeepOver,v.greedy-v.best);
   o.maxFirstKeepOver=Math.max(o.maxFirstKeepOver,v.first-v.best);
 }
 cases.push(o);
}
const hand=solve([{size:10,verifiedCompatible:1},{size:10,verifiedCompatible:2},{size:15,verifiedCompatible:3},{size:1,verifiedCompatible:0}],3,0);
return {cases,hand};
})(),null,2));

const evaluate=(runs,retired,limit,feature,group,mode)=>{let best=[];const cap=Math.min(128,limit+retired.size);for(const run of runs){const ids=run.get(feature)||[];let upper=0;for(const [k,x] of run)if(Math.floor(k/4)===group)upper=Math.max(upper,x.at(-1)||0);if((mode&1)&&(upper===0||best.length===cap&&upper<=best[0]))continue;if((mode&2)&&ids.length===0)continue;best=[...new Set([...best,...ids.slice(-cap)])].sort((a,b)=>a-b).slice(-cap)}return best.filter(x=>!retired.has(x)).slice(-limit)};
let seed=0xa1bdde67;
function random(){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed>>>8;}
let cases=0;
for(let ix=0;ix<1600;ix++){
 const runs=Array.from({length:1+random()%8},()=>new Map(Array.from({length:12},(_,k)=>[k,[...new Set(Array.from({length:random()%11},()=>1+random()%85))].sort((a,b)=>a-b)])));
 const retired=new Set(Array.from({length:random()%20},()=>1+random()%85));
 for(let k=0;k<12;k++)for(const limit of [1,3,8,16,64,128]){
  const expected=evaluate(runs,retired,limit,k,Math.floor(k/4),0);
  for(const mode of [1,2,3]){
   if(String(evaluate(runs,retired,limit,k,Math.floor(k/4),mode))!==String(expected))throw Error("bounds changed answers");
   cases++;
  }
 }
}
console.log(JSON.stringify({checks:cases, seed:"a1bdde67"}));

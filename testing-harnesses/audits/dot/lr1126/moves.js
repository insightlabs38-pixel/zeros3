// Lower bound on explicit byte moves in current append/compact loop.
// Excludes reallocations, digest input and the final trailer parser.
const M=1<<20, results=[];
for(const size of [768<<10,3*M,32*M])for(const step of [16384,65536,300000]){
 let n=0,append=0,compact=0,compactions=0;
 for(let off=0;off<size;off+=step){
  const k=Math.min(step,size-off);
  append+=k;n+=k;
  if(n>2*M){compact+=M;compactions++;n=M;}
 }
 results.push({size,step,oldExplicitMoves:append+compact,compactions,
   ringUpperBeforeTrailer:size,extraExplicitMoves:compact});
}
console.log(JSON.stringify(results,null,2));

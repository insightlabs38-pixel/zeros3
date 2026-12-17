// Exact interval partition bytes for each count; finite-wave costs are a model.
// Run with node, optionally supplying a JSON object of sorted [lo,hi) lists.
const n=12,block=1<<14,member=1<<20,helper=8,MiB=1<<20;
const shapes=typeof process!=="undefined"&&process.argv.length>2
 ?JSON.parse(require("fs").readFileSync(process.argv[2],"utf8"))
 :{tight:Array.from({length:n},(_,i)=>[i*block,(i+1)*block]),spread:Array.from({length:n},(_,i)=>[i*81920,i*81920+block])};
function union(input){
 const spans=[];
 for(const [lo,hi] of input.slice().sort((a,b)=>a[0]-b[0])){
  if(!(lo>=0&&lo<hi&&hi<=member))throw Error("invalid proof span");
  const prior=spans.at(-1);
  if(prior&&lo<=prior[1])prior[1]=Math.max(prior[1],hi);
  else spans.push([lo,hi]);
 }
 return spans;
}
function frontier(input){
 const spans=union(input);
 const best=[];
 let current=spans.reduce((s,[a,b])=>s+b-a,0);
 const gaps=spans.slice(1).map(([a],i)=>a-spans[i][1]).sort((a,b)=>a-b);
 best.push({perHelperGroups:spans.length,bytes:current*helper});
 for(let i=0;i<gaps.length;i++){
  current+=gaps[i];
  best.push({perHelperGroups:spans.length-i-1,bytes:current*helper});
 }
 best.push({perHelperGroups:1,bytes:member*helper,fullMember:true});
 return best;
}
const rows=[];
for(const [name,input] of Object.entries(shapes))for(const slots of [1,4,8])for(const latency of [1,10,30]){
 const bps=80*MiB;
 const cost=x=>Math.ceil(helper*x.perHelperGroups/slots)*latency+x.bytes*1000/bps;
 const best=frontier(input).sort((a,b)=>cost(a)-cost(b))[0];
 rows.push({name,slots,latency,groups:best.perHelperGroups,bytes:best.bytes,full:!!best.fullMember,
   estimatedMs:Number(cost(best).toFixed(2))});
}
console.log(JSON.stringify(rows,null,2));

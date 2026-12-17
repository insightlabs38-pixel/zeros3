// A declarative maintenance model. A proof task shares a byte read only
// with the same immutable pack identity and proof window, never across epochs.
const compare=(a,b)=>a-b;
const requests=[]; 
for(let item=0;item<96;item++){
 const release=item%12;
 requests.push({key:item+":"+0,release,deadline:release+3,kind:"scrub"});
 if(item%4!==3){
  const r=release+(item%5)-1;
  requests.push({key:item+":"+(item%9===0?1:0),release:Math.max(r,0),
                 deadline:Math.max(r,0)+2,kind:"expiring-maintenance"});
 }
}
function schedule(input){
 const groups=new Map(),reads=[];
 for(const x of input){
  if(!groups.has(x.key))groups.set(x.key,[]);
  groups.get(x.key).push(x);
 }
 for(const [key,work] of groups){
  work.sort((a,b)=>compare(a.deadline,b.deadline));
  let prev=-1;
  for(const x of work){
   if(prev<x.release||prev>x.deadline){prev=x.deadline;reads.push([key,prev]);}
  }
 }
 for(const x of input)if(!reads.some(([k,t])=>x.key===k&&x.release<=t&&t<=x.deadline))throw Error("missed proof");
 return reads;
}
const baseline=requests.length;
const reads=schedule(requests);
const foreign=requests.map((x,i)=>({...x,key:x.key+":"+x.kind}));
const noCrossTask=schedule(foreign);
const deadlineShift=requests.map(x=>x.kind==="scrub"?x:{...x,release:x.release+9,deadline:x.deadline+9});
const shifted=schedule(deadlineShift);
console.log(JSON.stringify({baseline,sharedAtSameGeneration:reads.length,keptSeparate:noCrossTask.length,disjointDeadlines:shifted.length},null,2));

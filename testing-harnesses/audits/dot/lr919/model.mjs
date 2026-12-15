// LR919: deterministic queue geometry, not measured service times.
function model(blocks){
 let t=0;const done=new Map();
 const submissions=new Map();
 for(const [duration,ids] of blocks){
   t+=duration;
   for(const id of ids){done.set(id,t);submissions.set(id,Math.max(t,submissions.get(id)??0));}
 }
 return [...submissions].map(([submission,complete])=>({
   submission,conservative:t,
   releaseBySubmission:submission==="lead"?t:complete
 }));
}
const profiles={
  oneLead:[[1,["lead"]]],
  homogeneous:[[1,["lead","put-A","put-B","put-C"]]],
  mixed:[[1,["lead","put-A","batch-B"]],[4,["batch-B"]],[1,["batch-B","put-C"]],[5,["import-D"]],[1,["put-E"]]],
  serialBurst:[[1,["lead"]],[3,["import-A"]],[3,["import-B"]],[3,["import-C"]],[3,["import-D"]]],
  slowLead:[[9,["lead"]],[1,["put-A","put-B"]],[1,["import-C"]]],
};
const rows=Object.fromEntries(Object.entries(profiles).map(([name,b])=>[name,model(b)]));
if(rows.mixed.find(x=>x.submission==="batch-B").releaseBySubmission!==6)throw new Error("bulk receipt before final mutation");
if(rows.homogeneous.some(x=>x.conservative!==x.releaseBySubmission))throw new Error("made one durable group appear divisible");
if(Object.values(rows).some(x=>x.find(y=>y.submission==="lead")?.conservative!==x.find(y=>y.submission==="lead")?.releaseBySubmission))throw new Error("claimed early return from running leader");
const result={profiles,rows};

console.log(JSON.stringify(result,null,2));

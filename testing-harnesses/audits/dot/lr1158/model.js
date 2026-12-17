const result=(() => {
"use strict";
// An isolated replay-safe call that sees a 503 at t=0. Network latency,
// queueing and extra fallback calls are omitted. Millisecond-grid model.
function vanilla(open,deadline) {
 let success=0,attempts=0;
 for(let x=1;x<=100;x++)for(let y=1;y<=200;y++){
  if(x>deadline)continue;
  attempts++;
  if(x>=open){success++;continue;}
  if(x+y>deadline)continue;
  attempts++;
  if(x+y>=open)success++;
 }
 return {success:success/20000,expectedAdditionalAttempts:attempts/20000};
}
function addJitter(clientN,msSlots,capacity,openMS,hintMS,deadlineMS) {
 // Exact binomial expectation of how many independent retries a single
 // eligible slot can accept, then sum across available slots. No retries
 // inside this batch are queued and no second release wave is modeled.
 const attemptedSlots=Math.max(0,Math.min(msSlots,deadlineMS-hintMS+1));
 const eligible=Math.max(0,attemptedSlots-Math.max(0,openMS-hintMS));
 const expectedAttempts=clientN*attemptedSlots/msSlots;
 if(!eligible)return {eligible,expectedAccept:0,expectedAttempts};
 const q=1/msSlots;
 let p=(1-q)**clientN,accepted=0,mass=p;
 if(q===1)return {eligible,expectedAccept:Math.min(clientN,capacity),expectedAttempts:clientN};
 for(let i=1;i<=clientN;i++){
  p*=((clientN-i+1)/i)*(q/(1-q));
  mass+=p;accepted+=Math.min(capacity,i)*p;
 }
 if(Math.abs(mass-1)>1e-9)throw Error("occupancy distribution");
 return {eligible,expectedAccept:accepted*eligible,expectedAttempts};
}
const recovery=[50,150,250,350,800].map(open=>({open,uncapped:vanilla(open,1000),short:vanilla(open,220)}));
const batches=[];
for(const deadline of [900,1020,1200])for(const jitter of [1,20,100]){
 batches.push({deadline,jitter,...addJitter(64,jitter,2,800,1000,deadline)});
}
if(vanilla(1,1000).success!==1||vanilla(301,1000).success!==0||addJitter(64,1,2,800,1000,1000).expectedAccept!==2)throw Error("control");
return {recovery,batches};
})();
console.log(JSON.stringify(result,null,2));

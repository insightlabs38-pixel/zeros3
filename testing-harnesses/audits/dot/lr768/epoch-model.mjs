import assert from 'node:assert/strict';

// Only publication fences, not an operation-receipt protocol. A compact
// volatile generation vector is valid only in the issuing server epoch.
const events=['original','retry','put','sameBytes','delete','otherSameStripe','otherStripe','restart'];
const schemes=['absent','global','stripe','sameKey'];
const results=Object.fromEntries(schemes.map(s=>[s,{stale:0,applied:0,rejected:0,unrelatedOnlyRejected:0}]));
function finite(trace) {
 for (const scheme of schemes) {
  let state='absent', epoch=1, global=0, stripe=0, key=0, targetMutation=false;
  const changeTarget=()=>{global++;stripe++;key++;targetMutation=true};
  for(const e of trace) {
   if(e==='restart'){epoch++;global=stripe=key=0;continue;}
   if(e==='otherSameStripe'){global++;stripe++;continue;}
   if(e==='otherStripe'){global++;continue;}
   if(e==='put'||e==='sameBytes'){changeTarget();state=e==='put'?'other':'ours';continue;}
   if(e==='delete'){if(state!=='absent'){changeTarget();state='absent';}continue;}
   if(state!=='absent') continue;
   const g=scheme==='global'?global:scheme==='stripe'?stripe:key;
   const mode=results[scheme];
   if(scheme==='absent'||(epoch===1&&g===0)){
    mode.applied++;if(targetMutation)mode.stale++;
    changeTarget();state='ours';
   } else{
    mode.rejected++;if(!targetMutation&&epoch===1)mode.unrelatedOnlyRejected++;
   }
  }
 }
}
let n=0;
function visit(trace){
 finite(trace);n++;
 if(trace.length===6)return;
 for(const e of events) visit([...trace,e]);
}
visit([]);
assert(results.absent.stale>0);
for(const scheme of schemes.slice(1)) assert.equal(results[scheme].stale,0);
console.log(JSON.stringify({section:'finite',traces:n,counts:results}));

// Reproducible minimum conflicting checks for straight per-key writes:
// a batch was described at one point, must commit in the listed order,
// and is NOT allowed to retake its preconditions between siblings.
let state=0x7638a9cf;
function rnd(){state=(Math.imul(state,1664525)+1013904223)>>>0;return state/4294967296;}
function hash(x){
 x=Math.imul(x^(x>>>16),0x45d9f3b);x=Math.imul(x^(x>>>16),0x45d9f3b);return (x^(x>>>16))>>>0;
}
for(const backgroundChanges of [0,12]) for(const layout of ['spread','equiprefix']) for(const stripes of [1,64,256,1024,4096]) {
 const rounds=6000,width=32;
 let selfBlocked=0, bgBlocked=0, fullyAccepted=0;
 for(let rep=0;rep<rounds;rep++){
  const base=Math.floor(rnd()*1000000)*1024;
  const occupied=new Set(), background=new Set(), keys=new Set();
  for(let j=0;j<backgroundChanges;j++){
   const k=layout==='spread'?Math.floor(rnd()*1e9):base+width+Math.floor(rnd()*512);
   background.add((hash(k)%stripes));
  }
  let blocked=0;
  while(keys.size<width){
   const k=layout==='spread'?Math.floor(rnd()*1e9):base+keys.size;
   if(keys.has(k))continue;
   keys.add(k);
   const slot=hash(k)%stripes;
   if(background.has(slot)){bgBlocked++;blocked++;}
   else if(occupied.has(slot)){selfBlocked++;blocked++;}
   else occupied.add(slot);
  }
  if(blocked===0)fullyAccepted++;
 }
 console.log(JSON.stringify({section:'batch',layout,stripes,width,rounds,backgroundChanges,selfBlocked,bgBlocked,fullyAccepted}));
}

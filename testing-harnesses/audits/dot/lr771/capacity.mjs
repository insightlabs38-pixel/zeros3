import assert from 'node:assert/strict';

// Use measured mean frame bytes as a sizing illustration, not a bound
// on future record sizes or an observed request-rate distribution.
const profiles=[{name:'json',bytes:60660,n:182},{name:'compact-put',bytes:22860,n:182},{name:'compact-v2',bytes:20786,n:182}];
for (const {name,bytes,n} of profiles) for(const cap of [64<<10,128<<10,512<<10,1<<20]) {
 const records=Math.floor(cap*n/bytes);
 console.log(JSON.stringify({kind:'capacity',name,cap,records,at1k_ms:records,at10k_ms:records/10}));
}

// Intended one-key conflict check, comparing unconditional restart at a
// fresh cut with refresh-by-proof. Costs use small integer units; all
// touched events are first applied to the authoritative sequence.
const actions=['writeOther','createTarget','deleteTarget','prune','refresh','restart','retry'];
const outs={discardPrior:{writes:0,stale:0},verifiedRefresh:{writes:0,stale:0}};
let checked=0;
function test(seq){
 for(const [scheme,out] of Object.entries(outs)){
  let epoch=1,terminal=false,events=[],mark=0,expectedEpoch=1,any=false,live=false;
  const cap=3;
  function verify(){
   return epoch===expectedEpoch && !terminal && events.length-mark<=cap && !events.slice(mark).includes('key');
  }
  for(const event of seq){
   switch(event){
    case 'restart':epoch++;break;
    case 'writeOther':events.push('unrelated');break;
    case 'prune':events.push('prune');break;
    case 'createTarget':events.push('key');live=true;any=true;break;
    case 'deleteTarget':if(live){events.push('key');live=false;any=true;}break;
    case 'refresh':
     if(scheme==='discardPrior'){mark=events.length;expectedEpoch=epoch;}
     else if(verify()){mark=events.length;}
     else terminal=true;
     break;
    case 'retry':
     if(!live&&verify()){out.writes++;if(any)out.stale++;any=live=true;events.push('key');}
     break;
   }
  }
 }
}
function walk(seq){
 checked++;test(seq);
 if(seq.length===6)return;
 for(const action of actions)walk([...seq,action]);
}
walk([]);
assert(outs.discardPrior.stale>0);
assert.equal(outs.verifiedRefresh.stale,0);
console.log(JSON.stringify({kind:'refresh',checked,outs}));

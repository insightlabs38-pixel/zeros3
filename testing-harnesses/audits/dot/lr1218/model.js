console.log(JSON.stringify((function(){
// LR1218: two budgets can yield an identical path statfs observation.
// Keep strictly abstract units; no actual quota configuration or writes.
let comparisons=0, ambiguous=0, exactLedgerErrors=0, sharedOnlyOver=0;
const twins=[];
for(let reportedA=2;reportedA<=28;reportedA++)
for(let reportedB=2;reportedB<=28;reportedB++)
for(let needA=1;needA<=reportedA;needA++)
for(let needB=1;needB<=reportedB;needB++){
  const low=Math.max(reportedA,reportedB), high=reportedA+reportedB;
  const worlds=[{domain:low,quotas:[reportedA,reportedB]}, {domain:high,quotas:[reportedA,reportedB]}];
  const b=worlds.map(w=>w.quotas.map(q=>Math.min(q,w.domain)));
  if(b[0][0]!==b[1][0]||b[0][1]!==b[1][1])throw Error("not twin");
  const fits=worlds.map(w=>needA<=w.quotas[0]&&needB<=w.quotas[1]&&needA+needB<=w.domain);
  comparisons++;
  if(fits[0]!==fits[1]){
    ambiguous++;
    if(twins.length<8)twins.push({reports:b[0],needs:[needA,needB],physical:[low,high],decisions:fits});
  }
  for(const w of worlds) {
    const host=needA+needB<=w.domain;
    const local=needA<=w.quotas[0]&&needB<=w.quotas[1];
    const exact=([needA,needB].every((n,i)=>n<=w.quotas[i])&&host);
    if(exact!==(local&&host))exactLedgerErrors++;
    if(!host&&local)sharedOnlyOver++;
  }
}
return {comparisons,ambiguous,exactLedgerErrors,sharedOnlyOver,twins};
})(),null,2));

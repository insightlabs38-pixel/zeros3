// Append, remove a group cohort, then ask whether a distinct cohort
// leaves an older copy. Multiplicity is immaterial for that question.
let checks=0;
for(let n=0;n<=7;n++)for(let e=0;e<4**n;e++){
 let t=e,original=[],coalesced=[];
 for(let i=0;i<n;i++){const x=t&3;t>>=2;original.push(x);if(coalesced.at(-1)!==x)coalesced.push(x);}
 for(let gone=0;gone<16;gone++)for(let victim=0;victim<16;victim++){
  const keep=(x)=>((gone|victim)&(1<<x))===0;
  if(original.some(keep)!==coalesced.some(keep))throw Error("group membership changed");
  ++checks;
 }
}
console.log(JSON.stringify({checks,groups:4,maxHistory:7}));

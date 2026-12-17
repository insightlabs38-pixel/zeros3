"use strict";
const choices=[
 ["ok",200,"valid","eof"],["typed",200,"wrongType","eof"],
 ["late-read",200,"valid","read-error"],["typed-then-read",200,"wrongType","read-error"],
 ["size-then-type",200,"wrongType","over-limit"],["size",200,"valid","over-limit"],
 ["retry-http",503,"wrongType","eof"],["ordinary-http",404,"valid","eof"],
];
function outcome(seq,policy) {
 for(let i=0;i<3;i++){
  const [tag,status,parse,read]=choices[seq[i]];
  if(policy==="early" && status===200 && parse==="wrongType") return ["typed", i+1,false];
  if(read==="over-limit")return ["size",i+1,false];
  if(read==="read-error"){if(i<2)continue;return ["transport",i+1,false];}
  if(status===503){if(i<2)continue;return ["http503",i+1,false];}
  if(status!==200)return ["http"+status,i+1,false];
  return parse==="wrongType"?["typed",i+1,false]:["accepted",i+1,true];
 }
 throw Error("unreachable");
}
let scenarios=0,earlyMismatch=0,changedFrontier=0;
for(let a=0;a<choices.length;a++)for(let b=0;b<choices.length;b++)for(let c=0;c<choices.length;c++){
 const q=[a,b,c],s=outcome(q,"full"),p=outcome(q,"drain"),e=outcome(q,"early");
 scenarios++;
 if(JSON.stringify(s)!==JSON.stringify(p))throw Error("drain differs");
 if(JSON.stringify(s)!==JSON.stringify(e))earlyMismatch++;
 if(s[2]!==e[2])changedFrontier++;
}
console.log(JSON.stringify({schema:"lr1166/typed-transport-v1",scenarios,earlyMismatch,changedFrontier},null,2));

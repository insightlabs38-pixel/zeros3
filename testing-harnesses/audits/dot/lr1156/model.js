const result=(() => {
"use strict";
// A verified staging representation may be equivalent to the current
// bytes. Publishing a namespace update instead expects new bytes.
const A=1, B=2;
function survey(rule,expected){
 const init={old:true,target:0,proof:false,ref:false,grace:false,ack:false,slot:0};
 const code=s=>JSON.stringify(s);
 const seen=new Map([[code(init),{s:init,trace:[]}]]);
 const todo=[seen.get(code(init))];
 const failures={};
 let edges=0;
 for(let k=0;k<todo.length;k++){
  const {s,trace}=todo[k], n=[];
  const add=(action,delta)=>n.push([action,{...s,...delta}]);
  const usingTarget=s.ref&&s.proof&&s.target===expected;
  const safeOld=s.old && (expected===A||!s.ref);
  if(!usingTarget&&!safeOld) failures.read??=trace;
  if(s.ack&&!usingTarget) failures.ack??=trace;
  if(!s.old&&!usingTarget) failures.reclaim??=trace;
  if(!s.ref&&(rule==="strict"?s.proof:rule==="hint"?(s.proof||(expected===A&&s.slot!==0)):s.slot!==0)) add("publish-reference",{ref:true});
  if(s.slot===0) add("prepare-intent",{slot:1});
  if(s.slot&&s.target===0) add("put-target",{target:expected});
  if(s.target===expected&&!s.proof) add("verify-target",{proof:true});
  if(s.ref&&s.proof&&!s.ack) add("ack",{ack:true});
  if(s.ref&&!s.grace&&(rule==="eager"||usingTarget)) add("grace-elapses",{grace:true});
  if(s.old&&s.ref&&s.grace&&(rule==="eager"||usingTarget)) add("collect-old",{old:false});
  add("restart",{slot:0});
  for(const [action,newState] of n){
   edges++;const id=code(newState);
   if(!seen.has(id)){
    const step={s:newState,trace:[...trace,action]};
    seen.set(id,step);todo.push(step);
   }
  }
 }
 return {rule,expected,states:seen.size,edges,failures};
}
const results=[];
for(const r of ["strict","hint","eager"])for(const expected of [A,B])results.push(survey(r,expected));
if(results.slice(0,4).some(r=>Object.keys(r.failures).length)||
    !results[4].failures.reclaim||!results[5].failures.read) throw Error("unexpected ordering witness");
return results;
})();
console.log(JSON.stringify(result,null,2));

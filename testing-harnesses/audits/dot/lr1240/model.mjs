// LR1240: immutable objects under time-varying reclaim capacity.
// Each action rewrites one member. Partial old-object release is forbidden.
// A known backup expiry gates simulated release, not selection authority.
// Run: node lr1240/model.mjs
import { strict as assert } from "node:assert";
const sum=(a)=>a.reduce((s,x)=>s+x,0);
const still=(g,left,t)=>sum(g.map((x,i)=>left[i]||t<x.safe?x.bytes:0));
function run(g, caps, policy) {
  let left=g.map(x=>x.members), debt=0, carried=0;
  const actions=[], last=g.map(()=>null);
  caps.forEach((cap,t)=>{
    const a=[];
    const open=()=>left.map((n,i)=>n&&g[i].arrive<=t?i:-1).filter(i=>i>=0);
    const order=()=>open().sort((a,b)=>
      (g[a].members-left[a])-(g[b].members-left[b]) || a-b);
    const advance=i=>{left[i]--;carried+=g[i].write;a.push(i);if(!left[i])last[i]=t};
    if(policy!=="interleave") {
      const fit=open().filter(i=>left[i]<=cap && (policy==="fit"||g[i].safe<=t));
      fit.sort((a,b)=>g[b].bytes*left[a]-g[a].bytes*left[b]||a-b);
      if(fit.length) {const i=fit[0], n=left[i];for(let j=0;j<n;j++)advance(i);}
    }
    while(a.length<cap&&order().length)advance(order()[0]);
    actions.push(a);
    debt+=still(g.map(x=>x.arrive<=t?x:{...x,bytes:0}),left,t);
  });
  return {debt,carried,last,actions,left};
}
function oracle(g,caps){
  const memo=new Map();
  function dp(t,left){
    if(t===caps.length)return 0;
    const key=t+":"+left.join(",");
    if(memo.has(key))return memo.get(key);
    let best=Infinity;
    const need=Math.min(caps[t],sum(left.map((n,i)=>g[i].arrive<=t?n:0)));
    const now=g.map(x=>x.arrive<=t?x:{...x,bytes:0});
    function choices(i,cap,after){
      if(i===g.length){
        if(!cap)best=Math.min(best,still(now,after,t)+dp(t+1,after));
        return;
      }
      const bound=g[i].arrive<=t?Math.min(cap,left[i]):0;
      for(let n=0;n<=bound;n++)choices(i+1,cap-n,[...after,left[i]-n]);
    }
    choices(0,need,[]);
    assert(Number.isFinite(best));memo.set(key,best);return best;
  }
  return dp(0,g.map(x=>x.members));
}
function G(members,bytes,arrive=0,safe=0,write=1) {
  assert(members>0&&bytes>0&&safe>=arrive);
  return {members,bytes,arrive,safe,write};
}
function sample(g,caps){
  const p=Object.fromEntries(["interleave","fit","safe-fit"].map(k=>[k,run(g,caps,k)]));
  const lower=oracle(g,caps);
  for(const x of Object.values(p)){
    assert(x.debt>=lower);
    assert.equal(sum(x.left)+sum(x.actions.map(a=>a.length)),sum(g.map(y=>y.members)));
    assert(x.actions.every((a,t)=>a.length<=caps[t]));
  }
  return {p,lower};
}
const example={
 alternating:sample([G(4,100),G(4,100)],[4,4]),
 allOversize:sample([G(4,100),G(4,100)],[1,1,1,1,1,1,1,1]),
 pinned:sample([G(2,900,0,5),G(3,200)],[3,3,3,3,3,3]),
 densityTrap:sample([G(3,399),G(2,300),G(2,300)],[3,2,2]),
 burstAndHoldout:sample([G(5,900),G(2,300,1,1),G(2,300,2,2)],[2,2,2,2,2])
};
assert.equal(example.alternating.p.fit.debt,100);
assert.equal(example.alternating.p.interleave.debt,200);
assert.equal(example.allOversize.p.fit.actions[0][0],example.allOversize.p.interleave.actions[0][0]);
assert(example.allOversize.p.fit.actions.every(a=>a.length===1));
assert(example.pinned.p["safe-fit"].debt < example.pinned.p.fit.debt);
assert(example.densityTrap.lower < example.densityTrap.p.fit.debt);
const results={scenarios:0,fit:{wins:0,ties:0,losses:0,nonoracle:0},"safe-fit":{wins:0,ties:0,losses:0,nonoracle:0}};
const capsCases=[[1,1,1,1,1,1],[2,2,2,2,2,2],[4,1,1,3,2,2],[1,4,0,2,3,2],[3,3,1,1,2,2]];
const adverse={};
for(const a of [2,3,4])for(const b of [1,3,4])for(const c of [1,2,3])
for(const bytes of [[300,320,380],[900,120,180],[100,400,300]])
for(const arrival of [[0,0,0],[0,1,2]])for(const pin of [0,3,7])for(const caps of capsCases){
  const g=[G(a,bytes[0],0,pin,2),G(b,bytes[1],arrival[1],arrival[1],5),G(c,bytes[2],arrival[2],arrival[2])];
  const {p,lower}=sample(g,caps);
  results.scenarios++;
  for(const k of ["fit","safe-fit"]){
    const delta=p[k].debt-p.interleave.debt;
    results[k][delta===0?"ties":delta<0?"wins":"losses"]++;
    results[k].nonoracle+=Number(p[k].debt!==lower);
    if(delta>(adverse[k]?.delta??-1))adverse[k]={g,caps,delta,base:p.interleave.debt,trial:p[k].debt,lower};
  }
}
console.log(JSON.stringify({results,adverse,example},null,2));

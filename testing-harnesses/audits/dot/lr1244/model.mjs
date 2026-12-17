import { strict as assert } from "node:assert";
const sum=(xs,f)=>xs.reduce((n,x)=>n+f(x),0);
const source=x=>x.dead?0:x.source;
const stage=x=>x.dead?0:x.stage;
const mw=(x,mode)=>mode==="bytes"?source(x):1;
const beforeStage=(items,mode,cap)=>{
  const all=[...items];
  if(mode==="bytes"||all.length>cap)all.sort((a,b)=>
    (+b.dead)-(+a.dead) || (mode==="bytes"?(b.benefit/aRatio(b)-a.benefit/aRatio(a)):0) || b.benefit-a.benefit || a.i-b.i);
  return all;
};
const aRatio=x=>Math.max(x.source,1);
function take(ordered,use,cap){
  let spent=0;
  return ordered.filter(x=>{
    const v=use(x);
    if(spent+v>cap)return false;
    spent+=v;
    return true;
  });
}
const stats=(items,chosen,g,mode)=>{
  const selected=new Set(chosen.map(x=>x.i));
  return {
    masks:[...selected].sort((a,b)=>a-b), packs:chosen.length,
    source:sum(chosen,x=>mw(x,mode)), stage:sum(chosen,stage),
    full:sum(g,(x)=>x.pinned||items.some(y=>y.g===x.id&&!selected.has(y.i))?0:x.old),
  };
};
function evaluate(items,g,mode,cap,space){
  const ordered=beforeStage(items,mode,cap);
  const spent=x=>mw(x,mode);
  const base=take(take(ordered,spent,cap),stage,space);
  const baseIds=new Set(base.map(x=>x.i));
  const baseS=stats(items,base,g,mode);
  const joint=[];
  let jSource=0,jStage=0;
  for(const x of ordered){
    if(jSource+spent(x)>cap||jStage+stage(x)>space)continue;
    joint.push(x);jSource+=spent(x);jStage+=stage(x);
  }
  const unused=ordered.filter(x=>!baseIds.has(x.i));
  const residual={source:cap-baseS.source,stage:space-baseS.stage};
  const greedy=[...base];
  let gas=0,load=0;
  for(const x of unused){
    if(gas+spent(x)>residual.source||load+stage(x)>residual.stage)continue;
    greedy.push(x);gas+=spent(x);load+=stage(x);
  }
  const feasible=g.filter(x=>!x.pinned).map(x=>({x,list:unused.filter(y=>y.g===x.id)}))
    .filter(({list})=>list.length&&sum(list,spent)<=residual.source&&sum(list,stage)<=residual.stage)
    .sort((a,b)=>b.x.old-a.x.old||sum(a.list,stage)-sum(b.list,stage)||a.x.id-b.x.id);
  const group=base.concat(feasible[0]?.list??[]);
  let oracle=baseS.full,dominateOracle=baseS.full;
  for(let mask=0;mask<(1<<items.length);mask++){
    const subset=items.filter(x=>(mask&(1<<x.i))!==0);
    const s=stats(items,subset,g,mode);
    if(s.source<=cap&&s.stage<=space) {
      oracle=Math.max(oracle,s.full);
      if(base.every(x=>(mask&(1<<x.i))!==0))dominateOracle=Math.max(dominateOracle,s.full);
    }
  }
  const out=Object.fromEntries([["stock",base],["joint",joint],["tail",greedy],["group",group]].map(([n,c])=>[n,stats(items,c,g,mode)]));
  for(const x of Object.values(out))assert(x.full<=oracle&&x.source<=cap&&x.stage<=space);
  for(const k of ["tail","group"]){
    assert(out[k].full>=baseS.full&&out[k].full<=dominateOracle);
    assert(baseS.masks.every(x=>out[k].masks.includes(x)));
  }
  assert(!feasible.length||out.group.full>baseS.full);
  return {out,oracle,dominateOracle};
}
let r=0x5a9e28d3;
function rng(n){
  r=(Math.imul(r,1664525)+1013904223)>>>0;
  return ((r>>>8)%n);
}
const score=()=>({wins:0,ties:0,losses:0,moreWorkNoRelease:0});
const total={cases:0,joint:score(),tail:score(),group:score(),availableOracleGap:0,baselinePreservingOracleGap:0};
const example={};
for(let specimen=0;specimen<192;specimen++){
  const g=Array.from({length:3},(_,id)=>({id,old:80+rng(220),pinned:rng(6)===0}));
  const count=6+specimen%3;
  const items=Array.from({length:count},(_,i)=>{
    const dead=rng(9)===0;
    const source=3+rng(15);
    const stage=1+rng(10);
    return {i,g:i%3,source,stage,dead,benefit:1+rng(19)};
  });
  for(const mode of ["count","bytes"])for(const cap of (mode==="count"?[2,4,6]:[9,21,35]))for(const space of [7,14,21]){
    const x=evaluate(items,g,mode,cap,space),b=x.out.stock;
    total.cases++;
    total.availableOracleGap+=Number(x.oracle>b.full);
    total.baselinePreservingOracleGap+=Number(x.dominateOracle>b.full);
    for(const arm of ["joint","tail","group"]){
      const s=x.out[arm];
      total[arm][s.full===b.full?"ties":s.full>b.full?"wins":"losses"]++;
      if(s.full===b.full&&s.stage>b.stage)total[arm].moreWorkNoRelease++;
      if(s.full<b.full&&!example[arm+"Loses"])example[arm+"Loses"]={g,items,mode,cap,space,...x};
      if(s.full>b.full&&!example[arm+"Wins"])example[arm+"Wins"]={g,items,mode,cap,space,...x};
    }
  }
}
assert(total.joint.losses>0&&total.tail.moreWorkNoRelease>0&&total.group.moreWorkNoRelease===0);
console.log(JSON.stringify({total,example},null,2));

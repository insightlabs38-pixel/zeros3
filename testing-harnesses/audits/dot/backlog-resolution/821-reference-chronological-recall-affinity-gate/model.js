// Public SkyStore artifact, chronological object-granularity proxy. Call: node model.js T079.csv T065.csv
function analyze821(input,name,frac=0.5,affinityWindow=60000,affinityNeighbors=4) {
 const rows=input.split(/\r?\n/).filter(Boolean).slice(1).map((line,i)=>{const a=line.split(",");if(a.length!==6)throw Error("unexpected CSV row "+i);return {t:+a[0],op:a[1],region:a[2],id:a[3],n:+a[4],i};});
 const last=rows[rows.length-1].t,cut=Math.floor(last*frac),fitCut=Math.floor(cut*0.7),opCounts={};let prev=-1;for(const r of rows){if(r.t<prev||!Number.isSafeInteger(r.n)||r.n<0)throw Error("trace geometry");prev=r.t;opCounts[r.op]=(opCounts[r.op]||0)+1;}
 const known=new Map(); for(const r of rows){if(r.t>=cut)break;if(r.op==="PUT")known.set(r.id,r);else if(r.op==="DELETE")known.delete(r.id);}
 const test=rows.filter(x=>x.t>=cut);const train=rows.filter(x=>x.t<cut);let allTestGets=test.filter(x=>x.op==="GET").length;
 const out={name,rows:rows.length,last,cut,ops:opCounts,knownObjects:known.size,fitCut,frac,affinityWindow,affinityNeighbors,allTestGets,panels:[]};
 function hash(s){let h=2166136261;for(const c of s){h^=c.charCodeAt(0);h=Math.imul(h,16777619)}return h>>>0}
 for(const [below,target] of [[1<<20,8<<20],[4<<20,32<<20]]) for(const cohortMs of [3600000,86400000]){
  const objs=[...known.values()].filter(r=>r.n>0&&r.n<below).sort((a,b)=>a.t-b.t||a.i-b.i);const byID=new Map(objs.map(r=>[r.id,r]));const cohorts=new Map();for(const r of objs){const c=Math.floor(r.t/cohortMs);r.cohort=c;if(!cohorts.has(c))cohorts.set(c,[]);cohorts.get(c).push(r)}
  const adj=new Map();function add(a,b){if(a===b)return;let x=adj.get(a);if(!x){x=new Map();adj.set(a,x)}x.set(b,(x.get(b)||0)+1);}
  let lastReads=[];let trainGets=0;for(const r of train){if(r.t>=fitCut)break;if(r.op!=="GET"||!byID.has(r.id)||r.t<byID.get(r.id).t)continue;trainGets++;lastReads=lastReads.filter(q=>r.t-q.t<=affinityWindow&&q.id!==r.id);for(const q of lastReads){if(byID.get(q.id).cohort===byID.get(r.id).cohort){add(r.id,q.id);add(q.id,r.id)}}lastReads.push(r);if(lastReads.length>affinityNeighbors)lastReads.shift();}
  function layout(mode){let map=new Map(),sizes=[];for(const original of cohorts.values()){let a=mode===1?[...original].sort((x,y)=>hash(x.id)-hash(y.id)||x.i-y.i):original;const unused=new Set(a.map(x=>x.id));let cur=0;function earliest(){while(cur<a.length&&!unused.has(a[cur].id))cur++;return a[cur]}
   while(unused.size){let n=0,bundle=sizes.length,score=new Map();for(let k=0;k<64;k++){
    let candidate=null,best=-1;if(mode===2&&k!==0){for(const [id,w] of score){const q=byID.get(id);if(unused.has(id)&&n+q.n<=target&&(w>best||(w===best&&candidate&&q.i<candidate.i))){candidate=q;best=w}}}
    if(!candidate)candidate=earliest();if(!candidate||n+candidate.n>target)break;
    unused.delete(candidate.id);map.set(candidate.id,bundle);n+=candidate.n;
    if(mode===2){for(const [id,w] of adj.get(candidate.id)||[]){if(unused.has(id))score.set(id,(score.get(id)||0)+w)}}
   }if(n<=0)throw Error("no progress");sizes.push(n)}
  }const total=sizes.reduce((a,b)=>a+b,0);if(map.size!==objs.length||total!==objs.reduce((a,b)=>a+b.n,0))throw Error("layout conservation");return {map,sizes,total};}
  const policies=[layout(0),layout(1),layout(2)];let valid=new Set(byID.keys()),eligibleTestGets=0,heldEvents=[];for(const r of test){if(r.op==="PUT"||r.op==="DELETE"){valid.delete(r.id);continue}if(r.op==="GET"&&valid.has(r.id)){eligibleTestGets++;heldEvents.push(r)}}
  let trainEvents=train.filter(r=>r.op==="GET"&&byID.has(r.id)&&r.t>=byID.get(r.id).t);
  function evalWindows(events,windowMs,regional,policy){let window=-1,sets=new Map(),req=0,individual=0,touched=0,carrier=0,winCount=0;
    function flush(){for(const keys of sets.values()){const bs=new Set();for(const id of keys){req++;individual+=byID.get(id).n;bs.add(policy.map.get(id))}touched+=bs.size;for(const b of bs)carrier+=policy.sizes[b];winCount++}sets.clear()}
    for(const r of events){let w=Math.floor(r.t/windowMs);if(w!==window){flush();window=w}let region=regional?r.region:"all";if(!sets.has(region))sets.set(region,new Set());sets.get(region).add(r.id)}flush();return {winCount,req,individual,touched,carrier};}

  // For an offline placement at cut, hold the last 30% of the observed training
  // interval out from graph construction. Never use test rows for policy choice.
  const validation=trainEvents.filter(r=>r.t>=fitCut),vByCohort=new Map(),gateDecisions=[];
  for(const r of validation){const c=byID.get(r.id).cohort;if(!vByCohort.has(c))vByCohort.set(c,[]);vByCohort.get(c).push(r);}
  const hybrid={map:new Map(),sizes:[],total:0};
  for(const [cohort,objsInCohort] of cohorts){
    const events=vByCohort.get(cohort)||[],unique=new Set(events.map(r=>r.id)).size;
    let chosen=0,metrics=[];
    for(const w of [60000,3600000]){
      const base=evalWindows(events,w,false,policies[0]),aff=evalWindows(events,w,false,policies[2]);
      metrics.push([base.touched,aff.touched,base.carrier,aff.carrier]);
    }
    // Minimum evidence; both window scales must demonstrate 5% fewer carrier
    // touches and at most 1% extra whole-carrier bytes in validation.
    if(events.length>=64&&unique>=8&&metrics.every(m=>m[0]>0&&m[1]<=m[0]*0.95&&m[3]<=m[2]*1.01))chosen=2;
    gateDecisions.push({cohort,events:events.length,unique,chosen,metrics});
    const old=policies[chosen],newIDs=new Map();
    for(const r of objsInCohort){const b=old.map.get(r.id);if(!newIDs.has(b)){newIDs.set(b,hybrid.sizes.length);hybrid.sizes.push(old.sizes[b]);hybrid.total+=old.sizes[b];}hybrid.map.set(r.id,newIDs.get(b));}
  }
  if(hybrid.total!==policies[0].total||hybrid.map.size!==objs.length)throw Error("hybrid layout conservation");
  policies.push(hybrid);

  const p={below,target,cohortMs,gateDecisions,selected:gateDecisions.filter(d=>d.chosen===2).length,objects:objs.length,bytes:policies[0].total,cohorts:cohorts.size,trainGets,eligibleTestGets,edges:adj.size,bundles:policies.map(x=>x.sizes.length),metrics:[]};
  for(const [fold,events] of [["train",trainEvents],["test",heldEvents],["testLate",heldEvents.filter(r=>r.t>=Math.floor(last*0.75))]])for(const windowMs of [60000,3600000])for(const regional of [false,true]){
    let m=policies.map(x=>evalWindows(events,windowMs,regional,x)); if(!m.every(x=>x.req===m[0].req&&x.individual===m[0].individual))throw Error("mismatched requested set");
    p.metrics.push({fold,windowMs,regional,req:m[0].req,individual:m[0].individual,windows:m[0].winCount,carrierTouches:m.map(x=>x.touched),carrierBytes:m.map(x=>x.carrier)});
  }out.panels.push(p);
 }
 return out;
}
if(typeof require!=="undefined"){const fs=require("fs");let out=[];for(const p of process.argv.slice(2)){const data=fs.readFileSync(p,"utf8");for(const [frac,w,k] of [[.25,60000,4],[.5,60000,4],[.75,60000,4],[.5,300000,8]])out.push(analyze821(data,p,frac,w,k));}console.log(JSON.stringify(out,null,2));}


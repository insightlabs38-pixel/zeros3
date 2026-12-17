import { strict as assert } from "node:assert";
const ids=["hot/A","hot/B","cold/A","cold/C"];
function masks(width){
  return Array.from({length:1<<width},(_,n)=>Array.from({length:width},(_,i)=>Boolean(n&(1<<i))));
}
const plan=(snapshot,chosen,retire)=>{
  const byKey=new Map(chosen.map(k=>[k,[]]));
  snapshot.rows.forEach((row,i)=>{
    if(!row.gone&&byKey.has(row.key))byKey.get(row.key).push(i);
  });
  return {snapshot,byKey,authorized:new Set(chosen.filter(k=>retire.has(k)))};
};
function fresh(st,chosen){
  const hits=new Set(), swapped=[];
  for(const k of chosen){
    if(!st.retire.has(k))continue;
    swapped.push(k);
    st.snapshot.rows.forEach((row,i)=>{if(!row.gone&&row.key===k)hits.add(i)});
  }
  return shape(hits,swapped);
}
const shape=(hits,swapped)=>[Array.from(hits).sort((a,b)=>a-b),[...swapped].sort()];
function captured(st,chosen,p,bindSnapshot,bindLedger){
  if(bindSnapshot&&st.snapshot!==p.snapshot)return fresh(st,chosen);
  const hits=new Set(),swapped=[];
  for(const k of chosen){
    if(!(bindLedger?st.retire:p.authorized).has(k))continue;
    swapped.push(k);
    for(const i of p.byKey.get(k)??[])hits.add(i);
  }
  return shape(hits,swapped);
}
const step=[
  ["no change",s=>s],
  ...ids.map(k=>["cancel "+k,s=>({...s,retire:new Set([...s.retire].filter(x=>x!==k))})]),
  ...ids.map(k=>["register "+k,s=>({...s,retire:new Set([...s.retire,k])})]),
  ...ids.map(k=>["append "+k,s=>({...s,snapshot:{rows:[...s.snapshot.rows,{key:k,gone:false}]}})]),
  ["rebuild shifting ordinals",s=>({...s,snapshot:{rows:[...s.snapshot.rows].reverse().filter(r=>!r.gone)}})],
  ["retire first descriptor",s=>({...s,snapshot:{rows:s.snapshot.rows.map((r,i)=>i===0?{...r,gone:true}:r)}})],
  ["unrelated bookkeeping",s=>({...s,retire:new Set([...s.retire,"warm/other"])})],
];
const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const out={cases:0,fallback:0,pointerOnlyWrong:0,pointerOnlyExtraHidden:0,ledgerOnlyWrong:0,bothWrong:0};
const first={};
for(const geom of [
 [ids[0],ids[1],ids[2],ids[3]],
 [ids[2],ids[0],ids[1],ids[0]],
 [ids[0],ids[3],ids[2],ids[3]],
])for(const gone of masks(4))for(const initial of masks(4))for(const future of masks(4)){
  const start={snapshot:{rows:geom.map((key,i)=>({key,gone:gone[i]}))},retire:new Set(ids.filter((_,i)=>initial[i]))};
  const chosen=ids.filter((_,i)=>future[i]);
  const p=plan(start.snapshot,chosen,start.retire);
  for(const [ln,l] of step)for(const [rn,r] of step){
    const after=r(l(start));
    const expected=fresh(after,chosen);
    const pointer=captured(after,chosen,p,true,false), ledger=captured(after,chosen,p,false,true);
    const both=captured(after,chosen,p,true,true);
    out.cases++;
    out.fallback+=Number(after.snapshot!==start.snapshot);
    if(!same(pointer,expected)){
      out.pointerOnlyWrong++;
      if(pointer[0].some(i=>!expected[0].includes(i))){
        out.pointerOnlyExtraHidden++;
        first.extra??={geom,gone,initial,chosen,steps:[ln,rn],expected,observed:pointer};
      }
      first.pointer??={geom,gone,initial,chosen,steps:[ln,rn],expected,observed:pointer};
    }
    if(!same(ledger,expected)){
      out.ledgerOnlyWrong++;
      first.ledger??={geom,gone,initial,chosen,steps:[ln,rn],expected,observed:ledger};
    }
    out.bothWrong+=Number(!same(both,expected));
  }
}
assert(out.pointerOnlyExtraHidden>0&&out.ledgerOnlyWrong>0);
assert.equal(out.bothWrong,0);
console.log(JSON.stringify({out,first},null,2));

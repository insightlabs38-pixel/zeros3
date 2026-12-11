// LR464 causal replay. Synthetic check only until fed a native verified trace.
function run(rows,{cutoffs,target=512*1024,unit=4096,maxPacks=8,record=96,recordHeader=44,overhead=80,policy="stock"}){
  const ceil=n=>Math.ceil(n/unit)*unit;
  const bytes=p=>overhead+p.reduce((n,r)=>n+record+r.bytes,0);
  const charged=ps=>ps.reduce((n,p)=>n+ceil(bytes(p)),0);
  const mk=seq=>{
    const out=[];let cur=[],n=overhead;
    for(const r of seq){
      if(cur.length&&n+record+r.bytes>target){out.push(cur);cur=[];n=overhead;}
      cur.push(r);n+=record+r.bytes;
    }
    if(cur.length)out.push(cur);return out;
  };
  // planPackBatches uses body plus 44-byte record headers for boundaries;
  // physical payload, index, headers and padding are charged separately.
  const carryBatches=rs=>{
    const out=[];let cur=[],n=0;
    for(const r of rs){
      cur.push(r);n+=r.bytes+recordHeader;
      if(n>=target){out.push(cur);cur=[];n=0;}
    }
    if(cur.length){
      if(n<target/8 && out.length)out[out.length-1].push(...cur);
      else out.push(cur);
    }
    return out;
  };
  const key=(x,stage)=>{
    // Only the oracle accesses future last-reference death for placement.
    if(policy==="oracle")return Math.min(3, Math.max(0,x.dead-stage-1));
    if(policy==="tenure")return Number(stage-x.birth>=2);
    if(policy==="moved")return Number(x.moves>0);
    if(policy==="pin")return Number(x.pinNow?.[stage]===true);
    return 0;
  };
  let packs=mk(rows.map(r=>({...r,moves:0})));
  const initial=charged(packs), logical=packs.reduce((n,p)=>n+bytes(p),0), initialPacks=packs.length;let carry=0,peak=initial;const phases=[];
  for(const stage of cutoffs){
    const eligible=packs.flatMap((p,k)=>{
      const alive=p.filter(x=>x.dead>stage);
      const keep=alive.length?bytes(alive):0;
      return !alive.length || (alive.length<p.length && keep*100<50*bytes(p))
          ? [{k,alive,saved:bytes(p)-keep}] : [];
    }).sort((a,b)=>b.saved-a.saved||a.k-b.k).slice(0,maxPacks);
    const chosen=new Set(eligible.map(e=>e.k));const groups=new Map();
    // DF69/70 carries packs by first live data digest and each pack's
    // records in original order. All test packs here are hot raw data.
    const lead=e=>String(e.alive[0]?.id??"");
    for(const e of eligible.sort((a,b)=>lead(a)<lead(b)?-1:lead(a)>lead(b)?1:a.k-b.k))for(const r of e.alive){
      const stream=key(r,stage);
      if(!groups.has(stream))groups.set(stream,[]);
      groups.get(stream).push({...r,moves:r.moves+1});
    }
    const next=[...groups.entries()].sort((x,y)=>x[0]-y[0]).flatMap(([,rs])=>carryBatches(rs));
    const written=charged(next),before=charged(packs);
    peak=Math.max(peak,before+written);
    carry+=written;
    packs=packs.filter((_,k)=>!chosen.has(k)).concat(next);
    const required=rows.filter(r=>r.dead>stage).map(r=>r.id).sort().join(",");
    const actual=packs.flat().filter(r=>r.dead>stage).map(r=>r.id).sort().join(",");
    if(required!==actual)throw new Error("live set changed");
    phases.push({stage,before,physical:charged(packs),written,selected:chosen.size,newPacks:next.length,live:required?required.split(",").length:0});
  }
  return {policy,initial,logical,initialPacks,carry,peak,phases};
}
module.exports={run};

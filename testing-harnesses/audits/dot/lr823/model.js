// LR823: deterministic visibility bookkeeping model, not native engine timing.
function shape(lane,pct,groupsN,rows,outsideN,seed){
 const groups=[],win=new Map(),outside=[];
 let state=seed>>>0;
 const next=()=>state=(Math.imul(state,1664525)+1013904223)>>>0;
 for(let q=0;q<groupsN;q++){
  const g={q,rows:[],end:16,live:0};groups.push(g);
  for(let j=0;j<rows;j++){
   const id=lane==="history"?j%256:q*rows+j;
   const n=95+(id%7);
   const e={q,id,off:g.end,n,tomb:(j%67===0)};
   const x=win.get(id);
   if(x&&x.q<groupsN)groups[x.q].live-=x.n;
   g.rows.push(e);g.end+=n;g.live+=n;
   win.set(id,e);
   if(lane!=="history"&&(next()>>>16)%100>=pct){
    g.live-=n;
    win.set(id,{q:groupsN,id,off:outside.length*100,n,tomb:e.tomb});
    outside.push(id);
   }
  }
 }
 for(let j=0;j<outsideN;j++){
  const id=groupsN*rows+j;
  win.set(id,{q:groupsN,id,off:j*100,n:96,tomb:false});
 }
 let visited=0,matches=0;
 const collect=(arm)=>{
  const hits=new Map(),masks=new Map(),positions=new Map();
  const stats={arm,poolBytes:0,globalDescriptors:0,pointChecks:0,prefixProbes:0,framesScanned:0,positive:0,tombs:0,skipEmpty:0};
  if(arm==="sparse"||arm==="bitmap"){
   for(const g of groups)if(g.live!==0){
    if(arm==="bitmap"){
     const m=new Uint32Array(Math.ceil(g.end/32));masks.set(g.q,m);stats.poolBytes+=m.byteLength;
    }else positions.set(g.q,[]);
   }
   for(const e of win.values()){
    stats.globalDescriptors++;
    if(e.q>=groupsN)continue;
    if(arm==="bitmap"){masks.get(e.q)[e.off>>>5]|=(1<<(e.off&31));}
    else positions.get(e.q).push(e.off);
   }
   if(arm==="sparse"){
    for(const xs of positions.values()){xs.sort((a,b)=>a-b);stats.poolBytes+=4*xs.length;}
   }
  }
  for(const g of groups){
   let cursor=0;
   for(const e of g.rows){
    stats.framesScanned++;
    if(arm!=="stock"&&g.live===0){stats.skipEmpty++;continue;}
    if(arm==="bitmap"){
     stats.prefixProbes++;
     if((masks.get(g.q)[e.off>>>5]&(1<<(e.off&31)))===0)continue;
    }else if(arm==="sparse"){
     const xs=positions.get(g.q);
     stats.prefixProbes++;
     if(xs[cursor]!==e.off)continue;
     cursor++;
    }
    stats.pointChecks++;
    const w=win.get(e.id);
    // The positive check remains authoritative: matching physical slot and digest.
    if(w!==e)continue;
    stats.positive++;stats.tombs+=Number(e.tomb);
    hits.set(e.id,[e.q,e.off,e.n,e.tomb]);
   }
  }
  return {stats,hits};
 };
 const stock=collect("stock");
 const others=[];
 for(const arm of ["zero","sparse","bitmap"]){
  const trial=collect(arm);
  if(trial.hits.size!==stock.hits.size)throw Error("masked current record");
  for(const [k,v] of trial.hits){
   const want=stock.hits.get(k);
   if(!want||v.some((z,i)=>z!==want[i]))throw Error("winner or tomb changed");
  }
  others.push(trial.stats);
 }
 return {lane,pct,groupsN,rows,outsideN,seed,stock:stock.stats,others};
}
function run(){
 const out=[];
 for(const seed of [100019,231001]){
  for(const outside of [0,524288]){
   out.push(shape("history",0,16,4096,outside,seed));
   for(const pct of [0,1,10,40]){
    out.push(shape("spread",pct,16,4096,outside,seed));
   }
  }
 }
 return out;
}
if(typeof process!=="undefined")console.log(JSON.stringify(run(),null,2));

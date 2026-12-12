// Run with node model.js. All bytes are relative model units, not measurements.
const rows = (()=>{

const size=(i)=>1+(i*17%31);
const tracks=24, cycles=72;
function trial(kind,policy,cap,keep){
  let packs=[], histories=Array.from({length:tracks},()=>[]), pinned=new Set(), live=new Set();
  const last=new Map(), score=new Map(), born=new Map(), recSizes=new Map();
  let compact=0, input=0, ingestFraming=0, maxDisk=0, packCreated=0;
  const cost=p=>p.b+4;
  const open=()=>({ids:[],b:0});
  const count=()=>packs.reduce((s,p)=>s+cost(p),0);
  const add=(p,k)=>{p.ids.push(k);p.b+=recSizes.get(k);};
  const close=p=>{if(p.ids.length){packs.push(p);packCreated++}};
  for(let tick=0;tick<cycles;tick++){
    let physical=new Set(packs.flatMap(p=>p.ids));
    let staged=[open(),open()];
    const newLive=new Set();
    for(let k=0;k<tracks;k++){
      const group=k%4;
      const period=(kind==='ramp'&&tick>=32)?[19,8,3,1][group]:[1,3,8,19][group];
      const update=tick===0||(tick+k%period)%period===0;
      if(update){
        const rawID=kind==='reuse'||kind==='pinned'?k+':'+Math.floor(tick/period)%4:k+':'+tick;
        const id=(kind==='reuse'||kind==='pinned')&&group<2&&k%3===0?'shared:'+rawID.split(':')[1]:rawID;
        if(histories[k][0]!==id) histories[k]=[id,...histories[k]].slice(0,keep+1);
        if(!physical.has(id)){
          const old=last.get(k); const gap=old===undefined?Infinity:tick-old;
          const s=score.get(group);
          let channel=0;
          if(policy==='known-role')channel=group<2?0:1;
          if(policy==='last-gap')channel=gap<=4?0:1;
          if(policy==='expiry-feedback')channel=(s?.n>=3?s.ema<=9:gap<=4)?0:1;
          let p=staged[channel];if(!recSizes.has(id))recSizes.set(id,size(k));
          if(p.ids.length&&p.b+recSizes.get(id)>cap){close(p);ingestFraming+=4;p=staged[channel]=open();}
          add(p,id);physical.add(id);born.set(id,[tick,group]);input+=recSizes.get(id);
        }
        last.set(k,tick);
      }
      for(const id of histories[k])newLive.add(id);
    }
    for(const p of staged)if(p.ids.length){close(p);ingestFraming+=4;}
    if(kind==='pinned'&&tick%12===0)for(const h of histories)if(h[0]&&parseInt(h[0].split(':')[1])%2===0)pinned.add(h[0]);
    if(kind==='pinned'&&tick%19===18)pinned=new Set([...pinned].slice(Math.floor(pinned.size/2)));
    for(const id of pinned)newLive.add(id);
    for(const id of live)if(!newLive.has(id)){
      const x=born.get(id);if(!x)continue;
      const [start,group]=x,v=score.get(group)??{n:0,ema:tick-start};
      v.n++;v.ema=(3*v.ema+tick-start)/4;score.set(group,v);
    }
    live=newLive;
    maxDisk=Math.max(maxDisk,count());
    let candidates=[];
    packs=packs.filter(p=>{
      const ids=p.ids.filter(id=>live.has(id));
      const b=ids.reduce((a,id)=>a+recSizes.get(id),0);
      if(!b)return false;
      if(b*2<p.b)candidates.push({p,b,ids});
      return true;
    });
    candidates.sort((a,b)=>(b.p.b-b.b)-(a.p.b-a.b));
    const selected=candidates.slice(0,2), excluded=new Set(selected.map(x=>x.p));
    packs=packs.filter(p=>!excluded.has(p));
    if(selected.length){
      let p=open();
      for(const c of selected)for(const id of c.ids){
        if(p.ids.length&&p.b+recSizes.get(id)>cap){close(p);compact+=cost(p);p=open();}
        add(p,id);
      }
      close(p);if(p.ids.length)compact+=cost(p);
    }
    const remain=new Set(packs.flatMap(p=>p.ids));
    for(const id of live)if(!remain.has(id))throw Error('missing live record '+kind+':'+tick+':'+id);
  }
  return {compact,input,ingestFraming,totalWrites:compact+input+ingestFraming,maxDisk,finalDisk:count(),packs:packs.length,packCreated,writeOverhead: +(compact/input).toFixed(4)};
}
const lines=[];
for(const [cap,keep] of [[155,1],[245,2],[97,0]])for(const kind of ['steady','ramp','reuse','pinned']){
  for(const policy of ['mixed','known-role','last-gap','expiry-feedback'])lines.push({cap,keep,kind,policy,...trial(kind,policy,cap,keep)});
}
return lines;

})();
console.log(JSON.stringify(rows,null,2));

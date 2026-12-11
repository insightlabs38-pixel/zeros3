
const CAP=256,AHEAD=128;
function tape(style,seed){
 let s=seed|0;
 const r=m=>{s^=s<<13;s^=s>>>17;s^=s<<5;return(s>>>0)%m};
 const rows=[];
 for(let t=0;t<1400;t++){
  let pack=style==="loose"?r(20):style==="burst"?Math.floor(t/16)%13:r(4);
  let ranges,targets;
  switch(style){
   case "late-small":
    ranges=[[0,144],[300+(t%16)*8,308+(t%16)*8]];
    targets=[ranges[0][0]+14,ranges[1][0]+2];break;
   case "warm-prefix":
    ranges=[[0,80],[220+(t%18)*6,226+(t%18)*6]];
    targets=[r(80),ranges[1][0]+r(6)];break;
   case "loose":
    {const a=25*r(14), b=400+15*r(8);ranges=[[a,a+48],[b,b+12]];targets=[a+r(48),b+r(12)];}
    break;
   case "burst":
    {const a=48*(Math.floor(t/8)%7);ranges=[[a,a+52],[500,516]];targets=[a+r(36),500+r(16)];}
    break;
   case "bad-hint":
    ranges=[[16*r(19),136+16*r(19)],[450,466]].map(([a,b])=>[a,Math.max(a+20,b)]);
    targets=[480+r(8)];break;
   default:
    ranges=[[0,8],[40,48]];targets=[r(8),40+r(8)];pack=0;
  }
  rows.push({pack,ranges,targets,lead:3+r(5),gap:5+r(6)});
 }
 return rows;
}
function sim(rows,policy){
 const ready=new Map,pending=new Map,events=new Map;
 let ahead=0,peak=0,total=0,demandMiss=0,wait=0,hit=0,pref=0,fetched=0,useful=0,ownedEmpty=0,largest=0;
 const demand=rows.map(()=>[]);
 function queue(t,fn){const x=events.get(t)||[];x.push(fn);events.set(t,x);}
 function resident(k,row){
  ready.delete(k);ready.set(k,row);
  if(ready.size>CAP)ready.delete(ready.keys().next().value);
 }
 function issue(keys,t,lag,charge,isPref){
  if(isPref){
   ahead+=charge;peak=Math.max(peak,ahead);
   if(ahead>AHEAD)throw Error("admission exceeds budget");
   pref+=keys.length;
  }
  if(!keys.length){if(charge){ownedEmpty++;queue(t+1,()=>{ahead-=charge});}return;}
  fetched+=keys.length;
  const arr=keys.map(k=>{const x={isPref,use:false};pending.set(k,x);return[k,x]});
  queue(t+lag,()=>{
   ahead-=charge;
   for(const[k,x]of arr){pending.delete(k);resident(k,x);}
  });
 }
 for(let t=0;t<rows.length+30;t++){
  for(const f of events.get(t)||[])f();events.delete(t);
  if(t<rows.length){
   const {pack,ranges,targets,lead,gap}=rows[t];
   queue(t+lead,()=>{
    for(const i of targets){
     total++;const k=pack*1024+i;
     if(ready.has(k)){
      hit++;const x=ready.get(k);if(x.isPref&&!x.use){useful++;x.use=true;}resident(k,x);continue;
     }
     if(pending.has(k)){
      wait++;const x=pending.get(k);if(x.isPref&&!x.use){useful++;x.use=true;}continue;
     }
     demandMiss++;issue([k],t+lead,gap,0,false);
    }
   });
   for(const [lo,hi]of ranges){
    const keys=[];
    for(let i=lo;i<hi;i++){const k=pack*1024+i;if(!ready.has(k)&&!pending.has(k))keys.push(k);}
    const charge=policy==="owned"?keys.length:hi-lo;
    if(charge>AHEAD&&(policy==="skip-oversize"||policy==="owned")){largest++;continue}
    if(ahead+charge>AHEAD)break;
    if(policy==="empty-refund"&&!keys.length){ownedEmpty++;continue;}
    if(policy==="owned"&&!keys.length)continue;
    issue(keys,t,gap,charge,true);
   }
  }
 }
 if(total!==demandMiss+wait+hit||ahead!==0)throw Error("accounting");
 return [total,hit,wait,demandMiss,pref,useful,fetched,peak,ownedEmpty,largest];
}
function run(){
 const lines=["shape,seed,mode,demand_pages,ready_hits,pending_hits,demand_fetch,prefetched,used_prefetch,total_fetched,peak_reservations,admitted_empty_ranges,oversized_skips"];
 for(const shape of ["fit","late-small","warm-prefix","loose","burst","bad-hint"])for(let s=985;s<994;s++){
  const a=tape(shape,s);
  for(const mode of ["stock","empty-refund","skip-oversize","owned"])lines.push([shape,s,mode,...sim(a,mode)].join(","));
 }
 return lines.join("\n")+"\n";
}
if(typeof console!=="undefined"&&typeof process!=="undefined")console.log(run().trimEnd());


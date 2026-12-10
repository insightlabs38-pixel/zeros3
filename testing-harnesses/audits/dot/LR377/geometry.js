// LR377: hosted, deterministic geometry check. No runtime-speed claim.
const nw=1<<22, hbits=22;
const shapes=["periodic","vocabulary","mixed","random"];
function rnd(s){return ()=>{s^=s<<13;s^=s>>>17;s^=s<<5;return s>>>0}}
function build(n,shape){
 const rng=rnd(771553+n), d=new Uint8Array(n);
 for(let i=0;i<n;i++){
  if(shape==="periodic")d[i]=i%31;
  else if(shape==="vocabulary"){const word=(i>>>3)%193;d[i]=Math.imul(word+1,0x62227bd3)>>>((i%4)*8);}
  else if(shape==="mixed"&&i%128<112)d[i]=i%17;
  else d[i]=rng()&255;
 }
 return d;
}
function run(n,shape){
 const stock=new Uint32Array(nw), slots=1<<Math.ceil(Math.log2(2*n)), mask=slots-1;
 const d=build(n,shape), keys=new Uint32Array(slots), vals=new Uint32Array(slots);
 let unique=0, probes=0,max=0, headMiss=0, get=0;
 function pos(h){let p=Math.imul(h,2654435761)&mask,k=0;for(;keys[p]&&keys[p]!==h+1;p=(p+1)&mask){k++;if(k>slots)throw new Error("full");} probes+=k+1;get++;max=Math.max(max,k+1);return p}
 const dv=new DataView(d.buffer);
 const rng=rnd(n+1);
 for(let i=0;i<n-3;i++){
  const h=Math.imul(dv.getUint32(i,true),2654435761)>>>(32-hbits), p=pos(h);
  if(stock[h]!==vals[p])throw new Error("different predecessor");
  if(keys[p]===0){keys[p]=h+1;unique++}
  // Cross the uint32 wrap in every run.
  let link=(i-4051)>>>0; vals[p]=stock[h]=link;
  if((i%19)===1){const k=rng()&(nw-1); if(stock[k]!==vals[pos(k)])throw new Error("different head"); if(!stock[k])headMiss++}
 }
 return {n,shape,unique,slots,denseBytes:nw*4,sparseBytes:slots*8,load:+(unique/slots).toFixed(4),meanSlotProbes:+(probes/get).toFixed(3),maxSlotProbes:max,headMiss};
}
const output=[];
for(const n of [32768,131072,262144])for(const s of shapes)output.push(run(n,s));console.log(JSON.stringify(output,null,2));
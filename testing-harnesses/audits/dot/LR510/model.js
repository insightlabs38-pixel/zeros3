
const configurations=[["wire",16,0],["stock",40,0],["f16",16,16],["f64",16,64],["f256",16,256]];
function tape(n,packs,style,count){
 let x=941709;
 const r=m=>{x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)%m};
 const arr=Array.from({length:packs},(_,id)=>{
   const keys=new Float64Array(n);
   let off=id*7;
   for(let i=0;i<n;i++){off+=80+(i%27===0?276000:r(48000));keys[i]=off;}
   return keys;
 });
 const queries=[];
 for(let i=0;i<count;i++){
  const pack=style==="hot"?i%9===0?r(packs):r(Math.min(packs,3)):style==="burst"?Math.floor(i/64)%packs:r(packs);
  const idx=style==="burst"?(Math.floor(i/64)*233+i%64)%n:r(n);
  queries.push([pack,arr[pack][idx]+(i%5===0?1:0),i%5===0?-1:idx]);
 }
 return [arr,queries];
}
function measure(fixture,qs,config,capacity){
 const [_,record,step]=config,n=fixture[0].length;
 const lines=new Map;
 let probes=0,misses=0,touches=0,resident=0;
 function touch(pack,offset){
  const line=pack*2**21+Math.floor(offset/64);
  touches++;
  if(lines.delete(line)){lines.set(line,true);return;}
  misses++;lines.set(line,true);if(lines.size>capacity)lines.delete(lines.keys().next().value);
 }
 for(const [pn,key,expected] of qs){
  const ks=fixture[pn];
  let lo=0,hi=n;
  if(step){
   let a=0,b=Math.ceil(n/step);
   while(a<b){
    const m=Math.floor((a+b)/2),f=Math.min(n,(m+1)*step)-1;
    probes++;touch(pn,2**24+m*8);
    if(ks[f]<key)a=m+1;else b=m;
   }
   lo=a*step;hi=Math.min(n,(a+1)*step);
  }
  while(lo<hi){
   const m=Math.floor((lo+hi)/2);probes++;touch(pn,(record===16?16:0)+m*record);
   if(ks[m]<key)lo=m+1;else hi=m;
  }
  if(lo<n)touch(pn,(record===16?16:0)+lo*record);
  const actual=ks[lo]===key?lo:-1;
  if(actual!==expected)throw Error("lookup differs");
  // Compact projections read one auxiliary start offset on a hit.
  if(actual>=0&&record===16)touch(pn,2**25+actual*8);
  resident=Math.max(resident,lines.size);
 }
 return [probes/qs.length,misses/qs.length,touches/qs.length,resident,step?Math.ceil(n/step)*8:0];
}
function run(){
 let csv="rows,packs,style,lineBudget,arm,meanProbes,meanLineMisses,meanTouches,peakLines,bytesExtraPerPack\n";
 for(const n of [512,4096,65536]) for(const packs of [2,16,64]) for(const style of ["uniform","hot","burst"]){
  const [f,t]=tape(n,packs,style,4200);
  for(const c of [512,4096])for(const arm of configurations){
   const v=measure(f,t,arm,c);
   csv+=[n,packs,style,c,arm[0],...v.slice(0,3).map(x=>x.toFixed(5)),...v.slice(3)].join(",")+"\n";
  }
 }
 return csv;
}
if(typeof process!=="undefined"&&typeof console!=="undefined")console.log(run().trimEnd());

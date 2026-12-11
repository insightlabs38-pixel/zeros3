
const cap=32*1024*1024;
function fixture(shape,key){
 let n=0,payload=0;
 if(shape==="raw"){n=2048+96*(key%41);payload=96;}
 if(shape==="tables"){n=1200+128*(key%51);payload=36+36*(1+key%8);}
 if(shape==="many-small"){n=32+6*(key%41);payload=80;}
 if(shape==="heterogeneous"){n=key%7===0?20000:448+48*(key%19);payload=key%9===0?360:96;}
 const wire=16+n*(16+payload);
 return {n,wire};
}
function trace(shape,seed){
 let x=seed|0;
 const rand=m=>{x^=x<<13;x^=x>>>17;x^=x<<5;return(x>>>0)%m};
 const t=[];
 for(let i=0;i<30000;i++){
  if(shape==="sequential")t.push(i%128);
  if(shape==="hot-scan")t.push(i%4===0?96+rand(192):rand(32));
  if(shape==="shape-shift")t.push(Math.floor(i/3750)*22+rand(68));
  if(shape==="bursty")t.push(i%8===0?rand(144):(Math.floor(i/8)*29)%144);
  if(shape==="warmfit")t.push(rand(16));
 }
 return t;
}
function runTape(tape,shape,mode){
 const m=new Map;
 let used=0,bytes=0,peak=0,peakCharged=0,misses=0,reloads=0;
 const row=mode==="tracked-keyed"?16:mode==="tracked-offset"?8:40;
 const read=new Set;
 for(const k of tape){
  const old=m.get(k);
  if(old){m.delete(k);m.set(k,old);continue}
  const f=fixture(shape,k),live=f.wire+f.n*row;
  const charge=mode==="legacy"?f.wire:live;
  if(read.has(k))reloads++;read.add(k);
  bytes+=f.wire;misses++;m.set(k,{charge,live});used+=charge;
  while(used>cap&&m.size>1){
    const x=m.keys().next().value;used-=m.get(x).charge;m.delete(x);
  }
  const liveNow=[...m.values()].reduce((a,b)=>a+b.live,0);
  peak=Math.max(peak,liveNow);peakCharged=Math.max(peakCharged,used);
  if(used>cap&&m.size!==1)throw Error("invalid resident modeled cap");
 }
 return [misses,reloads,bytes,peak,peakCharged];
}
function run(){
 let csv="fixture,tape,mode,misses,reloads,file_bytes,peak_live_bytes,peak_charge_bytes\n";
 for(const shape of ["raw","tables","many-small","heterogeneous"]){
  for(const t of ["sequential","hot-scan","shape-shift","bursty","warmfit"]){
   const tape=trace(t,1490);
   for(const m of ["legacy","tracked-full","tracked-keyed","tracked-offset"]){
    csv+=[shape,t,m,...runTape(tape,shape,m)].join(",")+"\n";
   }
  }
 }
 return csv;
}
if(typeof process!=="undefined"&&typeof console!=="undefined")console.log(run().trimEnd());


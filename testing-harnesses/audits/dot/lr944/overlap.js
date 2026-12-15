console.log(JSON.stringify((()=>{
const ks=16*1024,size={head:ks,far:ks,little:2*ks};
const out=[];
for(const rtt of [1,10,30])for(const windows of [1,4])for(const lead of [0,2,10,30])for(const mode of [0,1,2]) {
 const times=[];
 for(const correct of [false,true]){
  const ready={}, slots=Array(windows).fill(-lead);
  let gets=0,bytes=0;
  function fetch(k,t){
   if(ready[k]!==undefined)return Math.max(t,ready[k]);
   let i=slots.indexOf(Math.min(...slots));
   const done=Math.max(t,slots[i])+rtt+size[k]/(50*1024);
   slots[i]=ready[k]=done; gets++;bytes+=size[k];return done;
  }
  if(mode)fetch("far",-lead);
  if(mode===1)fetch("little",-lead);
  const wait=correct?fetch("far",fetch("little",0)):fetch("head",0);
  times.push({wait,gets,bytes});
 }
 for(const p of [0,.25,.5,.75,1]){
  const [a,b]=times;
  out.push({rtt,windows,lead,mode,p,ms:(1-p)*a.wait+p*b.wait,bytes:(1-p)*a.bytes+p*b.bytes,gets:(1-p)*a.gets+p*b.gets,incorrect_ms:a.wait,correct_ms:b.wait});
 }
}
return out;
})(),null,2))

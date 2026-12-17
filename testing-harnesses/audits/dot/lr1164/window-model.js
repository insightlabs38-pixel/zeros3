"use strict";
function scenario(n,width,badMask,mode){
 const map=i=>({ix:i,s:"s"+i,d:badMask>>i&1?"":"d"+i,e:badMask>>i&1?"unmapped":null});
 function run(bounded){
  let maps=0;
  const get=i=>{maps++;return map(i)};
  const full=bounded?null:Array.from({length:n},(_,i)=>get(i));
  let saved=[],pos=0,events=[],calls=0,peak=0;
  function send(window){
    events.push(["send",window.map(x=>x.ix)]);
    calls++;
    if(mode===1 && calls===1 || mode===2 && calls===2)return ["unsupported",0];
    if(mode===3 && calls%2===1)return ["unknown",0];
    if(mode===4 && calls%3===1)return ["ok",0];
    if(mode===5 && window.length>1)return ["ok",Math.max(1,window.length>>1)];
    return ["ok",window.length];
  }
  const mk=()=>{
   if(bounded){
    while(saved.length<width&&pos+saved.length<n&&(saved.length===0||saved.at(-1).d)){
      saved.push(get(pos+saved.length));
    }
    peak=Math.max(peak,saved.length);
    return saved[0];
   }
   return full[pos];
  };
  let residual=n;
  const step=k=>{pos+=k;if(bounded)saved=saved.slice(k)};
  while(pos<n){
    const head=mk();
    if(!head.d){events.push(["fail",pos,head.s,head.d,head.e]);step(1);continue}
    const material=bounded?saved:full.slice(pos,pos+width);
    const k0=material.findIndex(x=>!x.d);
    const window=k0<0?material:material.slice(0,k0);
    const [kind,k]=send(window);
    if(kind==="unsupported"){residual=pos;break}
    if(kind==="unknown"||k===0){
      for(const x of window)events.push(["fail",x.ix,x.s,x.d,kind==="unknown"?"unknown":"none"]);
      step(window.length);continue;
    }
    for(const x of window.slice(0,k))events.push(["ok",x.ix,x.s,x.d]);
    step(k);
  }
  return {residual,events,maps,peak};
 }
 const a=run(false),b=run(true);
 if(a.residual!==b.residual||JSON.stringify(a.events)!==JSON.stringify(b.events)||b.maps>a.maps||b.peak>width)throw Error(JSON.stringify({n,width,badMask,mode,a,b}));
 return b.maps;
}
let cases=0,mappedSaved=0;
for(let n=0;n<=9;n++)for(let w=1;w<=8;w++)for(let mask=0;mask<1<<n;mask++)for(let m=0;m<6;m++){
 cases++; mappedSaved+=n-scenario(n,w,mask,m);
}
console.log(JSON.stringify({schema:"lr1164/bounded-map-window-v1",cases,mappedSaved,largeInitialRefusal:{stockMapped:1000000,windowMapped:64,stockSliceBytes64Bit:48000000}},null,2));

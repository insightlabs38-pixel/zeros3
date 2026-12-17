"use strict";
function verify(n,width) {
 const cap=Math.min(n,width);
 const full=new Array(n), ring=new Array(cap);
 function launch(j,issued) {
  if(ring[j%cap]!==undefined) throw Error("live slot reused");
  const step={j,issued}; full[j]=step; ring[j%cap]=step;
 }
 for(let j=0;j<cap;j++) launch(j,0);
 let count=0,witness=0, fallback=0;
 for(let k=0;k<n;k++){
  const slot=k%cap;
  if(ring[slot]!==full[k] || ring[slot].j!==k)throw Error("step differs");
  const f=k+width-1<n?full[k+width-1]:undefined;
  const g=width-1<n-k?ring[slot===0?cap-1:slot-1]:undefined;
  if(f!==g)throw Error("witness differs");
  if(k>ring[slot].issued){if(f?.issued>=k)witness++;else fallback++;}
  count++;
  full[k]=ring[slot]=undefined;
  if(width<n-k)launch(k+width,k+1);
 }
 if(ring.some(x=>x!==undefined))throw Error("slot remains live");
 return {count,witness,fallback};
}
let sets=0,count=0,witness=0,fallback=0;
for(let n=0;n<=128;n++)for(let w=1;w<=145;w++){
 const v=verify(n,w);sets++;count+=v.count;witness+=v.witness;fallback+=v.fallback;
}
console.log(JSON.stringify({schema:"lr1162/restore-window-identity-v1",sets,count,witness,fallback},null,2));

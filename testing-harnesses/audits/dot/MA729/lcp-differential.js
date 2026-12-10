(()=>{
let s=7292;
const rng=(n)=>{s=(Math.imul(s,1664525)+1013904223)>>>0;return (s>>>8)%n};
const cmp=(a,b,at=0)=>{for(;at<Math.min(a.length,b.length);at++)if(a[at]!==b[at])return [Math.sign(a[at]-b[at]),at];return [Math.sign(a.length-b.length),at]};
let checked=0,reused=0,max=0;
const alphabet=[0,1,127,128,254,255];
for(let j=0;j<5500;j++){
 const head=Array.from({length:rng(115)},()=>alphabet[rng(6)]);
 const newKey=()=>[...head.slice(0,rng(8)===1?rng(head.length+1):head.length),...Array.from({length:rng(14)},()=>alphabet[rng(6)])];
 const rows=Array.from({length:1+rng(63)},newKey).sort((a,b)=>cmp(a,b)[0]);
 for(let q=0;q<8;q++){
  const probe=q<2?rows[rng(rows.length)]:newKey();
  let left=0,right=rows.length,lc=0,rc=0;
  while(left<right){
   const mid=(left+right)>>1,skip=Math.min(lc,rc);
   const [sg,lcp]=cmp(rows[mid],probe,skip),[sg0,lcp0]=cmp(rows[mid],probe);
   if(sg!==sg0||lcp!==lcp0||skip>lcp0)throw Error("invalid lower bound");
   reused+=skip;max=Math.max(max,skip);
   if(sg<=0){left=mid+1;lc=lcp}else{right=mid;rc=lcp}
  }
  const firstGreater=rows.findIndex(k=>cmp(k,probe)[0]>0);
  if(left!==(firstGreater===-1?rows.length:firstGreater))throw Error("incorrect upper bound");
  checked++;
 }
}
return {checked,reused,max};})()

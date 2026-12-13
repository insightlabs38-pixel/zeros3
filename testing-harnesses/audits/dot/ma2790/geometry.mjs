const result=(() => {
function stock(a,o){
 let l=0,r=a.length,n=0;
 while(l<r){n++;const m=(l+r)>>>1;if(a[m]>o)r=m;else l=m+1}
 return [l-1,n]
}
function evalTx(lens,off,n){
 let a=[],size=0;for(const len of lens){a.push(size);size+=len}
 let i=-1,paths=[],fast=[],sc=0,fc=0,nx=n,ox=off;
 const stride=lens[0]>0&&lens.every((s,i)=>i===lens.length-1?s>0&&s<=lens[0]:s===lens[0])?lens[0]:0;
 while(n>0&&off<size){const [j,c]=stock(a,off);sc+=c;const hi=Math.min(lens[j],off-a[j]+n);const used=hi-off+a[j];paths.push([j,off-a[j],used]);off+=used;n-=used}
 if(nx>0&&ox<size){
  if(stride){i=Math.floor(ox/stride)}
  else {const x=stock(a,ox);i=x[0];fc+=x[1]}
  while(nx>0&&ox<size){
   const at=stride?i*stride:a[i];
   const used=Math.min(lens[i]-(ox-at),nx);
   fast.push([i,ox-at,used]);ox+=used;nx-=used;
   while(i+1<lens.length&&(stride?(i+1)*stride:a[i+1])<=ox) {i++;fc++}
  }
 }
 if(JSON.stringify(paths)!==JSON.stringify(fast)||n!==nx)throw Error(JSON.stringify({lens,off,n,paths,fast}))
 return [paths.length,sc,fc]
}
let state=0x279004;
const roll=m=>{state^=state<<13;state^=state>>>17;state^=state<<5;return (state>>>0)%m};
let cases=0,metrics={};
for(const n of [0,1,2,8,128,256,2048]){
 for(const type of ["power2","nonpower2","partialtail","irregular","zero-control"]){
  let z=[0,0,0];
  for(let pair=0;pair<200;pair++){
   const len=Array.from({length:n},(_,i)=>{
    if(type==="power2")return 64;
    if(type==="nonpower2")return 63;
    if(type==="partialtail")return i===n-1?1+roll(64):64;
    if(type==="zero-control")return roll(7)===0?0:1+roll(120);
    return 1+roll(128)
   })
   const sum=len.reduce((a,b)=>a+b,0);
   for(let j=0;j<16;j++){
     const at=roll(sum+256), width=j%8===0?sum:roll(Math.max(1,sum/2|0));
     const ret=evalTx(len,at,width);z=z.map((v,k)=>v+ret[k]);cases++
   }
  }
  metrics[n+"/"+type]=z
 }
}
return {cases,metrics};
})();
process.stdout.write(JSON.stringify(result,null,2)+"\n");

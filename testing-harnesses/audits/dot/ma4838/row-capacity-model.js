// Nominal Go 1.27 growth, without allocator size-class rounding or object data.
function approx(n, declared=n, reserve=false) {
 const row=88;
 let capacity=0, minted=0, copy=0, expansions=0;
 for(let i=0;i<n;i++){
  if(reserve&&i===1024&&declared>=4096&&declared<=32768){
   capacity=declared;minted+=capacity*row;copy+=i*row;expansions++;
  }
  if(i>=capacity){
   let next=capacity;
   if(i+1>2*next)next=i+1;
   else if(next<256)next*=2;
   else while(next<i+1)next+=Math.floor((next+768)/4);
   capacity=next;minted+=capacity*row;copy+=i*row;expansions++;
  }
 }
 return {minted,copy,expansions,retained:capacity*row};
}
const out=[];
for(const [real,count] of [[64,64],[1024,24000],[1025,24000],[4095,4095],[4096,4096],[24000,24000],[24000,24001],[32768,32768],[32769,32769],[24000,4000000]]){
 const a=approx(real,count),b=approx(real,count,true);out.push({verifiedRows:real,declaredRows:count,a,b,saving:a.minted-b.minted})
}
console.log(JSON.stringify(out,null,2));

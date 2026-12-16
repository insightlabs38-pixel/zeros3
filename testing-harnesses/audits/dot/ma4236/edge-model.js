// Hosted differential of sparse coordinates vs the dense lower bound.
let state=0x6d2b79f5;
function next(n){state^=state<<13;state^=state>>>17;state^=state<<5;return(state>>>0)%n;}
const stride=128;let cases=0,queries=0,maxScanned=0,widened=0;
function lower(ends,n){let i=0,j=ends.length;while(i<j){let m=(i+j)>>>1;if(ends[m]<n)i=m+1;else j=m;}return i;}
function replay(n,pattern){
 let ends=[],prefix=[],len=[],total=0;
 for(let i=0;i<n;i++){
   const alive=pattern===0||pattern===1&&i%2===0||pattern===2&&i<n/2||pattern===3&&next(4)===0;
   const size=i%7===0?0:next(513);
   if(!alive)continue;
   total+=size;len.push(size);ends.push(total);
   if(len.length%stride===0)prefix.push(total);
 }
 if(!total)return;
 const points=[0,total-1,...prefix.flatMap(x=>[x-1,x]).filter(x=>x>=0&&x<total)];
 for(let k=0;k<128;k++)points.push(next(total));
 if(len.length%stride) widened++;
 for(const at of points){
   const block=lower(prefix,at+1);
   let j=block*stride,pos=block?prefix[block-1]:0,i=j;
   while(i<Math.min(j+stride,len.length)){pos+=len[i];if(pos>at)break;i++;}
   if(i!==lower(ends,at+1))throw Error(JSON.stringify({n,pattern,at,i}));
   maxScanned=Math.max(maxScanned,i-j+1);queries++;
 }
 cases++;
}
for(const n of [1,2,7,127,128,129,255,256,257,511,513,2048,16384,65535,65536])
 for(let p=0;p<5;p++)for(let round=0;round<8;round++)replay(n,p);
console.log(JSON.stringify({cases,queries,maxScanned,casesWithPartialTrailingBlock:widened}));

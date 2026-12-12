// LR614/MA1912 functional control: exact uint64 roll and disjoint windows.
const U=x=>BigInt.asUintN(64,x);
const P=0x9e3779b97f4a7c15n;
let pow=1n;for(let i=0;i<15;i++)pow=U(pow*P);
const p16=U(pow*P);
const out=Array.from({length:256},(_,i)=>U((BigInt(i)+1n)*p16-1n));
function first(x,i){let h=0n;for(let j=0;j<16;j++)h=U(h*P+BigInt(x[i+j])+1n);return h}
function old(h,a,b){return U((h-(BigInt(a)+1n)*pow)*P+BigInt(b)+1n)}
function factored(h,a,b){return U(h*P+(BigInt(b)-out[a]))}
function mix(h){h^=h>>30n;h=U(h*0xbf58476d1ce4e5b9n);h^=h>>27n;h=U(h*0x94d049bb133111ebn);return h^(h>>31n)}
function values(a,start,end,step){
 if(start>=end)return [];
 let h=first(a,start);const out=[mix(h)];
 for(let i=start+1;i<end;i++){h=step(h,a[i-1],a[i+15]);out.push(mix(h))}
 return out;
}
const cmp=(a,b)=>a<b?-1:a>b?1:0;
const best=(a,k)=>Array.from(new Set(a)).sort(cmp).slice(0,k);
let rng=0x79cc0de,checks=0,windows=0;
const rnd=()=>{rng^=rng<<13;rng^=rng>>>17;rng^=rng<<5;return rng>>>0};
for(let f=0;f<600;f++){
 const len=f<80?f:rnd()%900;
 const flavor=rnd()%4;
 const input=Uint8Array.from({length:len},(_,i)=>flavor===0?0:flavor===1?i%7:(rnd()&255));
 const n=Math.max(0,len-15),whole=values(input,0,n,old);
 for(const lanes of [1,2,4,7]){
  const parts=[];
  for(let i=lanes-1;i>=0;i--)parts.push(...values(input,Math.floor(i*n/lanes),Math.floor((i+1)*n/lanes),factored));
  if(parts.length!==n)throw Error("window lost");
  const a=parts.slice().sort(cmp),b=whole.slice().sort(cmp);
  if(a.some((h,i)=>h!==b[i]))throw Error("hash changed");
  for(const k of [1,4,16,64]){
   const x=best(parts,k),y=best(whole,k);
   if(x.length!==y.length||x.some((h,i)=>h!==y[i]))throw Error("rank changed");
   checks++;
  }
  windows+=n;
 }
}
console.log(JSON.stringify({checks,windows,p16:p16.toString(16)}));


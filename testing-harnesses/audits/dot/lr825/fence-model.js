const rng=(seed)=>()=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return seed>>>0;};
const hex=x=>x.toString(16).padStart(8,"0");
const word=(x,k,n)=>parseInt(x.slice(k,k+n),16);
const add=(a,p)=>a[p>>>5]|=(1<<(p&31));
const get=(a,p)=>(a[p>>>5]&(1<<(p&31)))!==0;
function model(n,skew,salt) {
 const src=rng(salt), noise=rng(salt^9473), queries=rng(salt^10213), members=new Set();
 const draw=(r)=>hex((r() & (skew?0x00ffffff:0xffffffff))>>>0)+Array.from({length:7},()=>hex(r())).join("");
 for(let i=0;i<n;i++)members.add(draw(src));
 const keys=[...members].sort();
 const head=new Uint32Array(2048), mid=new Uint32Array(2048);
 const fence=new Uint32Array(257), wide=new Uint32Array(65537), medium=new Uint32Array(4097);
 let j=0,k=0;
 for(const x of keys){
  const p=word(x,0,4);
  add(head,p);add(mid,word(x,24,4));
  while(j<=p>>>8)fence[j++]=k;
  k++;
 }
 while(j<=256)fence[j++]=keys.length;
 j=0;k=0;
 for(const x of keys){const p=word(x,0,4);while(j<=p)wide[j++]=k;k++;}
 while(j<=65536)wide[j++]=keys.length;
 j=0;k=0;
 for(const x of keys){const p=word(x,0,3);while(j<=p)medium[j++]=k;k++;}
 while(j<=4096)medium[j++]=keys.length;
 const search=(x,b,p,stats)=>{
   let lo=b[p],hi=b[p+1];
   while(lo<hi){stats.compares++;const m=(lo+hi)>>>1;const z=keys[m]; if(z===x)return true; if(z<x)lo=m+1;else hi=m;}
   return false;
 };
 const results=[];
 for(const want of [0,25,75,100]){
  const acc=Array.from({length:5},()=>({tests:0,skips:0,compares:0}));
  let exactHits=0;
  for(let q=0;q<16000;q++){
   const x=queries()%100<want?keys[queries()%keys.length]:draw(noise);
   const ok=members.has(x), p=word(x,0,4);
   exactHits+=Number(ok);
   for(let a=0;a<5;a++){
    const c=acc[a];
    let valid;
    if(a===1||a===2){
     c.tests++;
     const present=a===1?get(head,p):get(mid,word(x,24,4));
     if(!present){c.skips++;valid=false;}
    }
    if(valid===undefined) valid=a===4?search(x,medium,p>>>4,c):a===3?search(x,wide,p,c):search(x,fence,p>>>8,c);
    if(valid!==ok)throw Error("not exact "+a+" "+q);
   }
  }
  results.push({n,skew,salt,pct:want,exactHits,acc});
 }
 return results;
}
const results=[];
for(const n of [4096,8192,65536,262144])for(const skew of [false,true])for(const salt of [2935,8749])results.push(...model(n,skew,salt));
console.log(JSON.stringify(results));

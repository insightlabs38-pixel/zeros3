// Ring indexing oracle. This tests retained bytes, not crypto or a storage system.
let seed=819945;
const rnd=()=>{seed=(Math.imul(1664525,seed)+1013904223)>>>0;return seed};
const capacities=[0,1,2,3,7,8,15,16,17,31,32,33,63,64,65,127,250];
let writes=0,queries=0,wraps=0;
for (const cap of capacities){
 const ring=new Uint8Array(cap);
 let cursor=0,n=0,linear=[];
 for(let j=0;j<2700;j++){
  const p=Array.from({length:(rnd()>>>23)%((cap+1)*2)},()=>rnd()>>>24);
  linear=cap?[...linear,...p].slice(-cap):[];
  if(cap){
   if(p.length>=cap){ring.set(p.slice(-cap));cursor=0;n=cap;}
   else{
    const front=Math.min(cap-cursor,p.length);
    ring.set(p.slice(0,front),cursor);
    ring.set(p.slice(front),0);
    cursor=(cursor+p.length)%cap;n=Math.min(cap,n+p.length);
   }
  }
  writes++;
  for(const len of [0,1,Math.floor(cap/2),cap,cap+1,(rnd()>>>19)%(cap+3)]){
   let got=[];
   if(len>0&&len<=n){
    const start=(cursor-len+cap)%cap;
    if(start+len>cap)wraps++;
    got=Array.from({length:len},(_,i)=>ring[(start+i)%cap]);
   }
   const want=len>0&&len<=linear.length?linear.slice(-len):[];
   if(got.length!==want.length||got.some((x,i)=>x!==want[i]))throw Error("ring output mismatch");
   queries++;
  }
 }
}
console.log(JSON.stringify({capacities,writes,queries,wraps},null,2));

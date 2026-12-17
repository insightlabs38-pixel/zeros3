// Two deliberately limited geometries: scratch read count, verified page waves.
const assert=(v,m)=>{if(!v)throw Error(m);};
const page=65537, old=262144;
const shapes={
  tiny:Array(96).fill(12<<10),
  mixed:[...Array(88).fill(12<<10),...Array(8).fill(4<<20)],
  singleWide:[6288196],
  boundary:[0,1,65536,65537,65538,262144,262145]
};
function readModel(sizes,strategy){
 let syscall=0,alloc=0,cap=0;
 for(const n of sizes) {
  const want=strategy==="fixed64"?page:strategy==="fixed256"?old:n>page?old:page;
  if(want>cap){cap=want;alloc+=cap;}
  const bound=(256<<20)+15;
  syscall+=Math.ceil(Math.min(n,bound)/cap)+(n<bound?1:0);
 }
 return {syscall,alloc,cap};
}
function waves(times,fails,window){
 let time=0,issued=0;
 for(let i=0;i<times.length;i+=window){
   const end=Math.min(i+window,times.length);
   issued+=end-i;time+=Math.max(...times.slice(i,end));
   for(let j=i;j<end;j++)if(fails&(1<<j))return {failed:j,time,issued};
 }
 return {failed:-1,time,issued};
}
let cases=0,worstWaste=0;
for(let n=1;n<=8;n++)for(let mask=0;mask<(1<<n);mask++)for(let w=1;w<=4;w++){
 const t=Array.from({length:n},(_,i)=>i%3===1?180:25);
 const a=waves(t,mask,1),b=waves(t,mask,w);
 assert(a.failed===b.failed,"ordered error differs");
 assert(b.issued>=a.issued&&b.issued-a.issued<w,"unbounded extra issue");
 worstWaste=Math.max(worstWaste,b.issued-a.issued);cases++;
}
const sizes=Object.fromEntries(Object.entries(shapes).map(([id,arr])=>[id,
 Object.fromEntries(["fixed64","fixed256","adaptive"].map(s=>[s,readModel(arr,s)]))]));
const sample=Array(8).fill(25);
console.log(JSON.stringify({sizes,pageWaves:{cases,worstWaste,allWarm8:{one:waves(sample,0,1),four:waves(sample,0,4)},firstRefusal:{one:waves(sample,1,1),four:waves(sample,1,4)}}},null,2));

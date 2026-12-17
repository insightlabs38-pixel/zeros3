// No data bytes or latency model: count page decode opportunities only.
const build=(prefix,n)=>Array.from({length:n},(_,i)=>prefix+":"+i);
const shapes={
  identical:Array.from({length:16},()=>build("same",32)),
  mixed:Array.from({length:16},(_,i)=>[...build("same",25),...build("private"+i,7)]),
  disjoint:Array.from({length:16},(_,i)=>build("private"+i,32)),
  late:[...Array.from({length:6},(_,i)=>build("private"+i,32)),...Array.from({length:10},()=>build("same",32))],
};
function scan(layout,mode,bytesEach=8192,byteCap=1<<20,seenCap=128){
 const seen=new Set(),memo=new Set();let verified=0,decode=0,hit=0,high=0;
 for(const snap of layout){
  const within=new Set();
  for(const p of snap){
   if(within.has(p))throw Error("bad test geometry");
   within.add(p);verified++;
   if(memo.has(p)){hit++;continue;}
   decode++;
   if(mode==="allFirst"||(mode==="second" && seen.has(p))){
    if((memo.size+1)*bytesEach<=byteCap)memo.add(p);
   } else if(mode==="second" && seen.size<seenCap){seen.add(p);}
   high=Math.max(high,memo.size*bytesEach);
  }
 }
 if(decode+hit!==verified)throw Error("missed verification");
 return {verified,decode,hit,nominalRetained:high};
}
const cases=Object.fromEntries(Object.entries(shapes).map(([n,s])=>[n,
 Object.fromEntries(["stock","allFirst","second"].map(m=>[m,scan(s,m)]))]));
console.log(JSON.stringify(cases,null,2));

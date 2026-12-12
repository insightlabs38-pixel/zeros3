
function splitmix(seed) {
  let x = seed | 0;
  return () => { x += 0x9e3779b9; let z = x; z = Math.imul(z ^ (z >>> 16),0x21f0aaad); z=Math.imul(z ^ (z >>> 15),0x735a2d97); return (z ^ (z >>> 15)) >>> 0; };
}
function run(reps=800) {
 for (const n of [24,36,44,56]) {
  const sums = new Map();
  for (let rep=0;rep<reps;rep++) {
   const rand=splitmix((rep+1)*0x12345);
   const keys=Array.from({length:n},()=>{const a=rand()%16,b=rand()%15;return [a,b+(b>=a)];});
   for (const pressure of [0,4,8]) {
    const order=[...Array(16).keys()].map(i=>[rand(),i]).sort((a,b)=>a[0]-b[0]).map(x=>x[1]);
    const caps=Array(16).fill(3); for(const i of order.slice(0,pressure))caps[i]=1;
    for(const policy of ["one","two","flat"]) {
     const lists=Array.from({length: policy==="flat"?1:16},()=>[]);
     let hits=0;
     for (let wave=0;wave<6;wave++) {
       for(let i=0;i<n;i++){
        const [a,b]=keys[i];
        const choices=policy==="flat"?[0]:policy==="one"?[a]:[a,b];
        const hit=choices.find(j=>lists[j].includes(i));
        if(hit!==undefined){
         if(wave>0)hits++;
         lists[hit].splice(lists[hit].indexOf(i),1);
         lists[hit].push(i);
         continue;
        }
        const cap=j=>policy==="flat"?caps.reduce((x,y)=>x+y):caps[j];
        let pick=choices[0];
        for(const j of choices){if(cap(j)-lists[j].length>cap(pick)-lists[pick].length)pick=j;}
        if(lists[pick].length===cap(pick))lists[pick].shift();
        lists[pick].push(i);
       }
     }
     const k=pressure+" "+policy;
     sums.set(k,(sums.get(k)||0)+hits/(5*n));
    }
   }
  }
  for(const [k,v] of sums)console.log(n+" "+k+" "+(v/reps).toFixed(3));
 }
}
run();

// The raw-carry batch count must not grow after verified-copy filtering.
function count(a, target, min) {
  let n=0, rem=0;
  for (const x of a) {
    rem+=x;
    if (rem>=target) { ++n; rem=0; }
  }
  return n+Number(rem>0 && (n===0 || rem>=min));
}
let checks=0;
for (let n=0;n<=7;n++) for(let id=0;id<3**n;id++){
  let k=id;
  const a=Array.from({length:n},()=>{const x=k%3+1;k=Math.trunc(k/3);return x});
  for(let mask=0;mask<2**n;mask++){
    const sub=a.filter((_,i)=>mask&(1<<i));
    for(let target=1;target<=8;target++)for(let min=1;min<=target;min++){
      if(count(sub,target,min)>count(a,target,min))throw Error(JSON.stringify({a,sub,target,min}));
      ++checks;
    }
  }
}
console.log(JSON.stringify({checks,weights:[1,2,3],maxRecords:7,targetRange:[1,8]}));

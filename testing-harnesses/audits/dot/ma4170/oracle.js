// Compare geometry only; no pack I/O, hash checks, PRNG or performance measurement.
let vectors=0,draws=0;
function planned(lengths,selected) {
  const points=selected.map((at,i)=>({at,i})).sort((a,b)=>a.at-b.at),out=[];
  let pos=0,j=0;
  for(let i=0;i<lengths.length;i++){
    pos+=lengths[i];
    while(j<points.length&&points[j].at<pos){out[points[j].i]=i;j++;}
  }
  if(j!==points.length)throw Error("unassigned coordinate");
  return out;
}
function baseline(lengths,at) {
  const ends=[];let pos=0;
  for(const n of lengths)ends.push(pos+=n);
  return at.map(a=>{
    let lo=0,hi=ends.length;
    while(lo<hi){
      const m=(lo+hi)>>1;
      if(ends[m]<a+1)lo=m+1; else hi=m;
    }
    return lo;
  });
}
function check(lengths,at) {
  const x=baseline(lengths,at),y=planned(lengths,at);
  if(x.some((v,i)=>v!==y[i]))throw Error(JSON.stringify({lengths,at,x,y}));
  vectors++;draws+=at.length;
}
for(let n=1;n<=7;n++)for(let i=1;i<4**n;i++){
  const lengths=Array.from({length:n},(_,j)=>Math.floor(i/4**j)%4);
  const total=lengths.reduce((a,b)=>a+b,0);
  for(let a=0;a<total;a++)for(let b=0;b<total;b++){
    check(lengths,[a,b,b,a,(a*7+b*3)%total]);
  }
  check(lengths,Array.from({length:total},(_,j)=>total-1-j));
}
console.log(JSON.stringify({vectors,draws}));

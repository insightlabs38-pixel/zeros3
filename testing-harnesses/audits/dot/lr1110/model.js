// The current ZSPAR1 records SHA-256 by 1 MiB data member.
// Smaller proof granularities are counterfactual, not new wire designs.
const MiB=1024*1024, peers=8, hash=32;
const merge=(ranges)=>{
 let out=[];
 for(const [lo,hi] of ranges.slice().sort((a,b)=>a[0]-b[0])){
  const last=out.at(-1);
  if(last&&lo<=last[1])last[1]=Math.max(last[1],hi);
  else out.push([lo,hi]);
 }
 return out;
};
const footprint=(ranges,unit)=>{
 const envelopes=merge(ranges.map(([lo,hi])=>[Math.floor(lo/unit)*unit,Math.min(Math.ceil(hi/unit)*unit,MiB)]));
 return {helperBytes:peers*envelopes.reduce((n,[lo,hi])=>n+hi-lo,0),callsIfEachRunFetched:peers*envelopes.length,
  proofBytesPerFullDataStripe:peers*MiB/unit*hash};
};
const cases={
 lone:[[14000,18096]],
 overlap:[[33000,38000],[34000,49000],[63000,77000]],
 scatter16:Array.from({length:16},(_,i)=>[i*65536+127,i*65536+4223]),
 cluster16:Array.from({length:16},(_,i)=>[300000+i*4096,300000+(i+1)*4096]),
 nearWhole:[[16384,MiB-16384]]
};
const rows=Object.entries(cases).map(([name,ranges])=>({
 name, logical:merge(ranges).reduce((s,[a,b])=>s+b-a,0),
 candidates:[MiB,65536,16384,4096].map(unit=>({unit,...footprint(ranges,unit)}))
}));
console.log(JSON.stringify({hypotheses:{peers,MiB,hash,scope:"one missing member, parity counted as one helper"},rows},null,2));

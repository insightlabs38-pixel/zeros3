const scenario = function() {
  const multiplicity = ["uniform", "pairs", "short-dup-bursts", "one-hot-overflow"];
  const sizes = [32768, 262144, 1048576, 4194304];
  const layouts = [4,8,16,32];
  function mix(x) {
    x=(x ^ x>>>16)>>>0; x=Math.imul(x,0x21f0aaad)>>>0; x=(x^x>>>15)>>>0; x=Math.imul(x,0x735a2d97)>>>0; return (x^x>>>15)>>>0;
  }
  const rows=[];
  for (const n of sizes) for (const workload of multiplicity) {
    const nb=Math.min(32-Math.clz32(Math.floor(n/8)),28);
    const buckets=1<<nb;
    const counts=new Uint32Array(buckets);
    for (let k=0;k<n;k++) {
      let key=k;
      if (workload==="pairs") key=k>>>1;
      if (workload==="short-dup-bursts") key=k%16<8 ? k-(k%16) : k;
      if (workload==="one-hot-overflow" && k<384) key=42;
      counts[mix(key+860231) >>> (32-nb)]++;
    }
    const offsets=new Uint32Array(buckets+1);
    for(let b=0;b<buckets;b++) offsets[b+1]=offsets[b]+counts[b];
    if(offsets[buckets]!==n)throw Error("bad counts");
    const models=[];
    for(const w of layouts) {
      const words=Math.ceil(buckets/w);
      const deltas=new Uint8Array(words*w),base=new Uint32Array(words);
      let over=0,sup=0;
      for(let g=0;g<words;g++){
        base[g]=offsets[g*w];
        const end=offsets[Math.min((g+1)*w,buckets)]-base[g];
        if (end>255) over++;
        if (end>sup) sup=end;
        if (end<=255) for(let i=0;i<w&&g*w+i<buckets;i++) deltas[g*w+i]=offsets[g*w+i+1]-base[g];
      }
      let exact=0;
      for(let b=0;b<buckets;b++){
        let g=Math.floor(b/w);
        let lo,hi;
        if(over) {lo=offsets[b];hi=offsets[b+1];}
        else {
          lo=base[g]+(b%w===0?0:deltas[b-1]);
          hi=base[g]+deltas[b];
        }
        if(lo!==offsets[b] || hi!==offsets[b+1])throw Error("nonexact span");
        exact++;
      }
      const dense=offsets.byteLength;
      const encoded=base.byteLength+deltas.byteLength;
      models.push({w,groups:words,over,maxWindow:sup,boundariesChecked:exact,bytes:over?dense:encoded,
          dense: dense, residentWithFingerprint:2*n+(over?dense:encoded)});
    }
    rows.push({n,nb,buckets,workload,models});
  }
  return {rows};
};
console.log(JSON.stringify(scenario(),null,2));

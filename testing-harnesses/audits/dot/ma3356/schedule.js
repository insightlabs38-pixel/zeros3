/* Simulate speculative acquisition work under observed shared-cache races.
   Unit time per completed payload read; no latency or throughput inference. */
function ma3356(){
  const cap=8;
  const result={cases:0,fewer:0,equal:0,more:0,
    maxExtraAgainstStock:0,maxExtraDuplicateReads:0,maxReadReduction:0,
    maxDuplicateReductionFromRecheck:0,firstMaximum:null};
  function policy(present,mode) {
    let tick=0, duplicates=0, reads=0;
    const fetch=i=>{if(present[i]<=tick)duplicates++;reads++;tick++;};
    if(mode===0){
      // Check cache state just before each ordinary speculative acquisition.
      for(let i=0;i<present.length&&reads<cap;i++)if(present[i]>tick)fetch(i);
    } else {
      const picked=[];
      for(let i=0;i<present.length&&picked.length<cap;i++)if(present[i]>0)picked.push(i);
      if(picked.length<2)return {reads,duplicates};
      for(const i of picked){
        if(mode===2&&present[i]<=tick)continue;
        fetch(i);
      }
    }
    return {reads,duplicates};
  }
  for(const n of [1,2,4,8,9,16,26]){
    for(let start=0;start<8;start++){
      for(const stride of [0,1,2,3,5,8]){
        for(let mask=0;mask<256;mask++){
          const possible=Array.from({length:n},(_,i)=>((i+start)%8)<3?
            Infinity:1+((start+i*stride)%10));
          const present=possible.map((p,i)=>mask&(1<<(i%8))?0:p);
          const a=policy(present,0),b=policy(present,1),c=policy(present,2);
          if(a.reads>cap||b.reads>cap||c.reads>cap)throw Error("eight-job cap");
          if(a.duplicates!==0||c.duplicates!==0)throw Error("check and read separated in model");
          if(b.reads<a.reads)result.fewer++;
          else if(b.reads>a.reads)result.more++;
          else result.equal++;
          result.maxReadReduction=Math.max(result.maxReadReduction,a.reads-b.reads);
          if(b.reads-a.reads>result.maxExtraAgainstStock){
            result.maxExtraAgainstStock=b.reads-a.reads;
            result.firstMaximum={n,present:present.map(p=>p===Infinity?"never":p),stock:a,eager:b,recheck:c};
          }
          result.maxExtraDuplicateReads=Math.max(result.maxExtraDuplicateReads,b.duplicates-a.duplicates);
          result.maxDuplicateReductionFromRecheck=Math.max(result.maxDuplicateReductionFromRecheck,b.duplicates-c.duplicates);
          result.cases++;
        }
      }
    }
  }
  return result;
}
if(typeof module!=="undefined")console.log(JSON.stringify(ma3356(),null,2));

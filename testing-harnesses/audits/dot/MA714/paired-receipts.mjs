// Node: node paired-receipts.mjs <directory containing the four pinned DF62 receipts>.
export function paired(lines, fields, sequence) {
  const rows=lines.split("\n").map(l=>l.match(/^(inc2?|c[0-9]+) (?:DF62NATIVE |objects=)/)).filter(Boolean);
  const data=lines.split("\n").filter(l=>/^(inc2?|c[0-9]+) (?:DF62NATIVE |objects=)/.test(l));
  if(rows.length!==data.length||!rows.length||data.length%sequence.length) throw Error("malformed blocks");
  const parse=(line,key)=>{
    const m=line.match(new RegExp("(?:^| )"+key+"=([0-9.]+)(ms|s|kB)?(?= |$)"));
    if(!m)throw Error("missing "+key);
    return Number(m[1])*(m[2]==="s"?1000:1);
  };
  const med=xs=>{const x=[...xs].sort((a,b)=>a-b),n=x.length;return (x[(n-1)>>1]+x[n>>1])/2};
  const out=[];
  for(const field of fields)for(const candidate of sequence.slice(1,-1)){
    const ratios=[],drift=[];
    for(let i=0;i<data.length;i+=sequence.length){
      const block=data.slice(i,i+sequence.length);
      if(block.map(x=>x.split(" ")[0]).join()!==sequence.join())throw Error("round order");
      const a=parse(block[0],field),b=parse(block.at(-1),field),v=parse(block[sequence.indexOf(candidate)],field);
      ratios.push({early:v/a,late:v/b,mid:v/((a+b)/2)});
      drift.push(b/a);
    }
    const summary=k=>({median:med(ratios.map(r=>r[k])),min:Math.min(...ratios.map(r=>r[k])),max:Math.max(...ratios.map(r=>r[k]))});
    out.push({field,candidate,n:ratios.length,early:summary("early"),late:summary("late"),mid:summary("mid"),winsBoth:ratios.filter(r=>r.early<1&&r.late<1).length,lossBoth:ratios.filter(r=>r.early>1&&r.late>1).length,aa:[Math.min(...drift),med(drift),Math.max(...drift)]});
  }
  return out;
}
export function report(f) {
  const many=f["native-many-packs.txt"].split("## strace")[0].split("## round 2");
  const heap=f["native-heap-scale.txt"].split("## 1M-record")[0].split("## GOMEMLIMIT=96MiB");
  return {
    reload:paired(f["native-reload.txt"],["cpu_us","wall_us","alloc_B"],["inc","c1","c2","inc2"]),
    manyPacks1:paired(many[0],["cpu_us","wall_us","mallocs"],["inc","c4","c5","inc2"]),
    manyPacks2:paired(many[1],["cpu_us","wall_us","mallocs"],["inc","c5","c6","inc2"]),
    heapOff:paired(heap[0],["cpu_us","wall_us","heap_peak_B","heap_after_gc_B","vmhwm"],["inc","c7","inc2"]),
    heapCapped:paired(heap[1],["cpu_us","wall_us","heap_peak_B","heap_after_gc_B","vmhwm"],["inc","c7","inc2"]),
    application:paired(f["put-integration.txt"],["putCPU","putWall","openCPU","openWall","getCPU","getWall"],["inc","c4","inc2"])
  };
}
if(typeof process!=="undefined"&&process.argv[2]){
  const {readFileSync}=await import("node:fs");
  const names=["native-reload.txt","native-many-packs.txt","native-heap-scale.txt","put-integration.txt"];
  console.log(JSON.stringify(report(Object.fromEntries(names.map(n=>[n,readFileSync(process.argv[2]+"/"+n,"utf8")]))),null,2));
}

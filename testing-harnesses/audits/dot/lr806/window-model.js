// Read-window accounting for exact ordinal metadata reads, not a network model.
// Input is the JSON from index-price.py. This file defines model(groups).
function model(groups) {
  const variants = ["stock","fixed","anchored"];
  const result = {};
  const prefix = (c, encoding, i) => {
    const start = c.total - 64 - c.stock + (encoding === "stock" ? 0 : 8);
    if (encoding === "stock") return [[start + 52*i,52]];
    if (encoding === "fixed") {
      const n = (c.fixed - 8) / c.rows;
      if (!Number.isInteger(n)) throw "fixed width not integral";
      return [[start + n*i,n]];
    }
    const g=Math.floor(i/32), j=i%32, n=Math.min(32,c.rows-g*32);
    const off=start+g*(8+39*32);
    // Read the saved anchor and sizes through this row, then the tuple.
    return [[off,8+3*(j+1)],[off+8+3*n+36*j,36]];
  };
  function queries(n, shape) {
    let s=806>>>0, center=0;
    function rand(){s ^= s<<13; s^=s>>>17; s^=s<<5; return s>>>0;}
    return Array.from({length:4096},(_,i)=>{
      if(shape==="uniform")return rand()%n;
      if(i%16===0)center=rand()%n;
      return Math.min(n-1,Math.max(0,center+(rand()%129)-64));
    });
  }
  for(const group of groups) for(const c of group.cases) for(const shape of ["uniform","clustered"]) {
    const q=queries(c.rows,shape);
    for(const sz of [4096,32768]) for(const cap of [8,64]) for(const enc of variants) {
      const k=[group.group,shape,sz,cap,enc].join("/");
      const t=result[k]??={queries:0,pageRefs:0,pageCrossings:0,misses:0};
      const cache=new Map();
      for(const row of q) {
        const pages = new Set();
        for (const [offset,length] of prefix(c,enc,row)) {
          for(let p=Math.floor(offset/sz);p<=Math.floor((offset+length-1)/sz);p++)pages.add(p);
        }
        t.queries++;t.pageRefs+=pages.size;if(pages.size>1)t.pageCrossings++;
        for(const p of pages) {
          if(cache.has(p))cache.delete(p); else t.misses++;
          cache.set(p,true);
          if(cache.size>cap)cache.delete(cache.keys().next().value);
        }
      }
    }
  }
  return result;
}

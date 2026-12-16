(function(print){
// Fixed block full-object cost model. No remote timing, compression, or service pricing.
let seed=1052;
const rand=(n)=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return (seed>>>0)%n;};
const pages=131072,bytes=4096;
const plans=[1,16,128,1024];
for(const shape of ["scattered","clustered","sequential"]){
 seed=1052;const tx=[],reads=[];
 for(let e=0;e<96;e++){
  const base=rand(pages-1024), w=[], r=[];
  for(let j=0;j<64;j++){
   if(shape==="scattered"){w.push(rand(pages));r.push(rand(pages));}
   if(shape==="clustered"){w.push(base+rand(256));r.push(base+rand(256));}
   if(shape==="sequential"){w.push(base+j);r.push(base+j);}
  }
  tx.push(w);reads.push(r);
 }
 for(const p of plans){
  let changed=0, req=0, misses=0;
  const limit=Math.max(1,8192/p),cache=new Map();
  for(let j=0;j<tx.length;j++){
   const touched=new Set(tx[j].map(x=>Math.floor(x/p)));
   changed+=touched.size;
   for(const g of touched)cache.delete(g);
   const pageGroups=reads[j].map(x=>Math.floor(x/p));
   req+=new Set(pageGroups).size;
   for(const b of pageGroups){
    if(!cache.has(b)){misses++;if(cache.size===limit)cache.delete(cache.keys().next().value);}
    else cache.delete(b);
    cache.set(b,true);
   }
   if(cache.size>limit)throw Error("capacity");
  }
  print({shape,block_bytes:p*bytes, manifest_id_bytes:Math.ceil(pages/p)*24, new_block_bytes:changed*p*bytes, grouped_cold_requests:req, cache_misses:misses,cache_source_bytes:misses*p*bytes});
 }
}
})(x=>console.log(JSON.stringify(x)));

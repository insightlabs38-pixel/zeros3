/* Scope: unique compressed backing bytes live before decode starts.
   Cache simulation only. No latency, GC, RSS, storage or decoder output. */
function lr911(){
 const bytes=32768;
 const frames=Array.from({length:8},(_,i)=>({piece:i>>1,len:1200}));
 function sample(cap,start,ghost){
   const cached=new Map(), borrows=new Set();
   let last=start, avoided=0, copied=0;
   if(start>=0&&!ghost)cached.set(start,bytes);
   for(const {piece,len} of frames){
     if(piece===last){borrows.add(piece);avoided+=len;continue;}
     copied+=len;
     if(cached.has(piece))cached.delete(piece);
     else while(cached.size&&cached.size*bytes+bytes>cap)
       cached.delete(cached.keys().next().value);
     cached.set(piece,bytes);last=piece;
   }
   let extra=0;
   for(const p of borrows)if(p!==last&&!cached.has(p))extra+=bytes;
   if(avoided+copied!==frames.reduce((s,f)=>s+f.len,0))throw Error("unaltered payload accounting");
   return {cap,initialPiece:start,initialOutsideCache:ghost,copiedWithBorrowing:copied,scratchAvoided:avoided,
     additionalRetainedBacking:extra,netAdditionalReachable:extra-avoided};
 }
 return {
  scan:sample(2<<20,-1,false),
  tight:sample(32<<10,-1,false),
  tightTwo:sample(64<<10,-1,false),
  residentStart:sample(2<<20,0,false),
  evictedStart:sample(2<<20,0,true),
 };
}
if(typeof module!=="undefined")console.log(JSON.stringify(lr911(),null,2));

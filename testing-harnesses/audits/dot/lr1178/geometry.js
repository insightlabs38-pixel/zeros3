'use strict';

function seeded(seed) {
 let x = seed >>> 0;
 return () => { x ^= x << 13; x ^= x >>> 17; x ^= x << 5; return x >>> 0; };
}
function data(mode, seed, n) {
 const rand=seeded(seed), out=new Uint8Array(n);
 for (let i=0;i<n;i++) {
   const r=rand();
   if (mode==="uniform") out[i]=r&255;
   else if (mode==="zero-rich") out[i]=(r&31)<28?0:(r>>>8)&255;
   else if (mode==="ff-rich") out[i]=(r&31)<28?255:(r>>>8)&255;
   else out[i]=(i%512<496)?((i%8===0)?0:64+((r>>>8)&63)):(r&255);
 }
 return out;
}
function modified(a,seed) {
 const b=new Uint8Array(a.length+3), off=4099+seed;
 b.set(a.subarray(0,off)); b.set([11,39,151],off); b.set(a.subarray(off),off+3);
 for (const o of [73213,100992,171731]) b[o+seed]=(b[o+seed]+71)&255;
 return b;
}
function boundaries(a,w,gate) {
 const v=new DataView(a.buffer,a.byteOffset,a.byteLength), points=[0];
 const read=(p)=>{
   if(w===1) return a[p];
   if(w===2) return v.getUint16(p);
   if(w===4) return v.getUint32(p);
   return v.getBigUint64(p);
 };
 let boxes=0,skips=0,compared=0;
 for(let start=0;start<a.length;) {
   const pivot=Math.min(start+16384,a.length), limit=Math.min(start+65536,a.length);
   let end=limit;
   if (pivot+w<=limit) {
     let max=read(start), msb=a[start];
     for(let j=start+1;j<=pivot-w;j++){
       const x=read(j); if(x>max){max=x;msb=a[j];}
     }
     scan:for(let i=pivot;i<=limit-w;i+=64){
       const right=Math.min(limit-w+1,i+64);
       boxes++;
       if (gate) {
         let eligible=false;
         for(let p=i;p<right;p++) if(a[p]>=msb){eligible=true;break;}
         if (!eligible){skips++;continue;}
       }
       for(let p=i;p<right;p++){compared++; if(read(p)>=max) {end=p;break scan;}}
     }
   }
   if (end<=start) throw Error("nonprogress");
   points.push(end);start=end;
 }
 return {points,boxes,skips,compared};
}
function exactReuse(a,ap,b,bp) {
 const index=new Map();
 function id(d,l,r){
   let x=2166136261;
   for(let p=l;p<r;p++)x=Math.imul(x^d[p],16777619)>>>0;
   return (r-l)+":"+x;
 }
 for(let i=1;i<ap.length;i++){
   const l=ap[i-1],r=ap[i],k=id(a,l,r);
   if(!index.has(k))index.set(k,[]);
   index.get(k).push(l);
 }
 let n=0;
 for(let i=1;i<bp.length;i++) {
   const l=bp[i-1],r=bp[i],k=id(b,l,r);
   for(const offset of index.get(k)||[]){
     let same=true;
     for(let j=0;j<r-l;j++)if(a[offset+j]!==b[l+j]){same=false;break;}
     if(same){n+=r-l;break;}
   }
 }
 return n;
}
for(const mode of ["uniform","zero-rich","ff-rich","mixed"]){
 const rows=[];
 for(const w of [1,2,4,8]){
   const z={width:w,oldBytes:0,newBytes:0,reused:0,chunks:0,blocks:0,skipped:0,baselineFull:0,gatedFull:0};
   for(let seed=1;seed<=10;seed++){
     const a=data(mode,seed,384<<10),b=modified(a,seed);
     const aa=boundaries(a,w,false), bb=boundaries(b,w,false), g=boundaries(b,w,true);
     if(bb.points.join()!==g.points.join())throw Error("gate changed cut positions");
     z.oldBytes+=a.length;z.newBytes+=b.length;z.reused+=exactReuse(a,aa.points,b,bb.points);
     z.chunks+=bb.points.length-1;z.blocks+=g.boxes;z.skipped+=g.skips;z.baselineFull+=bb.compared;z.gatedFull+=g.compared;
   }
   rows.push(z);
 }
 console.log(JSON.stringify({mode,rows}));
}

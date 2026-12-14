import { readFileSync } from "node:fs";
import { gunzipSync } from "node:zlib";
const measure=(()=>{
const MASK=(1n<<64n)-1n;
const W=16;
function mix(v){
 v=((v^(v>>30n))*0xbf58476d1ce4e5b9n)&MASK;
 v=((v^(v>>27n))*0x94d049bb133111ebn)&MASK;
 return v^(v>>31n);
}
const tab=Array.from({length:256},(_,i)=>mix((BigInt(i+2)*0x9e3779b97f4a7c15n)&MASK));
const rot=(x,n)=>((x<<n)|(x>>(64n-n)))&MASK;
const out=tab.map(h=>rot(h,16n));
function* hashes(b){
 if(b.length<W)return;
 let h=0n;
 for(let i=0;i<W;i++)h=rot(h,1n)^tab[b[i]];
 for(let i=0;i+W<=b.length;i++){
  yield mix(h);
  if(i+W<b.length)h=rot(h,1n)^out[b[i]]^tab[b[i+W]];
 }
}
function measure(a,b){
 let n=16,bits=4;
 while(n<2*(a.length+65)){n*=2;bits++;}
 const shift=64n-BigInt(bits), mask=n-1;
 const p=new Uint32Array(n), tags=new Uint32Array(n);
 let off=0;
 for(const h of hashes(a)){
  let j=Number(h>>shift),tag=Number((h>>8n)&0xffffffn),same=0;
  for(let k=0;k<16;k++,j=(j+1)&mask){
   if(!p[j]){p[j]=off+1;tags[j]=tag;break;}
   if(tags[j]===tag&&++same===4)break;
  }
  off++;
 }
 const hot=new Uint32Array(n), cold=new Uint16Array(n);
 for(let i=0;i<n;i++){
  hot[i]=p[i]|((tags[i]&255)<<24);
  cold[i]=tags[i]>>8;
  if((hot[i]&0xffffff)!==p[i]||((hot[i]>>>24)|(cold[i]<<8))!==tags[i])throw Error("layout");
 }
 let probes=0, high=0, full=0, windows=0, packedCross=0;
 const wide=new Set(), packed=new Set(), hotLines=new Set(),coldLines=new Set();
 for(const h of hashes(b)){
  let j=Number(h>>shift),tag=Number((h>>8n)&0xffffffn);
  for(let k=0;k<16;k++,j=(j+1)&mask){
   probes++;
   wide.add((8*j)>>6);
   const L=(6*j)>>6, R=(6*j+5)>>6;
   packed.add(L);if(L!==R){packedCross++;packed.add(R);}
   hotLines.add((4*j)>>6);
   const occupied=(hot[j]&0xffffff)!==0;
   if(occupied!==(p[j]!==0))throw Error("empty");
   if(!occupied)break;
   const candidate=((hot[j]>>>24)===(tag&255));
   if(candidate){high++;coldLines.add((2*j)>>6);}
   const yes=candidate&&cold[j]===(tag>>>8);
   if(yes!==(tags[j]===tag))throw Error("full tag");
   if(yes)full++;
  }
  windows++;
 }
 return {slots:n, windows, probes, full, high, hot_fraction_of_cell_loads:probes/(probes+high),
          relative_scalar_load_bytes:(4*probes+2*high)/(8*probes),
          table_wide_bytes:n*8, compact_bytes:n*6, distinct_wide_lines:wide.size,
          distinct_packed_lines:packed.size,distinct_split_lines:hotLines.size+coldLines.size,
          packed_spanning_probes:packedCross};
}
return measure;
})();
const files=process.argv.slice(2);if(files.length!==2)throw Error("pass old and new archive");
const src=files.map(x=>readFileSync(x));
const result={archive:measure(...src.map(b=>b.subarray(0,65536))),unpacked:measure(...src.map(b=>gunzipSync(b).subarray(0,65536)))};
console.log(JSON.stringify(result,null,2));

// LR617 two-level directory illustration; all lookups remain exact.
const buckets=65536,n=262144,w=256;
for(const label of ["striped-uniform","concentrated-one-group","concentrated-four-groups"]){
 const counts=new Uint32Array(buckets);
 for(let i=0;i<n;i++){
  let b=label==="striped-uniform"?(i&65535):label==="concentrated-one-group"?(0x4920+(i&15)):((i&3)*4096 +0x92+(i>>>2&3));
  counts[b]++;
 }
 const offsets=new Uint32Array(buckets+1);
 for(let i=0;i<buckets;i++)offsets[i+1]=offsets[i]+counts[i];
 const base=new Uint32Array(Math.ceil((buckets+1)/w));
 const offsets16=new Uint16Array(buckets+1);
 const overflow=new Map();
 for(let group=0;group<base.length;group++){
  const a=group*w,z=Math.min(a+w,offsets.length);
  base[group]=offsets[a];
  if(offsets[z-1]-base[group]>65535)overflow.set(group,offsets.slice(a,z));
  else for(let i=a;i<z;i++)offsets16[i]=offsets[i]-base[group];
 }
 for(let i=0;i<offsets.length;i++){
  const group=i>>>8;
  if((overflow.has(group)?overflow.get(group)[i&255]:base[group]+offsets16[i])!==offsets[i])throw Error("ordinal changed");
 }
 let identityBytes=base.byteLength+offsets16.byteLength;
 for(const v of overflow.values())identityBytes+=v.byteLength;
 console.log(JSON.stringify({label,entries:offsets.length,n,overflowGroups:overflow.size,baseline:offsets.byteLength,
       payloadOnly:identityBytes,bytesSaved:offsets.byteLength-identityBytes}));
}


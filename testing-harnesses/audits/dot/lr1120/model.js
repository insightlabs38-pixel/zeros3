// ASCII fixtures use Go struct field order; counts are geometry, not fleet values.
const limit=16*1024**2,keep=4096,K=128;
const id=i=>"20261216-120000-"+i.toString(16).padStart(16,"0");
const hash="f".repeat(64);
const root={id:id(1),manifest_sha256:hash,manifest_bytes:120,inventory_sha256:hash,
 objects:1,object_bytes:29,created:"2026-12-16T12:00:00Z",source:"store"};
const released={id:id(1),released:"2026-12-16T12:01:00Z"};
const entryBytes=JSON.stringify(root).length+1,tombBytes=JSON.stringify(released).length+1;
const outer={format:1,repository_id:"a".repeat(32),store_id:"example",bucket:"remote",prefix:"objects",generation:7,
 prev_sha256:hash,owner_epoch:1,owner_instance:"a".repeat(32),updated:"2026-12-16T12:00:00Z",roots:[],released:[],sha256:hash};
const base=JSON.stringify(outer).length;
const pagePointer={lo:id(0),hi:id(127),bytes:K*entryBytes,sha256:hash,count:K};
const pointerBytes=JSON.stringify(pagePointer).length+1;
const modeled=(live,tomb)=>{
 const registry=base+live*entryBytes+tomb*tombBytes-Number(live>0)-Number(tomb>0);
 const pages=Math.ceil(live/K)+Math.ceil(tomb/K);
 const pointer=base+pages*pointerBytes;
 return {live,tomb,registry,threeWholeRegistryTransfers:3*registry,
   hypotheticalPagePlusPointerWrite:(live%K+1)*entryBytes+pointer+Number(live%K===0)*pointerBytes,
   hypotheticalCompleteRosterBytes:registry+pointer};
};
console.log(JSON.stringify({limit,entryBytes,tombBytes,pointerBytes,releaseTombstoneCap:keep,
  approximateMaxFixtureRootsWithTombstones:Math.floor((limit-base-keep*tombBytes+2)/entryBytes),
  examples:[modeled(44,0),modeled(8192,keep),modeled(32768,keep),modeled(64000,keep)]},null,2));

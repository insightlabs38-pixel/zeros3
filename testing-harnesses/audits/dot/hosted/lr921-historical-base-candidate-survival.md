# LR921: keep historical candidate discovery separate from survival price

[Cross-Backup First (Li et al., October 2026)](https://www.mdpi.com/2079-9292/15/20/4712)
improved older-base visibility in Destor by changing ranking or when
intra-backup sketches enter its index. Its evaluation used three backup
traces, HDD container writes, Rabin chunks, Xdelta and then zstd.
[MeGA (USENIX ATC 2022)](https://www.usenix.org/system/files/atc22-zou.pdf)
shows why the same layout choice also needs restore-side accounting.
Neither experiment measures ZeroS3's namespace references or physical
cost after history expiration.

In DF104/105, authMigrator.candidates scores sketch overlap, adds a
same-key vote, and breaks ties toward recently processed candidates
before limiting the shortlist. bestDelta prices actual encodings
and their dependencies but never sees a displaced candidate. "Older
backup" does not automatically mean the previous visible version of
a ZeroS3 key: the migrator's ordered index is not the backup clock.

To separate those effects, the following small model fixes shortlist
scores, reconstructs every byte under a positional patch, and varies
which base would remain. At equal two-trial budget, a reserved old
slot falls from 583 to 52 average bytes when the similar old base is
already retained. The same substitution grows 583 to 676 after the
otherwise expired old base must stay: the displaced local second
choice matters. An extra third trial can preserve the better options
in this model, but that is 50% more trials. In all, 2304 byte-exact
patches were decoded; results are model bytes, not compression data.

Hold the default. A native follow-up should log only rejected shortlist
ranks and existing retention quotes, replay the same archive-release
and intra-release cases with an unchanged trial budget, then compare
allocated blocks after pruning and a cold-read holdout. Keep cache
keys and dependency-policy provenance distinct from a pure ordering
trial; no new on-disk format is justified.

```javascript
function rn(seed){
 return()=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return seed>>>0}
}
function data(seed,n=2048){
 const r=rn(seed),a=new Uint8Array(n);
 for(let i=0;i<n;i++)a[i]=r()&255;
 return a
}
function vary(a,seed,bursts,count){
 const r=rn(seed),b=a.slice();
 for(let j=0;j<bursts;j++){const at=r()%(a.length-count);
   for(let i=0;i<count;i++)b[at+i]^=1+(r()%255)}
 return b
}
function patch(base,target){
 const out=base.slice();
 let size=32,runs=0;
 for(let i=0;i<target.length;){
   if(base[i]===target[i]){i++;continue}
   const start=i;
   do {out[i]=target[i++]}while(i<target.length&&base[i]!==target[i]);
   size+=4+i-start;runs++
 }
 for(let i=0;i<target.length;i++)if(out[i]!==target[i])throw Error("decode");
 return size
}
function get(){
 const r={}; let checks=0;
 for(const family of ["old-good","local-good","retention-flip","tie"]){
  const all={stock:[0,0],reserve:[0,0],union:[0,0]};let n=0;
  for(let seed=1;seed<=192;seed++){
   const x=data(seed),same=family==="tie",oldWeak=family==="local-good",retired=family==="retention-flip";
   const candidates=[
    {score:11,idx:4,old:false,patch:vary(x,seed+7000,oldWeak||same?1:4,oldWeak||same?16:180)},
    {score:11,idx:3,old:false,patch:vary(x,seed+8000,oldWeak||same?2:4,oldWeak||same?20:155)},
    {score:10,idx:0,old:true,pin:retired?x.length:0,patch:vary(x,seed+9000,oldWeak?4:1,oldWeak?180:16)}
   ];
   for(const c of candidates){c.bytes=patch(c.patch,x);checks++}
   const stock=candidates.slice().sort((a,b)=>b.score-a.score||b.idx-a.idx).slice(0,2);
   const served={stock,reserve:[stock[0],candidates[2]],union:candidates}
   for(const [k,lanes] of Object.entries(served)){
      all[k][0]+=Math.min(x.length,...lanes.map(x=>x.bytes));
      all[k][1]+=Math.min(x.length,...lanes.map(x=>x.bytes+(x.pin||0)));
   } n++;
  }
  r[family]=Object.fromEntries(Object.entries(all).map(([k,a])=>[k,a.map(x=>Math.round(x/n))]))
 }
 return {r,checks};
}
console.log(JSON.stringify(get(),null,2));
```

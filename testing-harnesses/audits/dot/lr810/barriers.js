// Enumerate which issued, unfenced renames survive a simulated power loss.
// Old sources are never unlinked until every destination path was fenced,
// reopened, and its byte identity verified. File data was fsynced before rename.
let schedules=0, images=0, retiredImages=0;
for(let n=1;n<=10;n++)for(let dirs=1;dirs<=3;dirs++){
  const mask=(1<<n)-1;
  for(let layout=0;layout<3;layout++) {
    const tiers=Array.from({length:n},(_,i)=>layout===0?i%dirs:layout===1?Math.floor(i*dirs/n):((i*7+i*i)>>1)%dirs);
    for(const batch of [1,2,4,8,12]){
      let issued=0, fenced=0, verified=0, retired=0;
      const assess=()=>{
        const dirty=issued&~fenced;
        for(let survive=dirty;;survive=(survive-1)&dirty) {
          const persistent=fenced|survive;
          if((retired&~persistent)!==0)throw Error(JSON.stringify({n,tiers,batch,issued,fenced,retired,persistent}));
          ++images;
          if(retired)++retiredImages;
          if(!survive)break;
        }
      };
      assess();
      for(let lo=0;lo<n;lo+=batch){
        const until=Math.min(n,lo+batch);
        for(let j=lo;j<until;j++){issued|=1<<j;assess()}
        for(const d of [...new Set(tiers.slice(lo,until))]){
          // A failed fence may leave any subset persistent; no old
          // source is retired in that failure. A successful one
          // covers every issued name in this directory.
          assess();
          for(let j=0;j<n;j++)if(tiers[j]===d)fenced|=issued&(1<<j);
          assess();
        }
      }
      for(let j=0;j<n;j++){
        if(!(fenced&(1<<j)))throw Error("verification preceded namespace durability");
        verified|=1<<j;assess();
      }
      if(verified!==mask)throw Error("missing verification");
      for(let j=0;j<n;j++){retired|=1<<j;assess()}
      schedules++;
    }
  }
}
console.log(JSON.stringify({schedules,images,retiredImages}));

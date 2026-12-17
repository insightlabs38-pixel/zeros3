// Small persistence abstraction; masks are possible surviving names,
// not a storage emulator or equal-probability outcomes.
const model=["root/file","root/dir/nested","root/dir"];
const fileSlots=2;
let total=0,needsReplay=0,copies=0,suppressed=0;
for(let checkpoint=0;checkpoint<=1;checkpoint++){
 for(let names=0;names<8;names++){
  for(let good=0;good<4;good++){
   for(let stray=0;stray<=1;stray++){
    total++;
    const visible=[!!(names&1),!!(names&2)&&!!(names&4)];
    let rebuilt=0;
    for(let i=0;i<fileSlots;i++){
     const keep=checkpoint&&visible[i]&&(good&(1<<i));
     if(!keep)rebuilt++;
    }
    copies+=rebuilt;if(rebuilt)needsReplay++;
    // No acceptance is possible without rechecking identity and rejecting strays.
    const unsafeKept=(checkpoint?visible.reduce((n,v,i)=>n+(v&&!(good&(1<<i))?1:0),0):0);
    if(unsafeKept||stray)suppressed++;
   }
  }
 }
}
const postPublish=(syncNested)=>{
 let total=0,incomplete=0;
 // root dirent and parent rename assumed persisted in both arms.
 for(let nestedDurable=0;nestedDurable<2;nestedDurable++){
  if(syncNested&&!nestedDurable)continue;
  total++;
  if(!nestedDurable)incomplete++;
 }
 return {states:total,incomplete};
};
console.log(JSON.stringify({model,stagingStates:total,needsReplay,filesRecopiedAcrossStates:copies,
 statesWithStaleOrStrayKeptByNaivePrefix:suppressed,
 syncAll:postPublish(true),rootOnly:postPublish(false)},null,2));

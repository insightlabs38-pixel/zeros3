// Bytes in a deliberately small allocation model, not ext4 inode accounting.
const block=4096,total=1024,group=64,recordBytes=420,perRecordPackMetadata=64,packHeader=96;
const allocated=n=>Math.ceil(n/block)*block;
const pack=(n)=>allocated(packHeader+n*(recordBytes+perRecordPackMetadata));
const loose=n=>n*allocated(recordBytes);
const groups=Array.from({length:total/group},(_,i)=>Array.from({length:group},(_,j)=>i*group+j));
const initial=groups.length*pack(group);
const proofSets={
 all:i=>true,
 scatteredSurvivors:i=>i%64===0,
 clusteredSurvivors:i=>i<16,
 scatteredQuarter:i=>i%4===0,
 clusteredQuarter:i=>i<256
};
const rows=Object.entries(proofSets).map(([label,keep])=>{
 const survivors=groups.flat().filter(keep).length;
 const liveGroups=groups.filter(g=>g.some(keep)).length;
 const noRepack=liveGroups*pack(group);
 const fullyRepack=Math.floor(survivors/group)*pack(group)+(survivors%group?pack(survivors%group):0);
 return {label,survivors,liveGroups,looseBlocks:loose(survivors),packWithoutRepack:noRepack,
   fullyRepacked:fullyRepack,peakIfAllLooseAndInitialPacksCoexist:loose(total)+initial};
});
console.log(JSON.stringify({block,total,group,recordBytes,perRecordPackMetadata,packHeader,rows},null,2));

const page=4096,bytes=["tiny","mixed"].reduce((m,k)=>{m[k]=Array.from({length:1024},(_,i)=>k==="mixed"&&i%5===1?4776:311);return m;},{});
function budget(seq,cap,planned,actual,elastic=false){
  const sizes=[];
  let over=0;
  for(let i=0;i<seq.length;){
    const a=i, n=80+seq[i]+planned;
    const limit=elastic&&n>cap?Math.ceil(n/page)*page:cap;
    let used=80;
    do {used+=seq[i]+planned; i++;}while(i<seq.length&&used+seq[i]+planned<=limit);
    if(used>limit){if(i!==a+1)throw Error("large record not isolated");over++;}
    const measured=80+seq.slice(a,i).reduce((x,y)=>x+y+actual,0);
    sizes.push(measured);
  }
  return {files:sizes.length,wire:sizes.reduce((a,b)=>a+b,0),blocks:sizes.reduce((a,b)=>a+Math.ceil(b/page)*page,0),over};
}
function run(){
  const a=budget(bytes.tiny,4096,96,68),b=budget(bytes.mixed,4096,96,68);
  if(a.files!==114||a.blocks!==466944||b.files!==411||b.blocks!==2523136||b.over!==205)
    throw Error("conservative cap calibration differs");
  const rows=[];
  for(const [shape,seq] of Object.entries(bytes))for(const framing of [68,96])
    for(const cap of [4096,8192,16384])for(const elastic of [false,true])
      rows.push({shape,format:framing===68?"v2":"v1",cap,elastic,...budget(seq,cap,framing,framing,elastic)});
  return {conservativeV1OnV2:{tiny:a,mixed:b},rows};
}
if(typeof module!=="undefined"){module.exports={run};if(require.main===module)console.log(JSON.stringify(run(),null,2));}

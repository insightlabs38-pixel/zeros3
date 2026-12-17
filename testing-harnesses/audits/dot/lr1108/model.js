// Byte-exact cost inputs measured in MA4548. Trace outputs are modeled, not native.
const cap=32*1024**2,W=135184,E=30720,C=6144;
const model=(trace,charge,owned)=>{
 const stock=new Map();
 let hit=0,reads=0,peak=0;
 for(const key of trace){
  if(stock.has(key)){hit++;stock.delete(key)}
  else reads+=W;
  stock.set(key,true);
  while(stock.size>1 && stock.size*charge>cap)stock.delete(stock.keys().next().value);
  peak=Math.max(peak,stock.size*owned);
 }
 return {hit,reads,peak,retained:stock.size};
};
const row=(label,trace)=>[label,Object.fromEntries(Object.entries({
 nominal:[W,W+E],full:[W+E,W+E],variable:[W+C,W+C],fixed:[W,W]
}).map(([k,[charged,owned]])=>[k,model(trace,charged,owned)]))];
const cycle=n=>Array.from({length:n*3},(_,i)=>i%n);
const hotScan=Array.from({length:1100},(_,i)=>[i%107,107+i]).flat();
console.log(JSON.stringify({budget:cap,wire:W,stockAux:E,compactAux:C,rows:[
 row("cycle199",cycle(199)),row("cycle225",cycle(225)),row("cycle242",cycle(242)),row("cycle249",cycle(249)),row("hot107_scan1100",hotScan)
]},null,2));

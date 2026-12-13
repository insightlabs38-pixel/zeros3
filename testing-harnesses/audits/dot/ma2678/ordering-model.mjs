// Abstract directory durability oracle, not an ext4 power-cut emulator.
// A directory sync makes preceding namespace edits durable. Before it,
// any subset of pending atomic name edits may survive. Staged file bodies
// aren't nameable by CURRENT until a completed file sync.
const cases = {
  ordered: [
    ['fileSync','new'],['packName',true],['dirSync'],
    ['fileSync','index'],['indexName',1],['dirSync'],
    ['retireOld',true],['dirSync'],
  ],
  pointerBeforePack: [
    ['fileSync','new'],['packName',true],['fileSync','index'],
    ['indexName',1],['dirSync'],['retireOld',true],['dirSync'],
  ],
  retireBeforePointer: [
    ['fileSync','new'],['packName',true],['dirSync'],
    ['fileSync','index'],['indexName',1],['retireOld',true],['dirSync'],
  ],
};
function effect(s, [kind,value]) {
  if(kind==='packName')s.new=value;
  else if(kind==='indexName')s.current=value;
  else if(kind==='retireOld')s.old=!value;
  else throw new Error('non-name operation '+kind);
}
function check(events) {
  const d={old:true,new:false,current:0};
  const synced={new:false,index:false};
  let pending=[],examined=0;
  const violations=[];
  for(let cut=0;cut<=events.length;cut++){
    for(let i=0;i<(1<<pending.length);i++){
      const s={...d};
      for(let j=0;j<pending.length;j++)if(i&(1<<j))effect(s,pending[j]);
      examined++;
      if(!(s.current===0?s.old:s.new&&synced.new&&synced.index))violations.push({cut,state:s,survived:i,pending:pending.map(x=>x[0])});
    }
    if(cut===events.length)break;
    const e=events[cut];
    if(e[0]==='dirSync'){for(const p of pending)effect(d,p);pending=[];}
    else if(e[0]==='fileSync')synced[e[1]]=true;
    else pending.push(e);
  }
  return {examined,violations};
}
for(const [name,ev] of Object.entries(cases)){
  const x=check(ev);
  if((name==='ordered')!==(x.violations.length===0))throw new Error('oracle did not distinguish publication ordering');
  console.log(JSON.stringify({name,...x}));
}

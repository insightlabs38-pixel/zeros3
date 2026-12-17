// Node or a plain JS isolate. This prices completion-reply payload retention,
// not real heap/RSS, Go capacity rounding, retries/s, or online production load.
const stages = ["done", "source", "dest", "commit", "conflict", "snapshot", "skip"];
const errors = [
  [404,"NoSuchKey","the specified key does not exist"],
  [412,"DestinationConflict","destination already exists with different content"],
  [409,"SnapshotContentUnavailable","snapshot-referenced manifest is unavailable"],
];
const epoch = "a".repeat(32);
function row(i, mode, idLen) {
  const v = i.toString(16).padStart(idLen, "a");
  const done = {stage:"done",version_id:v,size:4096+i,chunks:1};
  const err = (j) => {
    const [status,code,message] = errors[j];
    return {stage:["source","conflict","snapshot"][j],status,body:{code,message}};
  };
  if (mode==="done") return done;
  if (mode==="unchanged") return {...done,unchanged:true};
  if (mode==="skip") return i%32===0 ? done : {stage:"skip"};
  if (mode==="mixed") return i%16===1 ? err(i%3) : i%16===0 ? {stage:"skip"} : done;
  if (mode==="errors") return err(i%3);
  throw Error(mode);
}
function wire(items){return JSON.stringify({version:3,epoch,items});}
function pack(items) {
  // Logical geometry of a compact outcome tag, plus side columns. No codec
  // change to the wire. Counts here use a simple full 64-bit object size.
  const tag=[], done=[], err=[];
  for(const x of items) {
    tag.push(stages.indexOf(x.stage) | (x.unchanged?8:0));
    if (x.stage==="done") done.push([x.version_id,x.size,x.chunks]);
    else if(x.stage!=="skip") err.push([x.status,JSON.stringify(x.body)]);
  }
  return {tag,done,err};
}
function unpack({tag,done,err}) {
  let d=0,e=0;
  return tag.map(t=>{
    const stage=stages[t&7];
    if(stage==="done") {
      const [version_id,size,chunks] = done[d++];
      const r={stage,version_id,size,chunks};
      if(t&8)r.unchanged=true;
      return r;
    }
    if(stage==="skip")return {stage};
    const [status,b]=err[e++];
    return {stage,status,body:JSON.parse(b)};
  });
}
function smallBytes({tag,done,err}) {
  // tag/row, a size (8), chunk count (4), one-byte ID length,
  // plus an error status (2), error byte length (4), raw JSON.
  return 48+epoch.length+tag.length+
    done.reduce((n,[v])=>n+13+v.length,0)+
    err.reduce((n,[_,b])=>n+6+b.length,0);
}
function typedBytes(items) {
  // 64-bit DF121 layouts: nsBatchReply 48, nsBatchOutcome 88.
  // Stage strings are constants; per-row status/flags are in the struct.
  return 48+epoch.length+88*items.length+items.reduce((n,x)=>n+
    (x.version_id?.length??0)+(x.body?JSON.stringify(x.body).length:0),0);
}
function main(emit) {
  emit("rows id mode typed wire columns");
  let cases=0;
  for(const rows of [1,32,128,512]) for(const idLen of [36,70]) for(const mode of ["done","unchanged","skip","mixed","errors"]) {
    const a=Array.from({length:rows},(_,i)=>row(i,mode,idLen)),p=pack(a), w=wire(a);
    if(w!==wire(unpack(p)))throw Error("wire mismatch "+mode);
    emit([rows,idLen,mode,typedBytes(a),w.length,smallBytes(p)].join(" "));
    cases++;
  }
  emit("exact_ascii_wire_controls="+cases);
}
if(typeof process!=="undefined")main(console.log);

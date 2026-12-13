function study(){
 const policies=["manifest","current-sequence","retained-history","durable-key-fence","receipt-and-fence"];
 const acts=["put-same","put-other","restore","delete","prune","restart"];
 const cap=6;
 const tally=Object.fromEntries(policies.map(x=>[x,{attempts:0,firstAlreadyCommitted:0,unexpectedWrite:0,unknownOrConflict:0,returnedOriginalReceipt:0,cleanRetryWrites:0,witness:null}]));
 const cp=s=>JSON.parse(JSON.stringify(s));
 const begin=exists=>({seq:exists?1:0,current:exists?{id:1,body:"original",seq:1}:null,history:[],commitReceipt:false});
 const native=(s,id,body,kind)=>{
  s.seq++;
  if(s.current)s.history.push({item:s.current,archive:s.seq,kind});
  s.current=body===null?null:{id:id??s.seq,body,seq:s.seq};
 };
 const step=(s,op)=>{
  if(op==="put-same")native(s,null,s.current?.body??"original","replace");
  else if(op==="put-other")native(s,null,"another","replace");
  else if(op==="restore"){if(!s.history.length)return false;const row=s.history[0].item;native(s,row.id,row.body,"restore");}
  else if(op==="delete"){if(!s.current)return false;native(s,null,null,"delete");}
  else if(op==="prune"){s.history=[];}
  else if(op==="restart"){ /* Durable state is already all that this model retains. */ }
  return true;
 };
 const historyTip=s=>s.history.at(-1)?.archive??0;
 function run(policy,s,pre,committed,ops,expired,changedIntent){
  const r=tally[policy];r.attempts++;
  if(committed)r.firstAlreadyCommitted++;
  const receipt=policy==="receipt-and-fence";
  if(receipt&&expired){r.unknownOrConflict++;return;}
  if(receipt&&s.commitReceipt){
   if(changedIntent){r.unknownOrConflict++;return;}
   r.returnedOriginalReceipt++;return;
  }
  const expected=pre.current;
  let pass;
  if(receipt||policy==="durable-key-fence")pass=s.seq===pre.seq;
  else if(expected){
   pass=!!s.current&&s.current.id===expected.id&&s.current.body===expected.body;
   if(policy!=="manifest")pass=pass&&s.current.seq===expected.seq;
  }else{
   pass=!s.current;
   if(policy==="retained-history")pass=pass&&historyTip(s)===historyTip(pre);
  }
  if(!pass){r.unknownOrConflict++;return;}
  if(committed||s.seq!==pre.seq||changedIntent){
    // The first use may choose its own payload in policies without
    // operation tokens. Only interpret mismatch once an original
    // operation was committed; no binding exists before acceptance.
    if(!committed&&s.seq===pre.seq&&changedIntent)return;
    r.unexpectedWrite++;
    if(!r.witness||ops.length<r.witness.length)r.witness={initiallyPresent:!!pre.current,committedBeforeLoss:committed,externalSteps:ops.join(", "),length:ops.length,expired,changedIntent};
  }else r.cleanRetryWrites++;
 }
 function visit(s,pre,committed,remaining,trace){
  for(const p of policies)run(p,s,pre,committed,trace,false,false);
  if(committed){run("receipt-and-fence",s,pre,committed,trace,true,false);run("receipt-and-fence",s,pre,committed,trace,false,true);}
  if(!remaining)return;
  for(const op of acts){const t=cp(s);if(step(t,op))visit(t,pre,committed,remaining-1,[...trace,op]);}
 }
 for(const exists of [false,true])for(const committed of [false,true]){
  const pre=begin(exists),s=cp(pre);
  if(committed){native(s,null,"desired","commit");s.commitReceipt=true;}
  visit(s,pre,committed,cap,[]);
 }
 for(const p of ["durable-key-fence","receipt-and-fence"])if(tally[p].unexpectedWrite!==0)throw Error(p);
 return {maxExternalEvents:cap,results:tally};
}
console.log(JSON.stringify(study(),null,2));

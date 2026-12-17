// LR1170: readPeerBody requested capacity; models no allocator rounding.
const assert=(v,m)=>{if(!v)throw Error(m)};
function bounded({body,limit=1<<26,decl=-1,contiguous=false,stride=16384,eof="separate"}) {
 if(decl>limit) return {status:"refuse",allocated:0,copied:0,reads:0};
 let caps=[],total=0,used=0,capacity=Math.min(decl<0?512:decl+1,limit+1),received=0;
 let allocated=capacity,copied=0,reads=0;
 for(;;) {
  if(used===capacity){
   total+=used; let next=Math.min(2*capacity,limit+1-total);
   if(next===0) throw Error("oversize should have terminated");
   if(contiguous){allocated+=total+next;copied+=total;capacity=next;}
   else {caps.push(capacity);capacity=next;allocated+=capacity;}
   used=0;
  }
  const n=Math.min(body-received,capacity-used,stride);
  reads++; received+=n;used+=n;
  if(total+used>limit) return {status:"refuse",allocated,copied,reads};
  if(n===0 || (received===body && eof==="combined")) {
   if(!contiguous&&caps.length){allocated+=total+used;copied+=total+used;}
   return {status:"ok",allocated,copied,reads};
  }
 }
}
const groups={cases:0,wire6288196:null,cap:null,knownAtLeast3xLess:0,saved:[]};
for(const size of [0,1,511,512,513,65535,65536,65537,6288196,1<<24,1<<26,(1<<26)+1])
 for(const stride of [512,1460,4096,16384,65536]) for(const eof of ["separate","combined"]){
  const a=bounded({body:size,stride,eof});
  const k=bounded({body:size,decl:size,stride,eof});
  assert(a.status===k.status, "status");
  if(k.status==="ok")assert(k.allocated===size+1&&k.copied===0,"known");
  else assert(k.allocated===0&&a.allocated===(1<<26)+1,"refusal");
  if(a.allocated>=3*k.allocated && k.status==="ok")groups.knownAtLeast3xLess++;
  if(size===6288196&&stride===16384&&eof==="separate")groups.wire6288196={chunked:a,known:k,nominalSaved:a.allocated-k.allocated};
  if(size===(1<<26)+1&&stride===16384&&eof==="separate")groups.cap={chunked:a,known:k};
  groups.cases++;
 }
console.log(JSON.stringify(groups,null,2));


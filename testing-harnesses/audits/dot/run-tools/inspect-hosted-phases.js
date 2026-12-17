// Read-only fallback for checking published evidence with no attached filesystem.
// The pure SHA helper is for checking existing receipt hashes, not engine crypto.
const K=[0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,
 0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,
 0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,
 0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,
 0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,
 0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,
 0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,
 0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2];
function utf8(s){
 if(typeof s!=="string"||s.length>1e6)throw Error("unsupported receipt text");
 const b=[];
 for(const ch of s){
  let c=ch.codePointAt(0);
  if(c>=0xd800&&c<=0xdfff)c=0xfffd;
  if(c<0x80)b.push(c);
  else if(c<0x800)b.push(0xc0|c>>6,0x80|c&63);
  else if(c<0x10000)b.push(0xe0|c>>12,0x80|c>>6&63,0x80|c&63);
  else b.push(0xf0|c>>18,0x80|c>>12&63,0x80|c>>6&63,0x80|c&63);
 }
 return b;
}
function sha256Text(s){
 const b=utf8(s),len=b.length*8,rot=(x,n)=>x>>>n|x<<(32-n);
 b.push(128);while(b.length%64!==56)b.push(0);
 b.push(0,0,0,0,len>>>24,len>>>16&255,len>>>8&255,len&255);
 const h=[0x6a09e667,0xbb67ae85,0x3c6ef372,0xa54ff53a,0x510e527f,0x9b05688c,0x1f83d9ab,0x5be0cd19],w=new Uint32Array(64);
 for(let off=0;off<b.length;off+=64){
  for(let i=0;i<16;i++){const k=off+4*i;w[i]=b[k]<<24|b[k+1]<<16|b[k+2]<<8|b[k+3];}
  for(let i=16;i<64;i++){
   const a=w[i-15],z=w[i-2];
   w[i]=w[i-16]+(rot(a,7)^rot(a,18)^a>>>3)+w[i-7]+(rot(z,17)^rot(z,19)^z>>>10);
  }
  let [a,z,c,d,e,f,g,p]=h;
  for(let i=0;i<64;i++){
   const t=(p+(rot(e,6)^rot(e,11)^rot(e,25))+((e&f)^(~e&g))+K[i]+w[i])|0;
   const u=((rot(a,2)^rot(a,13)^rot(a,22))+((a&z)^(a&c)^(z&c)))|0;
   [a,z,c,d,e,f,g,p]=[(t+u)|0,a,z,c,(d+t)|0,e,f,g];
  }
  [a,z,c,d,e,f,g,p].forEach((x,i)=>{h[i]=(h[i]+x)>>>0;});
 }
 return h.map(x=>x.toString(16).padStart(8,"0")).join("");
}
function validatePhase(label,marker,log){
 const m=/^([0-9a-f]{64}) ([0-9a-f]{64})\n?$/.exec(marker);
 if(!m||marker.length!==129&&marker.length!==130||marker.length===130&&!marker.endsWith("\n"))throw Error("invalid phase marker");
 if(sha256Text(log)!==m[2])throw Error("receipt/log digest mismatch");
 if(/(?:^|-)(focus|race)$/.test(label) && /^testing: warning: no tests to run$/m.test(log)){
  throw Error("empty runtime test selection");
 }
 return {inputFingerprint:m[1],logSHA256:m[2]};
}
function validateLauncher(script,ownerPath,engine){
 const ids=new Set(script.match(/(?<![A-Za-z0-9_-])owner-df[0-9]+(?![A-Za-z0-9_-])/g)??[]);
 if(ids.size!==1||!ids.has(ownerPath)||!new RegExp("\\b"+engine+"\\b").test(script))throw Error("launcher owner mismatch");
}
async function inspectHosted({commit,stage,phases,owner,engine,ownerPath="owner-df119120",requireExit=ownerPath!=="owner-df119120",fetchText}){
 if(![commit,owner,engine].every(x=>/^[0-9a-f]{40}$/.test(x))||!/^ma[0-9]+$/.test(stage)
 ||!/^owner-df[0-9]+$/.test(ownerPath)
 ||!Array.isArray(phases)||phases.length===0||phases.length>24
 ||new Set(phases).size!==phases.length||phases.some(x=>!/^[A-Za-z0-9_-]+$/.test(x)))throw Error("bad immutable audit identifiers");
 const manifest=JSON.parse(await fetchText(ownerPath+"/manifest.json",commit));
 if(manifest.revision!==owner||manifest.engine!==engine
 ||!manifest.files.some(x=>x.path==="zeros3.go"&&x.git_blob===engine))throw Error("pinned owner mismatch");
 validateLauncher(await fetchText(stage+"/run.sh",commit),ownerPath,engine);
 if(requireExit&&!/^0\n?$/.test(await fetchText(stage+"/run.exit",commit)))throw Error("stage completion marker missing or failed");
 const result={commit,stage,owner,engine,ownerPath,phaseReceipts:{},unverified:{},note:"recorded evidence only; no phase was rerun"};
 for(const p of phases){
  try{
   const d=stage+"/raw/"+p+".log";
   const [marker,log]=await Promise.all([fetchText(d+"."+p+".sha256",commit),fetchText(d,commit)]);
   result.phaseReceipts[p]=validatePhase(p,marker,log);
  }catch(e){result.unverified[p]=String(e);}
 }
 result.status=Object.keys(result.unverified).length?"incomplete":"recorded_complete";
 return result;
}
if(typeof module!=="undefined")module.exports={inspectHosted,sha256Text,validatePhase,validateLauncher};

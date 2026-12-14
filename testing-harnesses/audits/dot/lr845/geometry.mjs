import { readFileSync } from "node:fs";
import { gunzipSync } from "node:zlib";

// Extend the pinned LR844 model with probe depth, not another table encoding.
const model=readFileSync(new URL("../lr844/probe.mjs",import.meta.url),"utf8");
const start=model.indexOf("const MASK=");
const end=model.indexOf("return measure;");
if(start<0||end<start)throw Error("unexpected LR844 source");
let body=model.slice(start,end);
function sub(a,b) {
 if(body.split(a).length!==2)throw Error("unexpected code shape");
 body=body.replace(a,b);
}
sub("let probes=0, high=0, full=0, windows=0, packedCross=0;",
    "let probes=0, high=0, full=0, windows=0, packedCross=0; const depths=Array(17).fill(0);");
sub("let j=Number(h>>shift),tag=Number((h>>8n)&0xffffffn);\n  for(let k",
    "let j=Number(h>>shift),tag=Number((h>>8n)&0xffffffn),depth=0;\n  for(let k");
sub("   probes++;","   probes++; depth++;");
sub("  windows++;","  windows++; depths[depth]++;");
sub("return {slots:n, windows, probes, full, high,","return {slots:n, windows, probes, depths, full, high,");
const measure=new Function(body+"\nreturn measure;")();
const inPaths=process.argv.slice(2);
if(inPaths.length!==2)throw Error("two archived release files required");
const files=inPaths.map(p=>readFileSync(p));
function shape(buffers){
 const x=measure(...buffers.map(b=>b.subarray(0,65536)));
 const at=(percentile)=>{
  let c=0;for(let i=0;i<x.depths.length;i++){c+=x.depths[i];if(c>=percentile*x.windows)return i;}
  throw Error("incomplete histogram");
 };
 if(x.depths.reduce((t,n,i)=>t+n*i,0)!==x.probes)throw Error("depth/probe mismatch");
 return {
  depth:x.depths, windows:x.windows, first_slot_fraction:x.depths[1]/x.windows,
  mean:x.probes/x.windows, p95:at(.95), p99:at(.99),
  ideal_max_probe_count_savings:1-x.windows/x.probes
 };
}
console.log(JSON.stringify({archive:shape(files),unpacked:shape(files.map(b=>gunzipSync(b)))},null,2));

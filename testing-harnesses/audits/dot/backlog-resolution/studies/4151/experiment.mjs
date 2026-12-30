import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import zlib from 'node:zlib';
import {pathToFileURL} from 'node:url';
const root=process.argv[2];
const sha=b=>crypto.createHash('sha256').update(b).digest('hex');
const dataImport=async p=>import('data:text/javascript;base64,'+fs.readFileSync(p).toString('base64'));
const {MeshoptDecoder:wasm}=await import(pathToFileURL(path.join(root,'meshopt_decoder.mjs')));
const {MeshoptDecoder:ref}=await dataImport(path.join(root,'meshopt_decoder_reference.js'));
const {MeshoptEncoder:enc}=await dataImport(path.join(root,'meshopt_encoder.js'));
await Promise.all([wasm.ready,ref.ready,enc.ready]);
const result=[];
for(const name of fs.readdirSync(root).filter(x=>x.endsWith('.gltf')).sort()){
 const [model,variant]=name.split('--');
 const raw=fs.readFileSync(path.join(root,name));const doc=JSON.parse(raw);const rows=[];
 const get=(buffer,off,size)=>{
  const d=doc.buffers[buffer];if(!d||!d.uri||/[\\/:]/.test(d.uri))return null;
  const b=fs.readFileSync(path.join(root,model+'--'+variant+'--'+d.uri));
  if(!Number.isSafeInteger(off)||!Number.isSafeInteger(size)||off<0||size<0||off+size>d.byteLength||off+size>b.length)throw Error('declared source extent');
  return b.subarray(off,off+size);
 };
 for(let i=0;i<doc.bufferViews.length;i++){
  const q=doc.bufferViews[i],keys=Object.keys(q.extensions??{}).filter(k=>k.endsWith('meshopt_compression'));
  if(keys.length===0)continue;if(keys.length!==1)throw Error('ambiguous meshopt type');
  const type=keys[0],x=q.extensions[type],filter=x.filter??'NONE',mode=x.mode;
  const size=x.count*x.byteStride;
  if(!Number.isSafeInteger(size)||size<=0||size!==q.byteLength||size>64<<20)throw Error('extent/limit');
  const wire=get(x.buffer,x.byteOffset??0,x.byteLength);if(wire===null)throw Error('unbound compressed bytes');
  const a=new Uint8Array(size),b=new Uint8Array(size),u=new Uint8Array(size),v=new Uint8Array(size);
  wasm.decodeGltfBuffer(a,x.count,x.byteStride,wire,mode,filter);
  ref.decodeGltfBuffer(b,x.count,x.byteStride,wire,mode,filter);
  wasm.decodeGltfBuffer(u,x.count,x.byteStride,wire,mode,'NONE');
  ref.decodeGltfBuffer(v,x.count,x.byteStride,wire,mode,'NONE');
  const unfilteredEqual=sha(u)===sha(v),filteredEqual=sha(a)===sha(b);
  if(!unfilteredEqual)throw Error('unfiltered independent byte disagreement '+name+'/'+i);
  const fb=get(q.buffer,q.byteOffset??0,q.byteLength),fbsha=fb===null?null:sha(fb);
  const version=wire[0]&15;let exactMatches=[],encodedSizes=[],redecodedAll=true;
  const experiments=mode==='ATTRIBUTES'?[0,1,2,3]:[2];
  for(const level of experiments){
   try{
    const encoded=mode==='ATTRIBUTES'?enc.encodeVertexBufferLevel(u,x.count,x.byteStride,level,version):enc.encodeGltfBuffer(u,x.count,x.byteStride,mode,version);
    const got=new Uint8Array(size);wasm.decodeGltfBuffer(got,x.count,x.byteStride,encoded,mode,'NONE');const same=sha(got)===sha(u);
    encodedSizes.push({level,bytes:encoded.length,decodedExact:same});redecodedAll&&=same;
    if(sha(encoded)===sha(wire))exactMatches.push(level);
   }catch(e){encodedSizes.push({level,unavailable:true});}
  }
  // Deterministic exact selected elements from materialized decoded reference;
  // not a claim of native seek or compressed partial reconstruction.
  rows.push({view:i,extension:type,mode,filter,version,count:x.count,stride:x.byteStride,wireBytes:wire.length,wireSHA:sha(wire),decodedBytes:size,unfilteredSHA:sha(u),filteredSHA:sha(a),referenceFilteredSHA:sha(b),unfilteredEqual,filteredEqual,fallbackSHA:fbsha,fallbackEqual:fbsha===null?null:fbsha===sha(a),exactMatches,encodedSizes,redecodedAll,genericWireBytes:zlib.deflateRawSync(wire,{level:6}).length,genericUnfilteredBytes:zlib.deflateRawSync(u,{level:6}).length,genericFilteredBytes:zlib.deflateRawSync(a,{level:6}).length});
 }
 result.push({name,sourceSHA:sha(raw),views:rows});
}
console.log(JSON.stringify(result,null,2));

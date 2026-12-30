import fs from 'node:fs';import path from 'node:path';import crypto from 'node:crypto';import {pathToFileURL} from 'node:url';
const gltf=process.argv[2],mesh=process.argv[3],out=process.argv[4];fs.mkdirSync(out,{recursive:true});
const sha=b=>crypto.createHash('sha256').update(b).digest('hex');
const {MeshoptEncoder:enc}=await import('data:text/javascript;base64,'+fs.readFileSync(path.join(mesh,'meshopt_encoder.js')).toString('base64'));
const {MeshoptDecoder:wasm}=await import(pathToFileURL(path.join(mesh,'meshopt_decoder.mjs')));
const {MeshoptDecoder:ref}=await import('data:text/javascript;base64,'+fs.readFileSync(path.join(mesh,'meshopt_decoder_reference.js')).toString('base64'));
await enc.ready;await wasm.ready;await ref.ready;
let rows=[],seen=new Set();
for(const f of fs.readdirSync(gltf).filter(x=>x.endsWith('.glb')).sort()){
 const raw=fs.readFileSync(path.join(gltf,f));if(raw.readUInt32LE(0)!==0x46546c67)throw Error('GLB');
 let n=raw.readUInt32LE(12);const doc=JSON.parse(raw.subarray(20,20+n));const bo=20+n+8,bin=raw.subarray(bo,bo+raw.readUInt32LE(20+n));
 const access=new Set();for(const anim of doc.animations??[])for(const c of anim.channels){if(c.target.path!=='rotation')continue;const s=anim.samplers[c.sampler];if(s.interpolation==='CUBICSPLINE')continue;access.add(s.output);}
 for(const ix of [...access].sort((a,b)=>a-b)){
  const a=doc.accessors[ix],v=doc.bufferViews[a.bufferView];if(a.componentType!==5126||a.type!=='VEC4'||a.sparse||v.buffer!==0)continue;
  let p=new Float32Array(a.count*4);for(let i=0;i<a.count;i++)for(let k=0;k<4;k++)p[i*4+k]=bin.readFloatLE((v.byteOffset??0)+(a.byteOffset??0)+i*(v.byteStride??16)+k*4);
  for(let i=0;i<a.count;i++){let norm=p[i*4]**2+p[i*4+1]**2+p[i*4+2]**2+p[i*4+3]**2;if(!Number.isFinite(norm)||Math.abs(norm-1)>1e-3)throw Error('rotation norm '+f+'/'+ix);}
  const hs=sha(Buffer.from(p.buffer));if(seen.has(hs))continue;seen.add(hs);
  for(const bits of [4,8,12,16]){
   const pre=enc.encodeFilterQuat(p,a.count,8,bits);const wire=enc.encodeVertexBuffer(pre,a.count,8);
   let w=new Uint8Array(a.count*8),r=new Uint8Array(a.count*8);wasm.decodeGltfBuffer(w,a.count,8,wire,'ATTRIBUTES','QUATERNION');ref.decodeGltfBuffer(r,a.count,8,wire,'ATTRIBUTES','QUATERNION');
   const k=rows.length,pr='p-'+k+'.bin',wn='w-'+k+'.bin',rn='r-'+k+'.bin';fs.writeFileSync(path.join(out,pr),pre);fs.writeFileSync(path.join(out,wn),w);fs.writeFileSync(path.join(out,rn),r);
   rows.push({name:f+'/'+ix+'/'+bits,sourceSHA:hs,filter:'QUATERNION',count:a.count,stride:8,bits,prefilter:pr,wasm:wn,reference:rn,prefilterSHA:sha(pre),wasmSHA:sha(w),referenceSHA:sha(r),originalGLBSHA:sha(raw)});
  }
 }
}
console.log(JSON.stringify(rows,null,2));if(rows.length<16)throw Error('insufficient actual producer');

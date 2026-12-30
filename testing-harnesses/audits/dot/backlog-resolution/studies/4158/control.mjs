import {pathToFileURL} from 'node:url';import path from 'node:path';
const {MeshoptDecoder:d}=await import(pathToFileURL(path.join(process.argv[2],'meshopt_decoder.mjs')));await d.ready;
const wire=Uint8Array.from([0xa1,0xff,0x44,0x33,0x22,0x11,...new Array(19).fill(0),0x88,0x77,0x66,0x55,0x72]);const out=new Uint8Array(4);d.decodeVertexBuffer(out,1,4,wire,'NONE');console.log(Buffer.from(out).toString('hex'));

import {pathToFileURL} from 'node:url';import path from 'node:path';
const {MeshoptDecoder:d}=await import(pathToFileURL(path.join(process.argv[2],'meshopt_decoder.mjs')));await d.ready;
let x=280000,b=[0xd1];while(x>=128){b.push((x&127)|128);x>>>=7}b.push(x,2,0x80,0x80,0x80,0x80,0x70,9,8,7,6);let out=new Uint8Array(6);d.decodeIndexSequence(out,3,2,Uint8Array.from(b));console.log(Buffer.from(out).toString('hex'));

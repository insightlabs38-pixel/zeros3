#define ZSTD_STATIC_LINKING_ONLY
#include <zstd.h>
#include "zstd_seekable.h"
#include "xxhash.h"
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
static void ck(size_t n){if(ZSTD_isError(n)){fprintf(stderr,"%s\n",ZSTD_getErrorName(n));exit(2);}}
static void emit(FILE*f,ZSTD_frameLog*log,unsigned char*b,size_t n,size_t d,uint32_t h){if(fwrite(b,1,n,f)!=n)exit(2);ck(ZSTD_seekable_logFrame(log,(unsigned)n,(unsigned)d,h));}
int main(int argc,char**argv){if(argc!=4)return 2;FILE*in=fopen(argv[1],"rb"),*out=fopen(argv[2],"wb");if(!in||!out)return 2;ZSTD_frameLog*log=ZSTD_seekable_createFrameLog(atoi(argv[3]));if(!log)return 2;unsigned char raw[16384],buf[32768];unsigned i=0;
 for(;;){size_t n=fread(raw,1,sizeof(raw),in);if(!n)break;
  if(i%8==0){size_t k=ZSTD_writeSkippableFrame(buf,sizeof(buf),raw,n<123?n:123,14);ck(k);emit(out,log,buf,k,0,(uint32_t)XXH64("",0,0));k=ZSTD_compress(buf,sizeof(buf),"",0,3);ck(k);emit(out,log,buf,k,0,(uint32_t)XXH64("",0,0));}
  size_t k=ZSTD_compress(buf,sizeof(buf),raw,n,3);ck(k);emit(out,log,buf,k,n,(uint32_t)XXH64(raw,n,0));i++;
 }
 if(ferror(in))return 2;
 size_t n=ZSTD_writeSkippableFrame(buf,sizeof(buf),"final source marker",19,0);ck(n);emit(out,log,buf,n,0,(uint32_t)XXH64("",0,0));
 for(;;){ZSTD_outBuffer o={buf,sizeof(buf),0};size_t left=ZSTD_seekable_writeSeekTable(log,&o);ck(left);if(fwrite(buf,1,o.pos,out)!=o.pos)return 2;if(!left)break;}
 ZSTD_seekable_freeFrameLog(log);fclose(in);if(fclose(out))return 2;return 0;
}

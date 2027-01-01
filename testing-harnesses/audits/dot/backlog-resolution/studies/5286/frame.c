#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <zstd.h>
#include "zstd_seekable.h"
#include "xxhash.h"
static void ck(size_t n){if(ZSTD_isError(n)){fprintf(stderr,"%s\n",ZSTD_getErrorName(n));exit(2);}}
int main(int argc,char**argv){if(argc!=4)return 2;FILE*in=fopen(argv[1],"rb"),*cuts=fopen(argv[2],"r"),*out=fopen(argv[3],"wb");if(!in||!cuts||!out)return 2;ZSTD_frameLog*log=ZSTD_seekable_createFrameLog(1);if(!log)return 2;
 size_t n;while(fscanf(cuts,"%zu",&n)==1){if(!n||n>(4u<<20))return 2;unsigned char*raw=malloc(n),*b=malloc(ZSTD_compressBound(n));if(!raw||!b||fread(raw,1,n,in)!=n)return 2;size_t z=ZSTD_compress(b,ZSTD_compressBound(n),raw,n,3);ck(z);if(fwrite(b,1,z,out)!=z)return 2;ck(ZSTD_seekable_logFrame(log,(unsigned)z,(unsigned)n,(uint32_t)XXH64(raw,n,0)));free(raw);free(b);}
 if(fgetc(in)!=EOF||ferror(in))return 2;unsigned char buf[65536];for(;;){ZSTD_outBuffer o={buf,sizeof(buf),0};size_t left=ZSTD_seekable_writeSeekTable(log,&o);ck(left);if(fwrite(buf,1,o.pos,out)!=o.pos)return 2;if(!left)break;}
 ZSTD_seekable_freeFrameLog(log);fclose(in);fclose(cuts);if(fclose(out))return 2;return 0;}

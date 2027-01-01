#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <string.h>
#include <zstd.h>
#include "zstd_seekable.h"
static void check(size_t n){if(ZSTD_isError(n)){fprintf(stderr,"%s\n",ZSTD_getErrorName(n));exit(2);}}
static FILE *openf(const char*p,const char*m){FILE*f=fopen(p,m);if(!f){perror(p);exit(2);}return f;}
static void writeb(FILE*f,const void*p,size_t n){if(fwrite(p,1,n,f)!=n){perror("write");exit(2);}}
int main(int argc,char**argv){
 if(argc==2&&!strcmp(argv[1],"version")){printf("%s\n",ZSTD_versionString());return 0;}
 if(argc==7&&!strcmp(argv[1],"compress")){
  FILE*in=openf(argv[2],"rb"),*out=openf(argv[3],"wb");unsigned frame=(unsigned)strtoul(argv[4],0,10);int checks=atoi(argv[5]),level=atoi(argv[6]);
  ZSTD_seekable_CStream*z=ZSTD_seekable_createCStream();if(!z)return 2;check(ZSTD_seekable_initCStream(z,level,checks,frame));
  unsigned char *ib=malloc(1<<20),*ob=malloc(1<<16);if(!ib||!ob)return 2;
  for(;;){size_t n=fread(ib,1,1<<20,in);if(!n)break;ZSTD_inBuffer b={ib,n,0};while(b.pos<b.size){ZSTD_outBuffer o={ob,1<<16,0};check(ZSTD_seekable_compressStream(z,&o,&b));writeb(out,ob,o.pos);}}
  if(ferror(in))return 2;for(;;){ZSTD_outBuffer o={ob,1<<16,0};size_t left=ZSTD_seekable_endStream(z,&o);check(left);writeb(out,ob,o.pos);if(!left)break;}
  ZSTD_seekable_freeCStream(z);free(ib);free(ob);fclose(in);if(fclose(out))return 2;return 0;
 }
 if(argc==5&&!strcmp(argv[1],"queries")){
  FILE*in=openf(argv[2],"rb"),*q=openf(argv[3],"r"),*out=openf(argv[4],"wb");ZSTD_seekable*z=ZSTD_seekable_create();if(!z)return 2;check(ZSTD_seekable_initFile(z,in));
  unsigned long long off;size_t n;while(fscanf(q,"%llu %zu",&off,&n)==2){if(n>4u<<20)return 2;void*b=malloc(n?n:1);if(!b)return 2;size_t got=ZSTD_seekable_decompress(z,b,n,off);check(got);if(got!=n)return 2;writeb(out,b,n);free(b);}
  ZSTD_seekable_free(z);fclose(in);fclose(q);if(fclose(out))return 2;return 0;
 }return 2;
}

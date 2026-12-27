#include "lz4frame.h"
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <string.h>
static int writeout(FILE *f, const void *p, size_t n){return fwrite(p,1,n,f)==n;}
int main(int argc,char **argv){
 if(argc!=7)return 2;
 FILE *in=fopen(argv[1],"rb"),*out=fopen(argv[2],"wb");if(!in||!out)return 3;
 size_t total=strtoull(argv[3],0,10),block=strtoull(argv[4],0,10);
 int bid=atoi(argv[5]),level=atoi(argv[6]);
 LZ4F_preferences_t prefs=LZ4F_INIT_PREFERENCES;
 prefs.frameInfo.blockSizeID=(LZ4F_blockSizeID_t)bid;
 prefs.frameInfo.blockMode=LZ4F_blockLinked;
 prefs.frameInfo.contentChecksumFlag=LZ4F_contentChecksumEnabled;
 prefs.frameInfo.blockChecksumFlag=LZ4F_blockChecksumEnabled;
 prefs.frameInfo.contentSize=total;prefs.compressionLevel=level;prefs.autoFlush=1;
 LZ4F_cctx *ctx=0;size_t rc=LZ4F_createCompressionContext(&ctx,LZ4F_VERSION);
 if(LZ4F_isError(rc))return 4;
 size_t cap=LZ4F_compressBound(block,&prefs)+64;
 unsigned char *src=malloc(block?block:1),*dst=malloc(cap);
 if(!src||!dst)return 5;
 rc=LZ4F_compressBegin(ctx,dst,cap,&prefs);if(LZ4F_isError(rc)||!writeout(out,dst,rc))return 6;
 LZ4F_compressOptions_t opts={0};
 for(size_t at=0;at<total;){
  size_t n=total-at<block?total-at:block;
  if(fread(src,1,n,in)!=n)return 7;
  rc=LZ4F_compressUpdate(ctx,dst,cap,src,n,&opts);if(LZ4F_isError(rc)||!writeout(out,dst,rc))return 8;
  at+=n;
 }
 rc=LZ4F_compressEnd(ctx,dst,cap,&opts);if(LZ4F_isError(rc)||!writeout(out,dst,rc))return 9;
 LZ4F_freeCompressionContext(ctx);free(src);free(dst);return fclose(out)||fclose(in);
}

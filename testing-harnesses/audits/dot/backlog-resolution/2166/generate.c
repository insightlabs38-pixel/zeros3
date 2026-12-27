#include "lz4frame.h"
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
int main(int argc, char **argv) {
    if (argc != 8) return 2;
    FILE *in=fopen(argv[1],"rb"); if (!in) return 3;
    size_t n=strtoull(argv[3],NULL,10);
    unsigned char *src=malloc(n ? n : 1); if(!src) return 4;
    n=fread(src,1,n,in); fclose(in);
    LZ4F_preferences_t p=LZ4F_INIT_PREFERENCES;
    p.frameInfo.blockSizeID=(LZ4F_blockSizeID_t)atoi(argv[7]);
    p.frameInfo.blockMode=atoi(argv[4])?LZ4F_blockIndependent:LZ4F_blockLinked;
    p.frameInfo.contentChecksumFlag=atoi(argv[5])?LZ4F_contentChecksumEnabled:LZ4F_noContentChecksum;
    p.frameInfo.blockChecksumFlag=atoi(argv[5])?LZ4F_blockChecksumEnabled:LZ4F_noBlockChecksum;
    p.frameInfo.contentSize=n; p.compressionLevel=atoi(argv[6]);
    size_t cap=LZ4F_compressFrameBound(n,&p);
    if(LZ4F_isError(cap)) return 5;
    unsigned char *dst=malloc(cap); if(!dst) return 6;
    size_t m=LZ4F_compressFrame(dst,cap,src,n,&p);
    if(LZ4F_isError(m)) {fprintf(stderr,"%s\n",LZ4F_getErrorName(m)); return 7;}
    FILE *out=fopen(argv[2],"wb"); if(!out) return 8;
    if(fwrite(dst,1,m,out)!=m || fclose(out)) return 9;
    printf("%s source=%zu frame=%zu indep=%s checksum=%s level=%s\n",argv[2],n,m,argv[4],argv[5],argv[6]);
    free(src);free(dst);return 0;
}

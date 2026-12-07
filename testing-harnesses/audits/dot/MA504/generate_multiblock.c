/* Synthetic ordinary, checksum-bearing libzstd frames; flushes are deliberate. */
#include <zstd.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static void ck(size_t v) {
    if (ZSTD_isError(v)) {
        fprintf(stderr, "%s\n", ZSTD_getErrorName(v));
        exit(1);
    }
}
static void emit(ZSTD_CCtx *ctx, FILE *file, const void *buf, size_t len,
                 ZSTD_EndDirective how) {
    unsigned char scratch[8192];
    ZSTD_inBuffer in={buf,len,0};
    size_t rc;
    do {
        ZSTD_outBuffer out={scratch,sizeof(scratch),0};
        rc=ZSTD_compressStream2(ctx,&out,&in,how); ck(rc);
        if (fwrite(scratch, 1, out.pos, file) != out.pos) exit(2);
    } while (rc || in.pos != in.size);
}
int main(int argc, char **argv) {
    if(argc!=2) return 2;
    fprintf(stderr,"libzstd %s\n",ZSTD_versionString());
    const size_t lengths[]={49152,131072,131073};
    unsigned char data[131073], dict[64][17];
    uint32_t state=0x93eac812u;
    for (size_t i=0;i<sizeof(dict);i++) {
        state=state*1664525u+1013904223u;
        ((unsigned char*)dict)[i]=(unsigned char)(state>>23u);
    }
    for(size_t k=0;k<sizeof(data);k++) {
        unsigned int i=k/17;
        if(k%17==0) state=state*1664525u+1013904223u;
        data[k]=dict[((state>>27u) ^ i/373u) & 63][k%17];
    }
    for (size_t r=0;r<3;r++) for (unsigned lg=12;lg<=17;lg+=5) {
        char name[1024];
        if (snprintf(name,sizeof name,"%s/blocks-%zu-w%u.zst",argv[1],lengths[r],lg)>=(int)sizeof name) return 2;
        FILE *file=fopen(name,"wb");
        ZSTD_CCtx *ctx=ZSTD_createCCtx();
        if(!file||!ctx) return 2;
        ck(ZSTD_CCtx_setParameter(ctx,ZSTD_c_compressionLevel,9));
        ck(ZSTD_CCtx_setParameter(ctx,ZSTD_c_windowLog,(int)lg));
        ck(ZSTD_CCtx_setParameter(ctx,ZSTD_c_checksumFlag,1));
        ck(ZSTD_CCtx_setPledgedSrcSize(ctx,lengths[r]));
        for(size_t off=0;off<lengths[r];) {
            size_t len=lengths[r]-off;
            if(len>4096) len=4096;
            emit(ctx,file,data+off,len,ZSTD_e_flush);
            off+=len;
        }
        emit(ctx,file,NULL,0,ZSTD_e_end);
        if(fclose(file)!=0) return 2;
        ZSTD_freeCCtx(ctx);
    }
    return 0;
}

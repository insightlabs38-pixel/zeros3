#include <brotli/encode.h>
#include <brotli/decode.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
typedef struct {unsigned char *p; size_t n;} Buffer;
static void require(int ok,const char *what){if(!ok){fprintf(stderr,"%s\n",what);exit(2);}}
static Buffer read_file(const char *p){
 if(!strcmp(p,"-")) return (Buffer){NULL,0};
 FILE *f=fopen(p,"rb");require(f!=NULL,"open input");
 require(fseek(f,0,SEEK_END)==0,"seek");long n=ftell(f);require(n>=0,"length");rewind(f);
 unsigned char *b=malloc((size_t)n+1);require(b!=NULL,"alloc");require(fread(b,1,(size_t)n,f)==(size_t)n,"read");fclose(f);return (Buffer){b,(size_t)n};
}
int main(int argc,char **argv){
 require(argc==6,"mode input dict1 dict2 output");
 int large=!strcmp(argv[1],"large");Buffer in=read_file(argv[2]),d[2]={read_file(argv[3]),read_file(argv[4])};
 BrotliEncoderState *enc=BrotliEncoderCreateInstance(NULL,NULL,NULL);require(enc!=NULL,"encoder");
 require(BrotliEncoderSetParameter(enc,BROTLI_PARAM_QUALITY,5),"quality");
 if(large)require(BrotliEncoderSetParameter(enc,BROTLI_PARAM_LARGE_WINDOW,1),"large window flag");
 require(BrotliEncoderSetParameter(enc,BROTLI_PARAM_LGWIN,large?25:22),"window");
 BrotliEncoderPreparedDictionary *dict[2]={NULL,NULL};
 for(int i=0;i<2;i++)if(d[i].n){dict[i]=BrotliEncoderPrepareDictionary(BROTLI_SHARED_DICTIONARY_RAW,d[i].n,d[i].p,5,NULL,NULL,NULL);require(dict[i]!=NULL,"prepare dict");require(BrotliEncoderAttachPreparedDictionary(enc,dict[i]),"attach dict");}
 size_t cap=BrotliEncoderMaxCompressedSize(in.n)+1024;unsigned char *out=malloc(cap);require(out!=NULL,"output alloc");
 size_t ni=in.n,no=cap,total=0;const unsigned char *ip=in.p;unsigned char *op=out;
 clock_t start=clock();
 while(!BrotliEncoderIsFinished(enc)){size_t pi=ni,po=no;require(BrotliEncoderCompressStream(enc,BROTLI_OPERATION_FINISH,&ni,&ip,&no,&op,&total),"encoder stream");require(ni!=pi||no!=po||BrotliEncoderIsFinished(enc),"no encoding progress");}
 double et=(double)(clock()-start)/CLOCKS_PER_SEC;require(ni==0&&total==cap-no,"consumed and output length");
 BrotliEncoderDestroyInstance(enc);for(int i=0;i<2;i++)if(dict[i])BrotliEncoderDestroyPreparedDictionary(dict[i]);
 FILE *f=fopen(argv[5],"wb");require(f!=NULL,"open output");require(fwrite(out,1,total,f)==total,"write");require(fclose(f)==0,"close");
 BrotliDecoderState *dec=BrotliDecoderCreateInstance(NULL,NULL,NULL);require(dec!=NULL,"decoder");
 if(large)require(BrotliDecoderSetParameter(dec,BROTLI_DECODER_PARAM_LARGE_WINDOW,1),"decoder large flag");
 for(int i=0;i<2;i++)if(d[i].n)require(BrotliDecoderAttachDictionary(dec,BROTLI_SHARED_DICTIONARY_RAW,d[i].n,d[i].p),"decoder dictionary");
 unsigned char *back=malloc(in.n+1);require(back!=NULL,"decoded alloc");size_t ai=total,ao=in.n+1,nd=0;const unsigned char *ci=out;unsigned char *co=back;
 start=clock();BrotliDecoderResult r=BrotliDecoderDecompressStream(dec,&ai,&ci,&ao,&co,&nd);double dt=(double)(clock()-start)/CLOCKS_PER_SEC;
 require(r==BROTLI_DECODER_RESULT_SUCCESS&&ai==0&&nd==in.n&&!memcmp(in.p,back,in.n),"oracle exact byte replay");
 printf("lib_enc_version=%x lib_dec_version=%x mode=%s input=%zu dict1=%zu dict2=%zu encoded=%zu encode_cpu=%.6f decode_cpu=%.6f exact=yes\n",BrotliEncoderVersion(),BrotliDecoderVersion(),argv[1],in.n,d[0].n,d[1].n,total,et,dt);
 BrotliDecoderDestroyInstance(dec);free(in.p);free(out);free(back);for(int i=0;i<2;i++)free(d[i].p);return 0;
}

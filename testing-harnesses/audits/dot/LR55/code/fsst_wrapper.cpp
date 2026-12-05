#include "fsst.h"
#include <stddef.h>
#include <stdint.h>
#include <string.h>
#include <new>

extern "C" int h55_encode(size_t n, const size_t *sizes, const unsigned char **in,
                          unsigned char *header, size_t *nh, unsigned char *buf,
                          size_t cap, uint32_t *offsets) {
  if (!n || !in || !sizes) return 0;
#ifdef OPTFSST_RESEARCH
  const fsst_options_t opt{FSST_OPT_DP_TRAIN | FSST_OPT_DP_ENCODE | FSST_OPT_TRIPLES | FSST_OPT_PRUNE};
  fsst_encoder_t *e=Optfsst_create(n,sizes,in,0,&opt);
#else
  fsst_encoder_t *e=fsst_create(n,sizes,in,0);
#endif
  if (!e) return 0;
  *nh=fsst_export(e,header);
  auto *p=new (std::nothrow) unsigned char*[n];
  auto *s=new (std::nothrow) size_t[n];
  if (!p || !s) { delete[] p; delete[] s; fsst_destroy(e); return 0; }
#ifdef OPTFSST_RESEARCH
  size_t got=Optfsst_compress(e,n,sizes,in,cap,buf,s,p,&opt);
#else
  size_t got=fsst_compress(e,n,sizes,in,cap,buf,s,p);
#endif
  fsst_destroy(e);
  if (got!=n){ delete[] p; delete[] s;return 0; }
  offsets[0]=0;
  for(size_t i=0;i<n;i++){
    size_t o=size_t(p[i]-buf);
    if(o!=offsets[i] || o+s[i]>cap || o+s[i]>UINT32_MAX) {
      delete[] p; delete[] s;return 0;
    }
    offsets[i+1]=uint32_t(o+s[i]);
  }
  delete[] p; delete[] s; return 1;
}
extern "C" void *h55_open(const unsigned char *header,size_t len) {
  if (!len || len>FSST_MAXHEADER) return nullptr;
  unsigned char bounded[FSST_MAXHEADER]={};
  ::memcpy(bounded,header,len);
  auto *dec=new (std::nothrow) fsst_decoder_t;
  if(!dec) return nullptr;
  if(fsst_import(dec,bounded)!=len){delete dec; return nullptr;}
  return dec;
}
extern "C" void h55_close(void *dec){ delete (fsst_decoder_t*)dec; }
extern "C" size_t h55_get(void *dec,size_t nsrc,const unsigned char *src,size_t cap,unsigned char *dst){
 return fsst_decompress((fsst_decoder_t*)dec,nsrc,src,cap,dst);
}

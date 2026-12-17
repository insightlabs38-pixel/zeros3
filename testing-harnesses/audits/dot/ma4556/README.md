# MA4556: charging the original representation can cause a real cliff

A real index from a 768-record pack, 225 stub keys, three local read passes.
Stock and the compact patch both hit all 450 revisits and requested
30,416,400 bytes of cold index reads. Charging the unmodified decoded
entry arrays admitted 202 keys, missed all 450 revisits and requested
91,249,200 bytes (3x). At 242 keys the same contrast held; 199 fit in all
arms, and 249 thrashed in all three. Payload and admission assertions
passed in normal/race. Each lookup result was byte-exact; the probe was
serial, with no inferred filesystem device or remote network reads.
For the fixed-width 225-key control the retained backing arrays fell
from 37,328,400 to 30,416,400 bytes while preserving all hits. MA4554's
mixed-wire control allocates an auxiliary array and is not the same knee.

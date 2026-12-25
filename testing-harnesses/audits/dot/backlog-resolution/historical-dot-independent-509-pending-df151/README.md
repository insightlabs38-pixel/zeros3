# 509: bounded normal-list XML body reference, DF68-D68-B
Exact owner handler copied into test-only function; first read/verify all page timestamps before sending status, then write body in bounded 32KiB chunks. Actual 1,000 ordinary valid keys / 1,000 long ordinary escaped keys, normal URL encoding, delimiter, short pages; native response byte equality and actual localhost HTTP status/body/content type; record Content-Length and transfer profile as tradeoff; sink measurement counts total allocated bytes and candidate body capacity, not process peak. No production change or error-path relaxation. 


Exact original historical artifact sha256: 332733061ba525fd8ff70a552ab3b9991ce2ff2302bb269edc8ff44ebad0fdf8. Independent study or checkpoint; not a cumulative patch.

# 513: native bounded LIST, preserve original buffered row loop
511 actual long-page alloc gain preserved but normal/short wall timing mixed after factoring row renderer. This successor preserves the exact original buffered row loop, no added call per row, only a large estimated page branch. The bounded helper retains identical row expressions and validated timestamp prepass. Same DF155 owner, independent from any other accepted audit patches. Actual additional long unescaped and mixed valid keys, six balanced paired repetitions and process CPU alongside wall and allocated bytes, exact wire/body/headers/concurrent reads. No new hard cap. Qualification and representative normal performance required.


Exact original historical artifact sha256: c2a63a7032c2899dfd7db5ea345f3eceec923dee528faa59171f744dac720c41. Independent study or checkpoint; not a cumulative patch.

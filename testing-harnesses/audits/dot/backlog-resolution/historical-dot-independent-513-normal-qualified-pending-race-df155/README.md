# 513: native bounded LIST, preserve original buffered row loop
511 actual long-page alloc gain preserved but normal/short wall timing mixed after factoring row renderer. This successor preserves the exact original buffered row loop, no added call per row, only a large estimated page branch. The bounded helper retains identical row expressions and validated timestamp prepass. Same DF155 owner, independent from any other accepted audit patches. Actual additional long unescaped and mixed valid keys, six balanced paired repetitions and process CPU alongside wall and allocated bytes, exact wire/body/headers/concurrent reads. No new hard cap. Qualification and representative normal performance required.


Exact original historical artifact sha256: 53d43d15926287d9a0746372238e2100b17f0b329e4b71a9b487470d6a0db6e6. Independent study or checkpoint; not a cumulative patch.

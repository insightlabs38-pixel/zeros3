# MA3074 · Avoid comparator conversions that allocate on Go 1.27

MA3071 found that the straightforward generic alternatives allocated
48–512 bytes for ordinary and long keys, and often slowed down. Test
direct language comparisons, a portable eight-byte lexical probe using
one fixed stack word, and a narrow long-prefix gate. Retain the scalar
first-byte exit and no unsafe string or slice conversion. Reuse the
existing exact byte oracle and independent short/early/mid/equal/long
timing matrix, plus the unchanged scalar control. No production change
without native directory/list/overlay validation.

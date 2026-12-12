# MA2443: qualify one zero-copy grouped multipart prefix expression

Change only the construction of a common-prefix string to a view of the already prefix-matched immutable key. It preserves byte order, delimiter, page continuation, grouping, and lock behavior; no cache or aggregate selector is included. MA2437 is the method benchmark. Qualify independently on plain DF84/85 using exact stock-vs-patch cursor comparisons, existing signed range/grouped behavior, producer identity, targeted races and both Linux builds.

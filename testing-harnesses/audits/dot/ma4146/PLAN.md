# MA4146: replace unused short-frame hash head slots without changing hash width

[LR982](../lr982/README.md) establishes the upper bound from actual
pinned decoder inputs. Native compare the original head array, an
exact-key open-addressed table and a Go map. Test each both in
isolation and with the earlier history/ring/reader sizing factors.
A capped complete frame can populate fewer than span slots; table
loads at most half, zero is still the no-head position, and the full
22-bit bucket keys maintain identical match chains. Use only where
the upfront table size is smaller and leave larger / streamed /
restart cases on their existing representation. Measure exact full
compressed bytes and allocation/time across both genuine source
corpora, multiple frame lengths, concatenation and no-model controls.
Do not infer a serving default or any speedup from table capacity.

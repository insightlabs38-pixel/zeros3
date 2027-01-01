# DF253: compact vector indexes, codes of 1 to 8 bits with bounds that say what they are worth (section 16zz15, `zeros3 vectors index-build -kind quant`)

Contributor slot 2 of DF252-DF255; DF255 integrates and runs the gates. Pin research/next 7498f738 (DF248-DF251), engine blob c6317f4a. Candidate: see STATE.md.
Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Read: RaBitQ (2405.12497: estimator, bound, its 1.9 deviations and 4 bits of the question), of its extension to more bits (2409.09913) the abstract, ScaNN's loss (1908.10396, its weight at T = 0.2), Faiss' list of indexes, 16zz10-16zz13.
Nothing ported; the turn by signs and Hadamard steps follows the method of RaBitQ's library. Not run here, by assignment: fast, authority.

## Gap and choice
The graph of 16zz11 takes 185-1634 bytes a row of real vectors beside the rows, minutes to build a million, and cold hundreds of pages a question. Compared on real vectors, questions held out, before the
engine was written (code/proto.py, raw/proto.txt): share of the true 10 among the 20 best estimates, and the same when trained on another half of the distribution:
| | bytes | SIFT | GloVe | Fashion | NYTimes | trained elsewhere: SIFT, GloVe, Fashion, NYTimes |
|---|---|---|---|---|---|---|
| RaBitQ, 1 bit, per cell | D/8 + 8 | .801 | .530 | **.992** | **.733** | .683 .520 **.976 .713** |
| product quantization, per cell | D/8 (GloVe D/5) | .850 | .727 | .986 | .656 | **.731 .704** .897 .647 |
| anisotropic PQ (only the coding, not the codebook) | the same | - | .707 | - | .712 | - |
| RaBitQ, 4 bits | D/2 + 8 | **1.000** | **.998** | **1.000** | **.995** | not run |
- Per byte PQ is the better first look at low dimensions; it needs codebooks that go stale and a table lookup a byte. Taken: **signs to route (population counts), three more planes of the same code to refine.**
- RaBitQ's bound at 1.9 deviations was broken by 4-6% of rows, at 3 by 0.1-0.3%: it may choose what an approximate answer reads, and never prove that a row is not in an answer.

## What was built
- **Codec**: cells by k-means, the centres committed with the index (the codebook); per row signs, B-1 more planes, and the length of the code's error. Products are integers from bit planes.
- **Two bounds, kept apart**: *sure* (Cauchy-Schwarz on the stored error, what rounding took from the question, and float32) and *likely* (2 deviations). `Complete` uses the sure one alone and gives
  the rows' exact answer; anything else says it is approximate. Every distance shown is measured from the rows' own vectors (16zz10), which stay the authority. No collection is lossy.
- **Form**: routes and the rest of a cell are separate values, at most 1 MiB or 2048 rows each. Each names its codebook, its cell, and (the rest) the digest of its routes; a directory says rows and
  radius of each cell before it is read. Mixed codebooks, cells or generations, lengths, trailing bytes, NaN and impossible factors are refused (43 altered indexes).
- **Life**: a derived collection as those of 16zz7 and 16zz11 (forks, files, gc, owners, stages, transactions). A refresh reads the blocks of vectors that two generations do not share, and writes the
  cells of changed rows; equal rows and centres give equal bytes by any history. Centres are learnt again when rows double or halve, or lie 1.5 times as far off: the distribution changed.
- **In `zeros3 vectors`**: build with measured recall, query (approx, auto, with expressions), refresh by loads, status, check. Cells without a selected row do not count, so a filter that lies far off still finds rows.

## Results (raw/lab.txt; k = 10, warm, one thread; graph = 16zz11 on the same rows and host)
| rows, dimensions, metric | build: graph / quant | bytes a row: graph / quant | graph: recall at ms | quant: recall at ms |
|---|---|---|---|---|
| SIFT 100k x 128 l2sq | 16.2 / **1.5 s** | 209 / **86** | .996 at 0.74, .9997 at 1.53 | .996 at 0.51, **.9997 at 0.67** |
| GloVe 100k x 100 cosine | 19.6 / **1.1 s** | 192 / **86** | .861 at 0.75, .970 at 2.90 | .934 at 0.97, **.985 at 1.44** |
| NYTimes 60k x 256 cosine | 17.9 / **1.2 s** | 346 / **153** | .816 at 1.01, .966 at 4.94 | .837 at 1.10, **1.000 at 2.51** |
| Fashion 30k x 784 l2sq | 8.3 / **1.4 s** | 848 / **457** | .999 at 0.66 | .9997 at 0.53 |
| lastfm 100k x 65 ip | 8.7 / **1.5 s** | 185 / **90** | **.994 at 0.23**, 1.000 at 0.58 | .998 at 0.30, 1.000 at 0.39 |
| OpenAI 50k x 1536 cosine | 42.7 / **3.9 s** | 1634 / **817** | .979 at 2.22, .997 at 7.93 | .993 at 2.11, **.9997 at 3.58** |
| GloVe 1.07M x 100 cosine | 430 (*) / **12.6 s** | 269 (*) / **85** | .789 at 1.39, .882 at 3.51 (*) | .917 at 2.20, **.955 at 3.55** |

(*) DF249's own run on another sample of the set, same kind of host: not side by side.
- **The codes lose nothing that matters**: Faiss with whole vectors in as many cells finds .9945, .930 and .9985 at 64 cells, this finds .9945, .935 and .9995 (raw/judge.txt). What is missed lies in cells not read.
- Judged by Faiss through the released command, three sets, 200 questions each: distances within 3e-14 of their size, every answer that says complete is, filters hold.
- Cold, 64 cells against the graph at effort 80: GloVe 7.7 against 22 ms (.93, .86), NYTimes 10.6 against 25 (.87, .82), OpenAI 22 against 25 (.995, .98), SIFT 5.8 against 9.9 (1.0, .99); Fashion at 16 cells is even.
  Since then pages are asked for together: another 20-30% less at 64 cells and more on GloVe and NYTimes, less on OpenAI.
- **Bits** (GloVe, 128 cells, same recall): 1 bit 30 bytes a row and 2.96 ms, for 1071 rows are measured; 2: 54, 1.55; 3: 70, 1.31; 4: 86, 1.44; 8: 150, 1.38. At 1536 dimensions **1 bit does it alone: 232 bytes, .993 at 1.97 ms**.
- Refresh, +20 -10 rows: 11-13 ms and 0.8-1.0 MB (SIFT), 47 ms and 3.2 MB (OpenAI), 33-38 ms and 2.8 MB (1M). After 10% new and 5% dead rows recall is within .006 of an index built again.

## Negatives and limits
- **A complete answer by codes is rarely worth it in memory**: 6-20 times slower than an approximate one. Sure bounds leave nearly every code to be looked at, then 40-770 rows are read. It beats the exact way on OpenAI
  (35-42 against 54 ms, whose vectors are more than the cache of blocks holds), is even on lastfm (1.7 ms), and loses on the others. Cold it wins on OpenAI (95 against 149 ms) and lastfm (13 against 15), not elsewhere.
- At 30,000-100,000 rows of few dimensions the exact way on four cores takes 1.6-7 ms: an index saves little there. The graph is as good or better at low effort (lastfm, islands at .97, SIFT at .98).
- **Small refreshes write whole cells**, 5-20 times what the graph's tail does (DF249: 152-247 KB). A tail would mend it; that is DF254's ground, and was left.
- Rows of 65 or 100 dimensions are padded to 128. Sets of halves that are copies (dups) need 64 cells for .989.
- The number of cells was chosen on four of the eight sets, the deviations on two; the others are held out. A question from elsewhere than the rows was not measured apart: auto asks wider, as in 16zz13.
- Cold means without this store's memory, not the system's. Remote packs were not measured. Bounds rest on float64 without fused steps; other machines were not run.
- **Sparse vectors get no new coding** (code/sparse.py, raw/sparse.txt): Elias-Fano lists take .97, .82 and 1.31 bytes an element after deflate, the varint gaps of 16zz10 .95, .79 and 1.15. An inverted index would be
  worth more: with weights rounded up to 8 bits a question adds up 5-11% of all elements and measures 11 rows to miss nothing. A model in Python, not built; it must not be made dense for it.

## Proof
7 tests and a fuzz target against a model that shares no code with the section, with 28 existing tests of the changed paths, both modes, 68 s (raw/tests.txt); race. Bounds are checked for rows and questions made to break them: the likely one
breaks there, the sure one never. 31 of 31 planted defects caught (raw/defects.txt); of the first round 12 were missed, mostly because one check hid another, and the tests were extended.

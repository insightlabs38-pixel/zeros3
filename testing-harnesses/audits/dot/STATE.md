# ZeroS3 Dot research state

- MA44 closed EFFECTIVE, 2026-12-05T06:43:05Z. Closed DF39 body-record scope 80004–81496. Large native metadata marshal/parse allocations fell 81.4%/76.2% on the isolated 8,192-piece case, with exact canonical bytes. 600 exact cursor ranges, legacy/grouped lifecycle, two-client 48 signed operations, race, standalone. Selected reference proof includes optional enum no-benefit control; see MA44/README.md.
- Last MA43 cc235c57c92d218e3a22519d93543796a20384e8, exact xdelta. Last LR30 0d7138c4d0dac45ca26e0e584fa729c63cdbdb6a.
- Next LR31: exact compact chunk-prefix / piece-offset search (random first lookup separated from cursor-assisted reads), not locator or journal design. See MA44/NEXT.md. Recheck development close before choosing pin; DF40 was active in seal work.

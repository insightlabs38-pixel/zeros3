# MA1091: warmed exact traced Brotli attribution

On both actual 315-page producer files, bounded output pre-sizing by itself used **43% fewer allocated bytes** in all repeated trace-only lanes. Aligned raw spans alone used **~10% fewer**. Together they used **~53% fewer**, stable across all ten rounds, and took less process CPU in nine of ten comparisons. CPU controls include one ~4× unchanged spike; quote allocation, not a general throughput promise.

Overlap-copy alone did not reduce allocation on these producer pages and is not selected. Every timed trace shape matched; full traced output/commands and exact compressed replay were already checked in MA1087. These are direct decode results: MA1087's entire Analyze stage still mixes producer re-encoding and could not establish the same aggregate gain. The independent MA1094 clean patch will validate archived and signed paths.

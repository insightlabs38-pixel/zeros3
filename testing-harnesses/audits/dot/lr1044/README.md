# LR1044: fast-case coverage before word-level XML escaping

[Lemire's 2026 string-escaping talk](https://lemire.github.io/talks/2026/amsterdam/amsterdam2026.pdf#page=24)
classifies a short group of bytes together and copies an ordinary
span in one append. [Gareau and Lemire's late-2026 stream parser](https://www.jaelgareau.com/fr/publication/gareau_lemire-vldb26/paper.pdf)
uses separate fast classification and parsing stages; because it
also reports padded-input copy overhead, parse-only throughput
cannot transfer to our whole signed response. [Forgiving Base64,
Oct 2026](https://arxiv.org/abs/2610.17406), likewise separates
clean blocks from exceptions, but its input language is different
from the strict base64url token used here. No decoder is ported.

The portable ZeroS3 test uses 8 ordinary ASCII byte lanes and
leaves every exception on the current exact XML path. The Python
control prices eligibility and successfully skipped bytes using
actual archive member paths from MA4318, plus mixed controls.
Counts are model-only, not CPU or object-key prevalence; bytewise
fallback here does not skip UTF-8 continuation bytes as Go does.
A long-key synthetic win does not imply enough eligible real keys
or a whole-request speedup. MA4330 performs the native checks.

At the conservative 64-byte switch, neither source archive has an
eligible key. At 32 bytes there are 686 curl and 172 nginx paths;
25,160 and 6,264 key bytes fit skipped ordinary words. This is a
scope observation, not reason to lower the native threshold.

# DF135-I2: actual constructed-reference column-bank economics

**Independent format prototype, held default/native promotion.** Exact owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e`; engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. Unit065 established actual selected reference codec economics on four authentic structured collections. This pass is a separate solution: replacing repeated per-column Huffman table headers with five pack-local shared tables, one for each native static block column. Both experimental source files are retained, including a complete format prototype within test code. No production reader/writer changes.

The actual native reference chooser and selected relative-record payloads determine the experiment. Pages and relative programs form separately trained banks; even-indexed rows train, odd-indexed rows are untouched holdout. The native static parser generates five exact columns and the existing three raw streams. The prototype codes a column using its shared canonical codes only if its actual bytes plus new discriminator/varint are shorter than its existing native static column. Unknown symbols take incumbent coding. A candidate record pays a bank identifier/discriminator and chooses native incumbent if cheaper. All encoded bank bytes and a separate conservative 96-byte framing/index/lifetime allowance are charged **only** to the held-out rows; no free training-side amortization. Serialized bank code lengths are parsed back and the lookup tables rebuilt using the existing native validation logic. The final lab block decoder reconstructs complete selected static blocks via the native sequence executor, not merely checks estimated bits. Every page's exact digest and entire program/plaintext bytes match.

## Held-out actual reference data

Numbers exclude common relative-program length prefixes from both sides and common pack framing. No whole-pack or storage-device allocation claim.

| Cohort | Class | Incumbent payload | Independent static | Shared (with full bank charge) |
|---|---|---:|---:|---:|
| cert-manager CRDs | pages | 48,297 | 47,491 | 47,247 |
| | programs | 19,511 | 19,459 | 18,578 |
| CLDR dates | pages | 147,882 | 137,539 | 133,918 |
| | programs | 326,137 | 323,033 | 298,202 |
| FormatJS locale | pages | 519,890 | 477,330 | 474,998 |
| | programs | 2,160,783 | 2,110,443 | 2,055,065 |
| Prometheus CRDs | pages | 98,937 | 96,322 | 95,084 |
| | programs | 88,935 | 88,247 | 83,218 |

Actual relative programs save 4.8–8.6% against incumbent, or 2.6–7.7% against separately coded static. The 252–311-byte bank costs are fully counted. The first and second isolated runs agreed on exact sizes, before the second prototype replaced the estimated bank overhead by actual serialized bytes.

## Time and policy

Four rotated paired selected-column trials generally reduce small-column decode setup; full-block decoder matters more. Four rotated three-arm trials on the same winning rows (existing reference raw/DEFLATE, native static, prototype shared) give:

| Cohort | Class | Median incumbent/static/shared full decode, ms |
|---|---|---:|
| cert-manager | pages | 1.311 / 1.034 / 1.531 |
| | programs | 0.203 / 0.216 / 0.235 |
| CLDR | pages | 3.061 / 3.949 / 3.722 |
| | programs | 2.515 / 3.805 / 3.165 |
| FormatJS | pages | 24.205 / 21.826 / 16.351 |
| | programs | 10.647 / 13.416 / 14.169 |
| Prometheus | pages | 1.191 / 1.278 / 1.469 |
| | programs | 0.578 / 0.732 / 1.097 |

No arbitrary promotion on byte gain alone: selected relative-program full decodes still lose to incumbent in all four cohorts, despite improved small column metadata/setup. Actual FormatJS reference-page result is attractive and deserves a narrower read/storage policy test. The prototype currently uses a one-stream shared column (native independently coded large arrays use four); train/holdout bank splits cannot be changed after observing the data. A prospective variation with four-way shared large-column decode, and independent compressed-member and evolving locale collections, is the next discriminator. A native packed-bank record would still require feature version, exact lifetime/repair/offload proof, placement economics and complete pack read qualification. Do not adopt a format solely from these test results.

All inputs are the exact corpus manifests in unit065, hashes copied here. Independent component prototype and complete block prototype both pass; reproduce with `ZEROS3_REF65_STRUCTURED` pointing to those complete data directories and run the respective named test with the pinned engine. Existing native 064–065 experiments remain separate.

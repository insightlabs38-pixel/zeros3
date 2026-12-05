# Patch manifest

- Engine pin: 0b19341d42fc7d41d35b5f1b88e9794040a7d427, actual source 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187.
- Qualified patch ce27ca61c8df761dbe8d03248a685bcb0daa986bd5e17df6502affa7d17c2672; reconstructed source c9befdde194cca0eed218f9e20fd9c25b862faae0e9585a1d604679e7c3f6a8c. git apply --check then apply and compare were exact.
- Comparator 7ba0dc1870009f58575d852410dcc0a09b138230104580ac693b9820be13956f is independent on the same DF41 base. Do not stack it.
- Targets: repPQRecipe.Marshal, repPQParseRecipe, repPQparseRecipeParts, repPQparsePageHeaderInto, repSCparquetRecipe, repSCParquetRangeTo and Decode/Expand wrappers. No format change, default authentication change, production branch changes, or integration with an untested sequence of other patch artifacts.

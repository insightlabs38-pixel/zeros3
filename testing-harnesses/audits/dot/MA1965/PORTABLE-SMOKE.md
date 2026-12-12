# Fresh manifest patch preparation

From only pinned DF79 and audit commit
e07b53f6bf5dd71ef4d0d3e4a3db3fc83f46e578, the published
`manifest --prepare-only` runner reproduced exact engine
87a3e6821d8406cc9f2add113a9746e7111c86fb with zero fuzz.
This was a preparation check, not a repeat of native tests.

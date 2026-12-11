from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr495/src/lr495_corpus_test.go').read_text().replace('lr495Corpus','ma1436Corpus').replace('LR495_INPUT','MA1436_INPUT')
(p/'src/ma1436_corpus_test.go').write_text(s)

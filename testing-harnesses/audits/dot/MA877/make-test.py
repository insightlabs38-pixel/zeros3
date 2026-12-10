from pathlib import Path
s=Path("ma866/source/ma866_test.go").read_text().replace("MA866","MA877")
s=s.replace('"os"','"os"\n "reflect"')
s=s.replace('"wide_snappy"}','"wide_snappy", "rocksdb-zstd", "curl_curl-8_15_0_4096", "curl_curl-8_15_0_16384", "jq_jq-1.7_4096", "jq_jq-1.7_16384", "nginx_release-1.28.0_4096", "nginx_release-1.28.0_16384"}')
needle="raw, typed, e := repSCparseSSTRecipe(c)\n\t\t\tmustOK(t, e)"
assert s.count(needle)==1
s=s.replace(needle,needle+'''
   split,err:=repSSParseRecipeParts(c.Rep.Recipe,c.Rep.Members,repStructuredSSTLimits())
   mustOK(t,err)
   if !reflect.DeepEqual(split,typed) {t.Fatal("separately stored recipe components differ from assembled parse")}
''',1)
Path("ma877/source/ma877_test.go").write_text(s)
p=Path("ma870/source/ma870_test.go").read_text().replace("MA870","MA877")
p=p.replace('"wide_snappy", "rocksdb_lz4hc_small"','"jq_jq-1.7_16384", "rocksdb_lz4hc_small"')
Path("ma877/source/ma877_signed_test.go").write_text(p)

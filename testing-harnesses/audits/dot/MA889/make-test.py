from pathlib import Path
s=Path("ma881/src/ma881_test.go").read_text().replace("ma881","ma889").replace("MA881","MA889")
s=s.replace("TestMA889NativeSSTFramingWithoutKeyCopies","TestMA889NativeSSTPredictorScratch")
s=s.replace("ma889Keyless","ma889NoCopyCalls").replace("ma889Sharedless","ma889ScratchCalls")
s=s.replace('(arm == 3 && table != digest)','false')
a=s.index('[]string{"wide_plain"');b=s.index('} {',a)
s=s[:a]+'''[]string{"wide_snappy","curl_curl-8_15_0_4096","jq_jq-1.7_16384","nginx_release-1.28.0_16384"'''+s[b:]
assert "TestMA889NativeSSTPredictorScratch" in s
Path("ma889/src/ma889_native_test.go").write_text(s)

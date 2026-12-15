#!/bin/bash
# fetch.sh: download the DF111 corpus (F-Droid APKs, NuGet packages) into $W/dl and extract DEX/DLL files into $W/corpus.
set -u
W=${W:-/tmp/df111}; mkdir -p $W/dl/apk $W/dl/nupkg
cd $W/dl/apk
python3 -I - "$W" <<'PY' > urls.txt
import json,sys
d=json.load(open(sys.argv[1]+'/dl/idx/index-v1.json'))
for p in ['org.fdroid.fdroid','com.fsck.k9','eu.faircode.netguard','org.connectbot','org.kde.kdeconnect_tp','net.gsantner.markor','de.danoeh.antennapod']:
  for x in d['packages'][p]:
    print(p, x['versionName'].replace(' ','_'), 'https://f-droid.org/repo/'+x['apkName'])
PY
while read p v u; do f=$p-$v.apk; [ -s $f ] || curl -sSfL -o $f "$u" || echo "FAIL $u"; done < urls.txt
cd $W/dl/nupkg
for pv in newtonsoft.json/13.0.1 newtonsoft.json/13.0.2 newtonsoft.json/13.0.3 serilog/3.1.0 serilog/3.1.1 serilog/4.0.0 \
  dapper/2.1.24 dapper/2.1.28 dapper/2.1.35 nodatime/3.1.9 nodatime/3.1.10 nodatime/3.1.11 \
  microsoft.extensions.primitives/8.0.0 microsoft.extensions.primitives/9.0.0 microsoft.extensions.primitives/9.0.1; do
  p=${pv%/*}; v=${pv#*/}; f=$p.$v.nupkg; [ -s $f ] || curl -sSfL -o $f https://api.nuget.org/v3-flatcontainer/$p/$v/$f || echo "FAIL $pv"; done
echo FETCHED

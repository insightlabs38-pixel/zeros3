#!/bin/bash
# fetch2.sh: longer held-out histories (F-Droid archive APKs, NuGet packages) into $W/dl/{apk2,nupkg2}.
set -u
W=${W:-/tmp/df111}; cd $W/dl
python3 -I - <<'PY' > apk2/urls.txt
import zipfile,json
d=json.loads(zipfile.ZipFile('archive-index-v1.jar').read('index-v1.json'))
for p,n in [('de.marmaro.krt.ffupdater',10),('org.kde.kdeconnect_tp',8),('net.gsantner.markor',8)]:
  seen=set()
  for x in d['packages'][p]:
    if x['versionName'] in seen: continue
    if x.get('nativecode') and len(x['nativecode'])<4: continue
    seen.add(x['versionName']); print(p,x['versionName'].replace(' ','_'),'https://f-droid.org/archive/'+x['apkName'])
    if len(seen)==n: break
PY
cd apk2; while read p v u; do f=$p-$v.apk; [ -s $f ] || curl -sSfL -o $f "$u" || echo "FAIL $u"; done < urls.txt
cd ../nupkg2
for v in 2.1.21 2.1.24 2.1.28 2.1.33 2.1.35 2.1.37 2.1.42 2.1.44 2.1.66 2.1.72; do f=dapper.$v.nupkg; [ -s $f ] || curl -sSfL -o $f https://api.nuget.org/v3-flatcontainer/dapper/$v/$f; done
for v in 3.2.0 3.2.1 3.2.2 3.2.3 3.2.4 3.2.5 3.3.0 3.3.1 3.3.2 3.3.3; do f=nodatime.$v.nupkg; [ -s $f ] || curl -sSfL -o $f https://api.nuget.org/v3-flatcontainer/nodatime/$v/$f; done
echo FETCHED

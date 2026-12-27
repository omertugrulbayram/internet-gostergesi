#!/bin/bash
# Gerçek bir Mac'te uçtan uca deneme: imza → kurulum → arka plan süreci → ölçüm → kaldırma.
# Kullanım: gercek-mac.sh <InternetGostergesi-Mac.zip>   (uygulamayı bu Mac'e kurar ve sonunda kaldırır)
set -uo pipefail
ZIP=$1; ADRES=http://localhost:47817; KOKEN="Origin: $ADRES"; HATA=0
AJAN="gui/$(id -u)/com.internetgostergesi.arka"; UYG="$HOME/Applications/İnternet Göstergesi.app"; VERI="$HOME/Library/Application Support/InternetGostergesi"
tamam(){ echo "  ✅ $1"; }; olmadi(){ echo "  ❌ $1"; HATA=1; }
dene(){ local ne=$1; shift; if "$@" >/tmp/cikti 2>&1; then tamam "$ne"; else olmadi "$ne"; sed 's/^/     /' /tmp/cikti; fi; }
al(){ curl -s -m 5 "$ADRES/veri" | python3 -c "import json,sys; d=json.load(sys.stdin); print($1)"; }
bekle(){ for _ in $(seq 1 60); do eval "$1" >/dev/null 2>&1 && return 0; sleep 0.5; done; return 1; }

echo "macOS $(sw_vers -productVersion) $(uname -m)"
IS=$(mktemp -d); ditto -x -k "$ZIP" "$IS"; APP="$IS/InternetGostergesi.app"; EXE="$APP/Contents/MacOS/InternetGostergesi"
echo "Paket"
dene "imza geçerli" codesign --verify --deep --strict --verbose=2 "$APP"
dene "çalıştırma izni duruyor" test -x "$EXE"
dene "iki işlemci de içinde" lipo "$EXE" -verify_arch arm64 x86_64
dene "Info.plist düzgün" plutil -lint "$APP/Contents/Info.plist"

echo "Kurulum"
"$EXE" >/tmp/kurulum.log 2>&1 &
bekle "curl -sf -m 2 $ADRES/canli" && tamam "kurulum ekranı açıldı" || { olmadi "kurulum ekranı açılmadı"; cat /tmp/kurulum.log; exit 1; }
[ "$(al "d['durum']['platform'],d['durum']['kurulu']")" = "mac False" ] && tamam "kurulu değil diye görünüyor" || olmadi "durum yanlış"
KOD=$(curl -s -m 30 -o /tmp/kur.txt -w '%{http_code}' -H "$KOKEN" -d '{"ad":"Deneme","ag":"Ev interneti","acilis":true,"paket":{"paket":500,"yenilenme":15,"sinirsiz":false,"kisiler":[]}}' $ADRES/kur)
[ "$KOD" = 200 ] && tamam "kur isteği kabul edildi" || { olmadi "kur: $KOD $(cat /tmp/kur.txt)"; netstat -rn -f inet | head -8; arp -an | head -5 | sed -E 's/([0-9a-f]{1,2}:){3}/xx:xx:xx:/'; exit 1; }
bekle "[ \"\$(al \"d['durum']['kurulu']\")\" = True ]" && tamam "arka plan süreci devraldı" || { olmadi "arka plan süreci başlamadı"; launchctl print "$AJAN" | head -40; cat "$VERI/hata.log"; exit 1; }
dene "launchd ajanı yüklü" launchctl print "$AJAN"
dene "kurulu kopyanın imzası geçerli" codesign --verify --deep --strict "$UYG"
[ "$(al "d['durum']['acilis']")" = True ] && tamam "açılışta başlayacak" || olmadi "açılış ayarı"

echo "Ölçüm"
olcu(){ al "sum(g['i'] for a in d['depo']['aglar'].values() for g in a.values())"; }
ham(){ echo "$(netstat -ibn -I en0 | awk '$3 ~ /^<Link#/ {print $(NF-4)}') bayt, açılış $(sysctl -n kern.boottime | sed -E 's/.*sec = ([0-9]+),.*/\1/')"; }
sleep 22; ONCE=$(olcu); HAM1=$(ham); INEN=0
for U in 'https://speed.cloudflare.com/__down?bytes=60000000' https://dl.google.com/go/go1.24.0.darwin-arm64.tar.gz; do
  read -r KOD BOY <<< "$(curl -sL -m 90 -o /dev/null -w '%{http_code} %{size_download}' "$U")"; echo "  ℹ️ indirme: $KOD, $BOY bayt"; INEN=$((INEN+BOY))
  [ $INEN -ge 50000000 ] && break
done
INEN=$((INEN/1000000)); BAS=$SECONDS; ARTIS=0
while [ $((SECONDS-BAS)) -lt 90 ]; do SONRA=$(olcu); ARTIS=$(( (SONRA-ONCE)/1000000 )); [ $ARTIS -ge $INEN ] && break; sleep 2; done
echo "  ℹ️ kart: önce $HAM1 | sonra $(ham)"
if [ $INEN -lt 50 ]; then olmadi "deneme dosyası indirilemedi, ölçüm sınanamadı"
elif [ $ARTIS -ge $INEN ] && [ $ARTIS -le $((INEN+60)) ]; then tamam "$INEN MB indirildi, gösterge $((SECONDS-BAS)) sn içinde $ARTIS MB saydı"
else olmadi "$INEN MB indirildi, gösterge $ARTIS MB saydı"; python3 -c "import json; print('    ', json.load(open('$VERI/veri.json'))['son'])"; fi
[ "$(al "d['durum']['bagli']")" = "Ev interneti" ] && tamam "ağ modemden tanındı" || olmadi "ağ tanınmadı: $(al "d['durum']['bagli']")"
sleep 45; PROG=$(al "', '.join(sorted({u['id'] for a in d['depo']['aglar'].values() for g in a.values() for u in g['uyg']}))"); echo "  ℹ️ programlar: ${PROG:-yok}"
case "$PROG" in *M-*) olmadi "program adında bozuk harf var";; *"İnternet Göstergesi"*) tamam "Türkçe program adı düzgün";; "") olmadi "hiç program görülmedi";; esac
echo "  ℹ️ nettop örneği:"; nettop -P -L 1 -x -t wifi -t wired -J bytes_in,bytes_out 2>&1 | head -4 | sed 's/^/     /'
echo "  ℹ️ yerel ağ izni: $(al "d['durum']['izin']")"

echo "Güncelleme"
# Sahte sürüm sunucusu: uygulama güncellemeyi GitHub yerine buradan alır.
Y=$(mktemp -d); python3 -m http.server 8099 --bind 127.0.0.1 --directory "$Y" >/dev/null 2>&1 & SUNUCU=$!; disown; BAS=$SECONDS
bekle "curl -sf -m 2 http://127.0.0.1:8099/" && echo "  ℹ️ sahte sunucu $((SECONDS-BAS)) sn'de açıldı" || olmadi "sahte sunucu açılmadı"
PL="$HOME/Library/LaunchAgents/com.internetgostergesi.arka.plist"
/usr/libexec/PlistBuddy -c "Add :EnvironmentVariables dict" -c "Add :EnvironmentVariables:INTERNETGOSTERGESI_GUNCEL string http://127.0.0.1:8099/son.json" "$PL"
launchctl bootout "$AJAN"; bekle "launchctl bootstrap gui/$(id -u) '$PL'"; launchctl kickstart "$AJAN"; bekle "[ \"\$(al \"d['durum']['kurulu']\")\" = True ]"
yayin(){ cp "$1" "$Y/y.zip"; echo "{\"tag_name\":\"v99.0.0\",\"assets\":[{\"name\":\"InternetGostergesi-Mac.zip\",\"digest\":\"sha256:${2:-$(shasum -a 256 "$1" | cut -d' ' -f1)}\",\"browser_download_url\":\"http://127.0.0.1:8099/y.zip\"}]}" > "$Y/son.json"; }
iste(){ curl -s -m 60 -H "$KOKEN" -d '' "$ADRES/$1" | python3 -c "import json,sys; print(json.load(sys.stdin)['$2'])"; }
dosya(){ stat -f %i "$UYG/Contents/MacOS/InternetGostergesi"; }
ONCEKI=$(dosya); yayin "$ZIP" 0000000000000000000000000000000000000000000000000000000000000000
C=$(curl -s -m 30 -H "$KOKEN" -d '' "$ADRES/guncel"); case "$C" in *'"yeni":"99.0.0"'*) tamam "yeni sürümü gördü";; *) olmadi "yeni sürümü görmedi: $C"; tail -5 "$VERI/hata.log";; esac
C=$(iste guncelle hata); case "$C" in *"dosya bozuk"*) [ "$(dosya)" = "$ONCEKI" ] && tamam "özeti tutmayan dosyayı kurmadı" || olmadi "dosya değişmiş";; *) olmadi "bozuk dosya: $C";; esac
B=$(mktemp -d); ditto -x -k "$ZIP" "$B"; echo x >> "$B/InternetGostergesi.app/Contents/Resources/simge.icns"; (cd "$B" && zip -qry b.zip InternetGostergesi.app); yayin "$B/b.zip"
C=$(iste guncelle hata); case "$C" in *imza*) [ "$(dosya)" = "$ONCEKI" ] && tamam "imzası bozuk sürümü kurmadı" || olmadi "dosya değişmiş";; *) olmadi "imzası bozuk: $C";; esac
yayin "$ZIP"; BAS1=$(al "d['durum']['basladi']"); C=$(iste guncelle hata); [ -z "$C" ] && tamam "güncelledi" || { olmadi "güncelleme: $C"; cat "$VERI/hata.log"; }
bekle "[ \"\$(al \"d['durum']['kurulu'] and d['durum']['basladi']!=$BAS1\")\" = True ]" && tamam "yeni süreç devraldı" || { olmadi "yeni süreç başlamadı"; launchctl print "$AJAN" | head -40; }
[ "$(dosya)" != "$ONCEKI" ] && tamam "dosya değişti" || olmadi "dosya aynı kalmış"
dene "güncellenen kopyanın imzası geçerli" codesign --verify --deep --strict "$UYG"
[ "$(al "d['ayar']['ad'],d['ayar']['ortak']['paket']")" = "Deneme 500" ] && tamam "ayarlar duruyor" || olmadi "ayarlar: $(al "d['ayar']")"
[ ! -e "$UYG.yeni" ] && [ ! -e "$UYG.eski" ] && tamam "geçici klasör kalmadı" || olmadi "geçici klasör kaldı"
kill $SUNUCU

echo "Yeniden açma ve kaldırma"
launchctl kickstart -k "$AJAN"; bekle "[ \"\$(al \"d['durum']['kurulu']\")\" = True ]"; sleep 2
[ "$(al "sum(g['i'] for a in d['depo']['aglar'].values() for g in a.values())")" -ge "$SONRA" ] && tamam "yeniden başlayınca kayıt duruyor" || olmadi "kayıt kayboldu"
curl -s -m 5 -H "$KOKEN" -d '' $ADRES/kaldir >/dev/null
bekle "! launchctl print $AJAN" && tamam "ajan durdu" || olmadi "ajan hâlâ çalışıyor"
[ ! -e "$UYG" ] && [ ! -e "$VERI" ] && [ ! -e "$HOME/Library/LaunchAgents/com.internetgostergesi.arka.plist" ] && tamam "geride dosya kalmadı" || olmadi "geride dosya kaldı"
exit $HATA

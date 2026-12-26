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
KOD=$(curl -s -m 30 -o /tmp/kur.txt -w '%{http_code}' -H "$KOKEN" -d '{"ad":"Deneme","ag":"Yurt interneti","acilis":true}' $ADRES/kur)
[ "$KOD" = 200 ] && tamam "kur isteği kabul edildi" || { olmadi "kur: $KOD $(cat /tmp/kur.txt)"; netstat -rn -f inet | head -8; arp -an | head -5 | sed -E 's/([0-9a-f]{1,2}:){3}/xx:xx:xx:/'; exit 1; }
bekle "[ \"\$(al \"d['durum']['kurulu']\")\" = True ]" && tamam "arka plan süreci devraldı" || { olmadi "arka plan süreci başlamadı"; launchctl print "$AJAN" | head -40; cat "$VERI/hata.log"; exit 1; }
dene "launchd ajanı yüklü" launchctl print "$AJAN"
dene "kurulu kopyanın imzası geçerli" codesign --verify --deep --strict "$UYG"
[ "$(al "d['durum']['acilis']")" = True ] && tamam "açılışta başlayacak" || olmadi "açılış ayarı"

echo "Ölçüm"
sleep 22; ONCE=$(al "sum(g['i'] for a in d['depo']['aglar'].values() for g in a.values())")
curl -s -m 60 -o /dev/null 'https://speed.cloudflare.com/__down?bytes=60000000'; sleep 24
SONRA=$(al "sum(g['i'] for a in d['depo']['aglar'].values() for g in a.values())"); ARTIS=$(( (SONRA-ONCE)/1000000 ))
[ $ARTIS -ge 55 ] && [ $ARTIS -le 120 ] && tamam "60 MB indirildi, gösterge $ARTIS MB saydı" || { olmadi "60 MB indirildi, gösterge $ARTIS MB saydı"; netstat -ibn -I en0 | head -3 | sed -E 's/([0-9a-f]{2}:){3}/xx:xx:xx:/'; }
[ "$(al "d['durum']['bagli']")" = "Yurt interneti" ] && tamam "ağ modemden tanındı" || olmadi "ağ tanınmadı: $(al "d['durum']['bagli']")"
sleep 45; PROG=$(al "', '.join(sorted({u['id'] for a in d['depo']['aglar'].values() for g in a.values() for u in g['uyg']}))"); echo "  ℹ️ programlar: ${PROG:-yok}"
case "$PROG" in *M-*) olmadi "program adında bozuk harf var";; *"İnternet Göstergesi"*) tamam "Türkçe program adı düzgün";; "") olmadi "hiç program görülmedi";; esac
echo "  ℹ️ nettop örneği:"; nettop -P -L 1 -x -t wifi -t wired -J bytes_in,bytes_out 2>&1 | head -4 | sed 's/^/     /'
echo "  ℹ️ yerel ağ izni: $(al "d['durum']['izin']")"

echo "Yeniden açma ve kaldırma"
launchctl kickstart -k "$AJAN"; bekle "[ \"\$(al \"d['durum']['kurulu']\")\" = True ]"; sleep 2
[ "$(al "sum(g['i'] for a in d['depo']['aglar'].values() for g in a.values())")" -ge "$SONRA" ] && tamam "yeniden başlayınca kayıt duruyor" || olmadi "kayıt kayboldu"
curl -s -m 5 -H "$KOKEN" -d '' $ADRES/kaldir >/dev/null
bekle "! launchctl print $AJAN" && tamam "ajan durdu" || olmadi "ajan hâlâ çalışıyor"
[ ! -e "$UYG" ] && [ ! -e "$VERI" ] && [ ! -e "$HOME/Library/LaunchAgents/com.internetgostergesi.arka.plist" ] && tamam "geride dosya kalmadı" || olmadi "geride dosya kaldı"
exit $HATA

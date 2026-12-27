# Temiz bir Windows'ta uçtan uca deneme: kurulum -> arka plan -> sayfa -> kaldırma.
# Yalnız GitHub'ın geçici makinesi için: uygulamayı kurar ve verisiyle birlikte kaldırır.
param([Parameter(Mandatory)][string]$Setup)
$ErrorActionPreference = 'Stop'; $ProgressPreference = 'SilentlyContinue'
$kurulu = "$env:LOCALAPPDATA\Programs\InternetGostergesi\InternetGostergesi.exe"; $veri = "$env:LOCALAPPDATA\InternetGostergesi"
if (-not $env:GITHUB_ACTIONS -and ((Test-Path $kurulu) -or (Test-Path $veri))) { throw 'Bu bilgisayarda gösterge kurulu, deneme kaydını silerdi.' }
$adres = 'http://localhost:47817'; $koken = @{ Origin = $adres }; $script:hata = 0
function Test-Adim($ne, $kosul) { if ($kosul) { "  [tamam] $ne" } else { "  [HATA]  $ne"; $script:hata = 1 } }
function Get-Veri { Invoke-RestMethod "$adres/veri" -TimeoutSec 10 }
function Wait-Icin([scriptblock]$k) { foreach ($i in 1..60) { try { if (& $k) { return $true } } catch {}; Start-Sleep -Milliseconds 500 }; $false }
(Get-CimInstance Win32_OperatingSystem).Caption
# Sahte sürüm sunucusu: uygulama güncellemeyi GitHub yerine buradan alır.
$yayin = Join-Path $env:TEMP 'gosterge-yayin'; New-Item -ItemType Directory -Force $yayin | Out-Null
$env:INTERNETGOSTERGESI_GUNCEL = 'http://127.0.0.1:8099/son.json'
$sunucu = Start-Process python '-m', 'http.server', '8099', '--bind', '127.0.0.1', '--directory', $yayin -PassThru -WindowStyle Hidden
function Set-Yayin([byte[]]$icerik, $ozet) {
  [IO.File]::WriteAllBytes("$yayin\y.exe", $icerik); if (-not $ozet) { $ozet = (Get-FileHash "$yayin\y.exe").Hash.ToLower() }
  @{ tag_name = 'v99.0.0'; assets = @(@{ name = 'InternetGostergesi-Setup.exe'; digest = "sha256:$ozet"; browser_download_url = 'http://127.0.0.1:8099/y.exe' }) } | ConvertTo-Json -Depth 4 | Set-Content "$yayin\son.json" -Encoding utf8NoBOM
}
function Send-Istek($yol) { Invoke-RestMethod "$adres/$yol" -Method Post -Headers $koken -TimeoutSec 60 }
Start-Process $Setup
Test-Adim 'kurulum ekranı açıldı' (Wait-Icin { -not (Get-Veri).durum.kurulu })
$ag = @((Get-Veri).durum.bagli, 'Ev interneti') | Where-Object { $_ } | Select-Object -First 1
$istek = @{ ad = 'Deneme'; ag = $ag; acilis = $true; izin = $true; paket = @{ paket = 500; yenilenme = 15; sinirsiz = $true; kisiler = @() } } | ConvertTo-Json -Depth 4
Invoke-RestMethod "$adres/kur" -Method Post -Headers $koken -Body ([Text.Encoding]::UTF8.GetBytes($istek)) -TimeoutSec 60 | Out-Null
Test-Adim 'arka plan süreci devraldı' (Wait-Icin { (Get-Veri).durum.kurulu })
$v = Get-Veri; $p = $v.ayar.ortak
Test-Adim 'ad ve ağ kaydedildi' ($v.ayar.ad -eq 'Deneme' -and $v.ayar.superbox[0] -eq $ag)
Test-Adim 'kurulumdaki paket kaydedildi' ($p.paket -eq 500 -and $p.yenilenme -eq 15 -and $p.sinirsiz -eq $true -and $p.an -eq 1)
Test-Adim 'açılışta başlayacak' $v.durum.acilis
Test-Adim 'güvenlik duvarı izni var' $v.durum.izin
Test-Adim 'Programlar listesinde' (Test-Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\InternetGostergesi')
Test-Adim 'yabancı site okuyamıyor' ((curl.exe -s -o NUL -w '%{http_code}' -H 'Origin: https://ornek.com' "$adres/veri") -eq '403')
Test-Adim 'kayıtlar okundu' (Wait-Icin { $d = Get-Veri; -not $d.okuyor -and $d.depo.okundu })
$d = (Get-Veri).depo; "  bilgi: $(@($d.aglar.PSObject.Properties).Count) ağ, $(@($d.hatalar).Count) okuma hatası"
'Güncelleme'
$asil = [IO.File]::ReadAllBytes($kurulu); $once = (Get-FileHash $kurulu).Hash
Set-Yayin $asil ('0' * 64)
Test-Adim 'yeni sürümü gördü' ((Send-Istek 'guncel').yeni -eq '99.0.0' -and (Get-Veri).durum.yeni -eq '99.0.0')
$y = Send-Istek 'guncelle'; Test-Adim "özeti tutmayan dosyayı kurmadı ($($y.hata))" ($y.hata -like '*bozuk*' -and (Get-FileHash $kurulu).Hash -eq $once)
Set-Yayin ([Text.Encoding]::ASCII.GetBytes('bu bir program degil'))
$y = Send-Istek 'guncelle'; Test-Adim "açılmayan sürümden geri döndü ($($y.hata))" ($y.hata -and (Get-FileHash $kurulu).Hash -eq $once -and (Get-Veri).durum.kurulu)
Set-Yayin ($asil + [byte[]](1, 2, 3)); $b = (Get-Veri).durum.basladi
$y = Send-Istek 'guncelle'; Test-Adim "güncelledi $($y.hata)" (-not $y.hata)
Test-Adim 'yeni süreç devraldı' (Wait-Icin { $d = (Get-Veri).durum; $d.kurulu -and $d.basladi -ne $b })
Test-Adim 'dosya değişti' ((Get-FileHash $kurulu).Hash -eq (Get-FileHash "$yayin\y.exe").Hash)
Test-Adim 'eski dosya silindi' (Wait-Icin { -not (Test-Path "$kurulu.eski") })
$v = Get-Veri; Test-Adim 'ayarlar duruyor' ($v.ayar.ad -eq 'Deneme' -and $v.ayar.ortak.paket -eq 500)
Stop-Process $sunucu.Id
Start-Process $kurulu '--kaldir', '--sessiz' -Wait
Test-Adim 'kaldırınca dosya kalmadı' (Wait-Icin { -not (Test-Path $kurulu) -and -not (Test-Path $veri) })
Test-Adim 'süreç kapandı' (-not (Get-Process InternetGostergesi -ErrorAction SilentlyContinue))
exit $script:hata

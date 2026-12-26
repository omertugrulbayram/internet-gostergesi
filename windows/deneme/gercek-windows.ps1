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
Start-Process $kurulu '--kaldir', '--sessiz' -Wait
Test-Adim 'kaldırınca dosya kalmadı' (Wait-Icin { -not (Test-Path $kurulu) -and -not (Test-Path $veri) })
Test-Adim 'süreç kapandı' (-not (Get-Process InternetGostergesi -ErrorAction SilentlyContinue))
exit $script:hata

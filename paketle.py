"""Windows ve Mac kurulum dosyalarını dagitim/ içine üretir.
Windows'ta çalışır. Gerekenler: Python, .NET SDK, Go. Mac imzalama aracını (rcodesign) kendisi indirir."""
import hashlib, io, os, pathlib, shutil, struct, subprocess, urllib.request, zipfile

KOK = pathlib.Path(__file__).resolve().parent
SURUM, CIKTI, MAC, ORTAK = "3.2.0", KOK / "dagitim", KOK / "mac", KOK / "ortak"
OKU_WIN = """İNTERNET GÖSTERGESİ (Windows 10/11)

1. InternetGostergesi-Setup.exe dosyasını aç.
2. Windows "bilgisayarınızı korudu" derse: Ek bilgi > Yine de çalıştır. (Uygulama imzasız olduğu için çıkar.)
3. Adını yaz, paylaştığınız Wi-Fi'ı seç, Kur'a bas.
4. Çıkan izin penceresinde Evet de. Aynı Wi-Fi'daki öteki göstergeleri duymak için gerekir.

Aynı Wi-Fi'daki göstergeler adını, ortak ağdaki günlük toplam GB'ını ve paket bilgisini görür.
Program, site ve başka ağ bilgisi paylaşılmaz.
Kaldırmak için: Ayarlar > Uygulamalar > İnternet Göstergesi.
"""
OKU_MAC = """İNTERNET GÖSTERGESİ (macOS 13 ve üstü, Apple Silicon ve Intel)

1. Zip'i aç, paylaştığınız Wi-Fi'a bağlıyken InternetGostergesi uygulamasına çift tıkla.
2. Mac "açılamadı" derse Bitti'ye bas. Sistem Ayarları > Gizlilik ve Güvenlik'te en alta in, Yine de Aç'a bas.
   (Uygulama Apple'a kayıtlı olmadığı için bir kez çıkar.)
3. Açılan sayfada adını yaz, Kur'a bas.
4. Mac yerel ağdaki cihazları bulmak için izin isterse İzin Ver de. Öteki göstergelerle konuşmak için gerekir.

Mac eski kullanımı tutmadığı için sayım kurduğun gün başlar.
Aynı Wi-Fi'daki göstergeler adını, ortak ağdaki günlük toplam GB'ını ve paket bilgisini görür.
Program, site ve başka ağ bilgisi paylaşılmaz.
Kaldırmak için: göstergenin en altındaki "Uygulamayı kaldır".
"""
PLIST = f"""<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>com.internetgostergesi.app</string>
<key>CFBundleName</key><string>İnternet Göstergesi</string>
<key>CFBundleDisplayName</key><string>İnternet Göstergesi</string>
<key>CFBundleExecutable</key><string>InternetGostergesi</string>
<key>CFBundleIconFile</key><string>simge</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
<key>CFBundleShortVersionString</key><string>{SURUM}</string>
<key>CFBundleVersion</key><string>{SURUM}</string>
<key>CFBundleDevelopmentRegion</key><string>tr</string>
<key>LSMinimumSystemVersion</key><string>13.0</string>
<key>LSUIElement</key><true/>
<key>NSHighResolutionCapable</key><true/>
<key>NSLocalNetworkUsageDescription</key><string>Aynı Wi-Fi'daki arkadaşlarının göstergesiyle günlük toplam GB'ı paylaşmak için gerekir.</string>
</dict></plist>
"""

def calistir(*k, cwd=KOK, **cevre):
    subprocess.run([str(x) for x in k], cwd=cwd, check=True, env={**os.environ, **cevre})

def zipla(hedef, dosyalar):
    """dosyalar: (zip yolu, bayt, unix izni). Mac'te çalıştırma izni korunmalı."""
    with zipfile.ZipFile(hedef, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for ad, veri, izin in dosyalar:
            i = zipfile.ZipInfo(ad, (2026, 12, 27, 0, 0, 0)); i.create_system = 3
            i.external_attr = (0o100000 | izin) << 16; i.compress_type = zipfile.ZIP_DEFLATED
            z.writestr(i, veri)

def imzaci():
    """apple-codesign 0.29.0: Mac paketini Mac olmadan (ad-hoc) imzalar. İndirilen dosyanın özeti doğrulanır."""
    y = KOK / "araclar/rcodesign.exe"
    if not y.exists():
        ad = "apple-codesign-0.29.0-x86_64-pc-windows-msvc"
        b = urllib.request.urlopen(f"https://github.com/indygreg/apple-platform-rs/releases/download/apple-codesign/0.29.0/{ad}.zip", timeout=60).read()
        if hashlib.sha256(b).hexdigest() != "54bb500e2da7a8de02fcae0f331d1cac6e6d7173b4281042ff9c528ba3159aaa": raise SystemExit("rcodesign özeti tutmuyor")
        y.parent.mkdir(exist_ok=True)
        y.write_bytes(zipfile.ZipFile(io.BytesIO(b)).read(ad + "/rcodesign.exe"))
    return y

def windows():
    calistir("dotnet", "build", "-c", "Release", "-v", "q", "-nologo", cwd=KOK / "windows")
    exe = (KOK / "windows/bin/Release/net48/InternetGostergesi.exe").read_bytes()
    (CIKTI / "InternetGostergesi-Setup.exe").write_bytes(exe)
    zipla(CIKTI / "InternetGostergesi-Windows.zip", [("InternetGostergesi-Setup.exe", exe, 0o644), ("OKU.txt", ("\ufeff" + OKU_WIN).replace("\n", "\r\n").encode("utf-8"), 0o644)])

def mac():
    g = MAC / "gomulu"; g.mkdir(exist_ok=True)
    for f in ("panel.html", "simge.ico"): shutil.copy(ORTAK / f, g / f)
    parca = []
    for mimari, tur, alt in (("amd64", 0x01000007, 3), ("arm64", 0x0100000C, 0)):
        y = MAC / "cikti" / mimari
        calistir("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", y, ".", cwd=MAC, GOOS="darwin", GOARCH=mimari, CGO_ENABLED="0")
        parca.append((tur, alt, y.read_bytes()))
    # İki işlemci için tek dosya (evrensel ikili)
    bas, govde, konum = struct.pack(">II", 0xCAFEBABE, 2), b"", 1 << 14
    for tur, alt, b in parca:
        bas += struct.pack(">IIIII", tur, alt, konum, len(b), 14)
        b += b"\0" * (-len(b) % (1 << 14)); govde += b; konum += len(b)
    app = MAC / "cikti" / "InternetGostergesi.app"
    if app.exists(): shutil.rmtree(app)
    (app / "Contents/MacOS").mkdir(parents=True); (app / "Contents/Resources").mkdir()
    (app / "Contents/Info.plist").write_bytes(PLIST.encode("utf-8"))
    shutil.copy(ORTAK / "simge.icns", app / "Contents/Resources/simge.icns")
    exe = app / "Contents/MacOS/InternetGostergesi"
    exe.write_bytes(bas.ljust(1 << 14, b"\0") + govde)
    calistir(imzaci(), "sign", app)  # sertifikasız (ad-hoc) imza
    zipla(CIKTI / "InternetGostergesi-Mac.zip", [
        (str(f.relative_to(app.parent)).replace("\\", "/"), f.read_bytes(), 0o755 if f == exe else 0o644) for f in sorted(app.rglob("*")) if f.is_file()
    ] + [("OKU.txt", OKU_MAC.encode("utf-8"), 0o644)])

for f, ne in (("windows/Guncel.cs", f'SURUM = "{SURUM}"'), ("windows/InternetGostergesi.csproj", f"<Version>{SURUM}<"), ("windows/app.manifest", f'version="{SURUM}.0"'), ("mac/guncel.go", f'surum    = "{SURUM}"')):
    if ne not in (KOK / f).read_text(encoding="utf-8"): raise SystemExit(f"{f} içindeki sürüm {SURUM} değil")
CIKTI.mkdir(exist_ok=True)
windows(); mac()
for f in sorted(CIKTI.glob("InternetGostergesi-*")): print(f.name, f"{f.stat().st_size / 1024:.0f} KB")

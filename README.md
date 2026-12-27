<p align="center">
  <a href="https://omertugrulbayram.github.io/internet-gostergesi/"><img src="docs/img/afis.jpg" alt="İnternet Göstergesi: gece vakti bir çalışma masasında modemden çıkan küpleri paylaşan üç karakter ve küp kaçıran yeşil hayalet" width="100%"></a>
  <img src="docs/img/fx/daktilo.svg" alt="Paketin yarısı gitmiş. Kim kullandı? Kuran herkes aynı ekranda görünür." width="100%">
</p>

<p align="center">
  <a href="https://github.com/omertugrulbayram/internet-gostergesi/releases/latest/download/InternetGostergesi-Setup.exe"><img src="docs/img/fx/indir-windows.svg" alt="Windows için indir" height="60"></a>
  &nbsp;
  <a href="https://github.com/omertugrulbayram/internet-gostergesi/releases/latest/download/InternetGostergesi-Mac.zip"><img src="docs/img/fx/indir-mac.svg" alt="Mac için indir" height="60"></a>
</p>

<p align="center">
  <a href="https://github.com/omertugrulbayram/internet-gostergesi/releases/latest"><img src="https://img.shields.io/github/v/release/omertugrulbayram/internet-gostergesi?label=s%C3%BCr%C3%BCm&color=3389ec&style=flat-square" alt="Sürüm"></a>
  <a href="https://github.com/omertugrulbayram/internet-gostergesi/actions/workflows/yap.yml"><img src="https://img.shields.io/github/actions/workflow/status/omertugrulbayram/internet-gostergesi/yap.yml?branch=main&label=testler&style=flat-square" alt="Testler"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%C2%B7%2011-3389ec?style=flat-square" alt="Windows 10 · 11">
  <img src="https://img.shields.io/badge/macOS-13%2B-dde2e7?style=flat-square" alt="macOS 13 ve üstü">
  <img src="https://img.shields.io/badge/hesap-gerekmez-00b894?style=flat-square" alt="Hesap gerekmez">
  <a href="LICENSE"><img src="https://img.shields.io/badge/lisans-MIT-f47230?style=flat-square" alt="MIT lisansı"></a>
</p>

<p align="center">
  <b>İnternet Göstergesi</b>, aynı Wi-Fi'ı paylaşan bilgisayarlardan kimin kaç GB kullandığını tek ekranda gösterir.<br>
  Evde, öğrenci evinde, küçük ofiste ya da telefondan internet açınca. Kotalı pakette de kotasız internette de çalışır.
</p>

<p align="center">
  <a href="https://omertugrulbayram.github.io/internet-gostergesi/#canli"><img src="docs/img/fx/nav-canli.svg" alt="Canlı dene" height="38"></a>
  <a href="#nasıl-çalışır"><img src="docs/img/fx/nav-nasil.svg" alt="Nasıl çalışır" height="38"></a>
  <a href="#kimler-için"><img src="docs/img/fx/nav-kimler.svg" alt="Kimler için" height="38"></a>
  <a href="#neler-var"><img src="docs/img/fx/nav-neler.svg" alt="Neler var" height="38"></a>
  <a href="#kurulum"><img src="docs/img/fx/nav-kurulum.svg" alt="Kurulum" height="38"></a>
  <a href="#gizlilik"><img src="docs/img/fx/nav-gizlilik.svg" alt="Gizlilik" height="38"></a>
  <a href="#sık-sorulanlar"><img src="docs/img/fx/nav-sss.svg" alt="Sık sorulanlar" height="38"></a>
  <a href="CHANGELOG.md"><img src="docs/img/fx/nav-notlar.svg" alt="Sürüm notları" height="38"></a>
</p>

<br>

<p align="center">
  <a href="https://omertugrulbayram.github.io/internet-gostergesi/#canli"><picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/img/ekran-koyu.png">
    <img src="docs/img/ekran-acik.png" alt="Göstergenin ekranı: paketi oluşturan kareler, kişilerin payları ve gün gün kullanım" width="100%">
  </picture></a>
  <br><sub>İsimler ve sayılar uydurmadır. Bu ekranı <a href="https://omertugrulbayram.github.io/internet-gostergesi/#canli">tarayıcıda deneyebilirsin</a>.</sub>
</p>

<details>
<summary><b>In English</b></summary>
<br>

İnternet Göstergesi ("internet gauge") shows who used how many gigabytes on a shared Wi-Fi. Install it on each Windows
or Mac computer; the apps find each other on the local network and add up on one screen, by day, by network and by
program. It works with capped and unlimited plans. No account, no server, and your usage never leaves your local network. The
interface is in Turkish for now. Free and open source under the MIT license.

</details>

## Nasıl çalışır

1. **Herkes kendi bilgisayarına kurar.** Uygulama arka planda o bilgisayarın harcadığı GB'ı sayar.
2. **Göstergeler birbirini bulur.** Aynı Wi-Fi'da olanlar günlük toplamlarını birbirine söyler, hepsi herkesin ekranında görünür.
3. **Biri kalan GB'ı yazar.** Operatörünün uygulamasında yazan sayıyı girince gerisini hesaplar: günde kaç GB harcayabilirsiniz, bu hızla ne zaman biter.

Geriye kimsenin üstlenmediği bir parça kalırsa o yeşil görünür. Telefonlar, televizyon ve uygulamayı kurmayanlar oradadır.
Uygulamayı kuran arttıkça yeşil küçülür:

<p align="center">
  <img src="docs/img/fx/hayalet.svg" alt="Uygulamayı kuran arttıkça sahibi belli olmayan GB azalır: 620, 380, 260, 100" width="100%">
</p>

## Kimler için

<table>
<tr>
<td width="50%" valign="top"><img src="docs/img/ev.jpg" alt="Salonda koltukta oturan üç karakter, televizyonun arkasında yeşil hayalet" width="100%"><br><b>Evde</b><br>Kota bitmeden kimin ne kadar kullandığını herkes kendi bilgisayarından görür.</td>
<td width="50%" valign="top"><img src="docs/img/ogrenci.jpg" alt="Ranzalı öğrenci odasında ders çalışan karakterler" width="100%"><br><b>Öğrenci evinde ve yurtta</b><br>Faturayı kullanıma göre bölüşebilirsiniz. Kalanın yenilenme gününe yetip yetmeyeceği de yazar.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/img/ofis.jpg" alt="Küçük bir ofiste aynı masada çalışan karakterler" width="100%"><br><b>Küçük ofiste</b><br>Hat yavaşladığında hangi bilgisayarın çok kullandığı bellidir.</td>
<td width="50%" valign="top"><img src="docs/img/hotspot.jpg" alt="Kamp masasında telefonun internetini paylaşan karakterler" width="100%"><br><b>Telefondan internet açınca</b><br>Bilgisayarının telefon paketinden kaç GB kullandığını gün gün görürsün.</td>
</tr>
</table>

## Neler var

| | |
| --- | --- |
| 🟦 **Senin payın** | Bu dönemde ortak internetten kaç GB kullandığın, indirme ve yükleme ayrı |
| 🟧 **Arkadaşların** | Aynı Wi-Fi'da uygulaması açık olan herkes kendiliğinden listeye gelir |
| 🟩 **Sahibi belli değil** | Paketten eksilen ama hiçbir göstergenin saymadığı GB |
| ♾️ **Kotalı ya da kotasız** | Kotasız internette yalnız kim ne kadar kullandı görünür |
| 📅 **Kendi dönemin** | Ayın kaçında yenileniyorsa sayım o gün başlar |
| 🎯 **Günlük sınır** | Kalanın yenilenmeye yetmesi için günde kaç GB harcayabileceğiniz |
| 🔍 **Neye gitti** | Gün gün, ağ ağ ve program program döküm |
| ⬆️ **Tek tuşla güncelleme** | Yeni sürüm çıkınca ekranda belirir, kaydın kalır |
| ✍️ **Elle ekleme** | Televizyon ya da telefon gibi uygulama kurulamayanları kendin yazarsın |

## Kurulum

### 🪟 Windows 10 ve 11

1. [`InternetGostergesi-Setup.exe`](https://github.com/omertugrulbayram/internet-gostergesi/releases/latest/download/InternetGostergesi-Setup.exe) dosyasını indir ve aç.
2. Windows "bilgisayarınızı korudu" derse **Ek bilgi > Yine de çalıştır**.
3. Adını yaz, paylaştığınız Wi-Fi'ı seç, **Kur**'a bas.
4. İzin penceresinde **Evet** de. Öteki göstergeleri duyabilmek için güvenlik duvarına yalnız yerel ağa açık bir kural ekler.

Windows son 60 güne yakın kullanımı zaten tuttuğu için geçmişin de hemen gelir.

### 🍎 macOS 13 ve üstü

1. [`InternetGostergesi-Mac.zip`](https://github.com/omertugrulbayram/internet-gostergesi/releases/latest/download/InternetGostergesi-Mac.zip) dosyasını indir. **Paylaştığınız Wi-Fi'a bağlıyken** içindeki uygulamaya çift tıkla.
2. Mac "açılamadı" derse **Bitti**'ye bas, sonra **Sistem Ayarları > Gizlilik ve Güvenlik**'in en altından **Yine de Aç** de.
3. Açılan sayfada adını yaz, **Kur**'a bas.
4. Yerel ağ izni sorulursa **İzin Ver** de, yoksa öteki göstergeleri göremez.

Mac eski kullanımı ağ ağ saklamadığı için sayım kurduğun gün başlar.

> Uyarılar, uygulamanın Microsoft ve Apple'a ücretli kaydı olmadığı için çıkar. Kurulum dosyalarını bu depodaki kod,
> GitHub'ın makinelerinde üretir; istersen [kendin de üretebilirsin](#geliştirme).

## Gizlilik

| Aynı Wi-Fi'daki göstergelere gider | Bilgisayarından çıkmaz |
| --- | --- |
| Yazdığın ad | Hangi programı kullandığın |
| Ortak ağdaki günlük toplam GB | Bağlandığın öteki ağlar |
| Paket, kalan, yenilenme günü ve elle eklenen kişiler | Uygulamanın tuttuğu ayrıntılı kayıt |

- Hesap, sunucu, reklam ve takip yok. Kullanım bilgin internete gönderilmez.
- İnternetle tek işi güncelleme: günde bir kez GitHub'a yeni sürüm var mı diye bakar.
- Hangi siteye girdiğini görmez.
- Yalnız ortak ağa bağlıyken konuşur. Başka bir Wi-Fi'da susar.
- Yerel iletiler şifresizdir: aynı Wi-Fi'daki biri okuyabilir ya da sahte bir ad ve sayı yollayabilir. Güvendiğin insanlarla paylaştığın ağ için düşünüldü.

## Sık sorulanlar

<img align="right" src="docs/img/hayalet.jpg" alt="Kucağında küplerle parmak ucunda kaçan yeşil hayalet" width="230">

<details>
<summary><b>Telefona kuruluyor mu?</b></summary>
<br>
Hayır, yalnız Windows ve Mac. Telefonlar "Sahibi belli değil" kısmında görünür, istersen adını ve tahmini GB'ını elle eklersin.
</details>

<details>
<summary><b>"Programı bilinmiyor" ne demek?</b></summary>
<br>
Toplam doğru sayılıyor ama işletim sistemi hangi programın harcadığını eksik bildiriyor. O gri kısım listedeki programlara da ait olabilir.
</details>

<details>
<summary><b>Operatörün gösterdiğiyle birebir tutar mı?</b></summary>
<br>
Tutmayabilir, sayma biçimleri farklı olabilir. Kalan GB'ı arada bir operatörün uygulamasından bakıp yazmak hesabı düzeltir.
</details>

<details>
<summary><b>Arkadaşım listede görünmüyor</b></summary>
<br>
İkinizin de aynı Wi-Fi'da olması ve uygulamanın açık olması gerekir, ilk buluşma bir dakikayı bulabilir. Windows'ta izin penceresine Evet, Mac'te yerel ağ iznine İzin Ver denmiş olmalı. Bazı modemler ve misafir ağları cihazların birbirini görmesini engeller, o durumda arkadaşını elle ekleyebilirsin.
</details>

<details>
<summary><b>Nasıl güncellerim?</b></summary>
<br>
Yeni sürüm çıkınca göstergenin üstünde "Güncelle" düğmesi belirir, basman yeter. 3.1.0 ya da daha eskisindeysen bir kez yeni sürümü buradan indirip aç ve "Güncelle"ye bas. Kaydın ve ayarların kalır.
</details>

<details>
<summary><b>Nasıl kaldırırım?</b></summary>
<br>
Windows: Ayarlar > Uygulamalar > İnternet Göstergesi. Mac: göstergenin en altındaki "Uygulamayı kaldır". İkisi de biriken kaydı siler.
</details>

<br clear="right">

## Geliştirme

```
ortak/      iki sürümün paylaştığı ekran (tek HTML dosyası) ve simge
windows/    C#, .NET Framework 4.8 (Windows'ta hazır gelir)
mac/        Go, yalnız standart kütüphane, Apple Silicon ve Intel tek dosyada
docs/       tanıtım sitesi ve canlı deneme
vitrin/     canlı denemeyi ve bu sayfadaki hareketli görselleri üreten betik
paketle.py  kurulum dosyalarını dagitim/ klasörüne üretir
```

Windows'ta Python, .NET SDK ve Go kuruluyken `python paketle.py` iki sürümü de üretir; Mac sürümü için Mac gerekmez.

- **Windows** sayıları işletim sisteminin ağ kullanım kaydından gelir. **Mac**'te ağ kartının sayacı 20 saniyede bir okunur, ağ modeminden tanınır.
- Ekran `localhost:47817`'de açılır, dışarıdan erişilemez. Göstergeler birbirini UDP `47818` yayınıyla bulur.
- Koddaki her değişiklikte GitHub, uygulamayı temiz bir Windows'a ve iki gerçek Mac'e kurar, denedikten sonra kaldırır:
  [`gercek-windows.ps1`](windows/deneme/gercek-windows.ps1), [`gercek-mac.sh`](mac/deneme/gercek-mac.sh)

Hata ya da öneri için [sorun aç](https://github.com/omertugrulbayram/internet-gostergesi/issues/new/choose), katkı için [CONTRIBUTING.md](CONTRIBUTING.md)'ye bak.

## Lisans

[MIT](LICENSE). Tanıtım sitesindeki Outfit yazı tipi [SIL Open Font License](docs/fonts/OFL.txt) ile gelir.

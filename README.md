<p align="center">
  <img src="gorseller/kapak.png" alt="Bir Wi-Fi işaretini pizza gibi paylaşan üç küçük kare ve köşede dilim kaçıran yeşil hayalet" width="760">
</p>

<h1 align="center">İnternet Göstergesi</h1>

<p align="center">
  <b>1 TB'lık ortak internet nereye gitti?</b><br>
  Aynı Wi-Fi'ı paylaşan ev ve yurt arkadaşları için küçük bir sayaç.
</p>

<p align="center">
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/omertugrulbayram/internet-gostergesi?label=s%C3%BCr%C3%BCm&color=257de0" alt="Son sürüm"></a>
  <a href="../../actions/workflows/yap.yml"><img src="https://img.shields.io/github/actions/workflow/status/omertugrulbayram/internet-gostergesi/yap.yml?branch=main&label=ger%C3%A7ek%20Mac%20denemesi" alt="Deneme durumu"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-f47230" alt="Windows 10 ve 11">
  <img src="https://img.shields.io/badge/macOS-13%2B-00b894" alt="macOS 13 ve üstü">
</p>

<p align="center">
  <a href="../../releases/latest/download/InternetGostergesi-Windows.zip"><b>⬇️ Windows için indir</b></a>
  &nbsp;·&nbsp;
  <a href="../../releases/latest/download/InternetGostergesi-Mac.zip"><b>⬇️ Mac için indir</b></a>
</p>

---

## 🍕 Hikâye

Birkaç kişi 1 TB'lık bir paketi bölüşüyor. Daha dönemin ortasında paket bitmek üzere. Herkes masum, herkes "ben az kullandım" diyor.

Bu uygulama her bilgisayarda kendi payını sayar, sonra aynı Wi-Fi'daki göstergeler birbirine "ben şu kadar yedim" der. Paketten geriye açıklanamayan bir parça kalırsa o da ekranda yeşil yeşil durur.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="gorseller/ekran-koyu.png">
  <img src="gorseller/ekran-acik.png" alt="Göstergenin ekranı: paketi oluşturan kareler, kişilerin payları ve gün gün kullanım">
</picture>

<p align="center"><sub>Ekrandaki isimler ve sayılar uydurmadır. Her kare 1 GB.</sub></p>

## ✨ Neler yapıyor?

| | |
|---|---|
| 🟦 **Senin payın** | Bu dönemde ortak internetten kaç GB harcadığın |
| 🟧 **Arkadaşların** | Aynı Wi-Fi'da uygulaması açık olan herkes kendiliğinden listeye düşer |
| 🟩 **Sahibi belli değil** | Telefonlar, televizyon, uygulamayı kurmayanlar |
| ⬜ **Kalan** | Operatörün gösterdiği kalan GB'ı biri yazar, herkeste güncellenir |
| 📅 **Kendi dönemin** | Paket ayın kaçında yenileniyorsa sayım o günden başlar |
| 🐢 **Günlük sınır** | Kalanın yenilenmeye yetmesi için günde kaç GB harcayabileceğiniz |
| 🔍 **Neye gitti?** | Gün gün, ağ ağ ve program program döküm |

## 🪟 Windows'a kurulum

1. [Windows zip'ini](../../releases/latest/download/InternetGostergesi-Windows.zip) indir, içindeki `InternetGostergesi-Kur.exe`'yi aç.
2. Windows "bilgisayarınızı korudu" derse **Ek bilgi > Yine de çalıştır**. Uygulama imzasız olduğu için çıkıyor.
3. Adını yaz, ortak Wi-Fi'ı seç, **Kur**'a bas.
4. İzin penceresinde **Evet** de. Arkadaşlarının göstergesini duyabilmek için güvenlik duvarına yalnız yerel ağa açık bir kural ekler.

Windows son 60 güne yakın kullanımı zaten tuttuğu için geçmişin de hemen gelir.

## 🍎 Mac'e kurulum

1. [Mac zip'ini](../../releases/latest/download/InternetGostergesi-Mac.zip) indir. **Ortak Wi-Fi'a bağlıyken** uygulamaya çift tıkla.
2. Mac "açılamadı" derse **Bitti**'ye bas, sonra **Sistem Ayarları > Gizlilik ve Güvenlik**'in en altından **Yine de Aç** de.
3. Açılan sayfada adını yaz, **Kur**'a bas.
4. Yerel ağ izni sorulursa **İzin Ver** de, yoksa arkadaşlarını göremez.

Mac eski kullanımı ağ ağ saklamadığı için sayım kurduğun gün başlar.

<img align="right" src="gorseller/hayalet.png" alt="Kucağında GB kareleriyle parmak ucunda kaçan yeşil hayalet" width="210">

## 👻 Yeşil hayalet kim?

`Paket − kalan − uygulaması olanlar − elle eklenenler`

Yani uygulamanın göremediği her şey: telefonlar, televizyon, oyun konsolu ve "ben sonra kurarım" diyen arkadaş. Uygulamayı kuran arttıkça hayalet küçülür.

Uygulamayı kuramayan biri varsa onu elle ekleyip tahmini GB'ını yazabilirsin.

<br clear="right">

## 🔒 Neyi paylaşıyor, neyi paylaşmıyor?

| Aynı Wi-Fi'daki göstergelere gider | Bilgisayarından çıkmaz |
|---|---|
| Yazdığın ad | Hangi programı kullandığın |
| Ortak ağdaki günlük toplam GB | Bağlandığın öteki ağlar |
| Paket, kalan, yenilenme günü ve elle eklenen kişiler | Uygulamanın tuttuğu ayrıntılı kayıt |

- Hesap yok, sunucu yok, reklam yok, izleme yok. İnternete hiçbir şey göndermez.
- Hangi siteye girdiğine bakmaz, onu görmez.
- Yalnız ortak ağa bağlıyken konuşur. Başka bir Wi-Fi'da susar.
- Yerel iletiler şifresizdir. Aynı Wi-Fi'daki meraklı biri bunları okuyabilir ya da sahte bir ad ve sayı yollayabilir. Arkadaş arası bir sayaç bu, mahkeme delili değil. 🙂

## 🤔 Sık sorulanlar

<details>
<summary><b>"Programı bilinmiyor" ne demek?</b></summary>
<br>
Toplam doğru sayılıyor ama işletim sistemi hangi programın harcadığını eksik bildiriyor. O gri kısım listedeki programlara da ait olabilir.
</details>

<details>
<summary><b>Operatörün gösterdiğiyle birebir tutar mı?</b></summary>
<br>
Tam tutmayabilir. Modemin kendi trafiği ve operatörün sayma biçimi farklı olabilir. Kalan GB'ı arada bir operatörün uygulamasından bakıp yazmak hesabı düzeltir.
</details>

<details>
<summary><b>Arkadaşım listede görünmüyor</b></summary>
<br>
İkinizin de aynı Wi-Fi'da olması ve uygulamasının açık kalması gerekir, ilk buluşma bir dakikayı bulabilir. Windows'ta izin penceresine Evet, Mac'te yerel ağ iznine İzin Ver denmiş olmalı. Bazı modemler ve misafir ağları cihazların birbirini görmesini engeller, o durumda arkadaşını elle ekleyebilirsin.
</details>

<details>
<summary><b>Telefona kuruluyor mu?</b></summary>
<br>
Hayır. Telefonlar "Sahibi belli değil" kısmında görünür, istersen elle eklersin.
</details>

<details>
<summary><b>Nasıl kaldırırım?</b></summary>
<br>
Windows: Ayarlar > Uygulamalar > İnternet Göstergesi. Mac: göstergenin en altındaki "Uygulamayı kaldır". İkisi de biriken kaydı da siler.
</details>

## 🛠️ Mutfak

```
ortak/      iki sürümün paylaştığı ekran ve simge
windows/    C#, .NET Framework 4.8 (Windows'ta hazır gelir)
mac/        Go, yalnız standart kütüphane, Apple Silicon ve Intel tek dosyada
paketle.py  iki kurulum zip'ini dagitim/ klasörüne üretir
```

Windows'ta Python, .NET SDK ve Go kuruluysa:

```
python paketle.py
```

- **Windows** sayıları işletim sisteminin ağ kullanım kaydından gelir. **Mac**'te ağ kartının sayacı 20 saniyede bir okunur, ağ modeminden tanınır.
- Ekran `localhost:47817`'de açılır, dışarıdan erişilemez. Göstergeler birbirini UDP `47818` yayınıyla bulur.
- Koddaki her değişiklikte GitHub, Mac sürümünü gerçek Mac'lere kurar, büyük bir dosya indirip sayacın bunu gördüğüne bakar, sonra kaldırır. Adımlar: [`mac/deneme/gercek-mac.sh`](mac/deneme/gercek-mac.sh)

<p align="center"><br>🟦🟦🟧🟧🟧🟩🟩⬜⬜⬜<br><sub>Adil bölüşülen internet daha hızlı gelir. (Bilimsel değil.)</sub></p>

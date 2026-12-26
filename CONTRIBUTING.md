# Katkı

Hata, öneri ve çekme istekleri (pull request) açıktır.

- Ekranın tamamı `ortak/panel.html` içindedir ve iki sürüm de onu kullanır. Bir değişiklik Windows'ta da Mac'te de çalışmalı.
- `python paketle.py` kurulum dosyalarını `dagitim/` klasörüne üretir. Python, .NET SDK ve Go gerekir.
- `mac/` klasöründe `go test ./...` ölçüm testlerini çalıştırır, Mac gerekmez.
- `node vitrin/uret.mjs` canlı denemeyi, ekran görüntülerini ve README'deki hareketli görselleri yeniler. Playwright ve Chrome gerekir.
- Göstergeler arasındaki iletiye alan eklerken eski sürümlerin onu yok sayacağını düşün: var olan alanların anlamını değiştirme.
- Ekran görüntüsü eklerken kendi ağ adın ve kullanımın yerine canlı denemeyi kullan.

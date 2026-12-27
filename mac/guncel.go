package main

// Güncelleme: günde bir kez GitHub'daki son sürüme bakar. Kullanıcı "Güncelle"ye basarsa zip'i indirir, GitHub'ın
// bildirdiği özetle (SHA-256) karşılaştırır, imzayı doğrular ve kendini değiştirir. Ters giderse eski sürüm yerinde kalır.

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	surum    = "3.2.0"
	sonSurum = "https://api.github.com/repos/omertugrulbayram/internet-gostergesi/releases/latest"
	indirme  = "https://github.com/omertugrulbayram/internet-gostergesi/releases/download/"
	macZip   = "InternetGostergesi-Mac.zip"
)

var basladi = time.Now().UnixMilli()

type Surum struct {
	Ad       string `json:"tag_name"`
	Dosyalar []struct {
		Ad    string `json:"name"`
		Ozet  string `json:"digest"`
		Adres string `json:"browser_download_url"`
	} `json:"assets"`
}

// Yalnız denemeler için: bu bilgisayardaki sahte bir sürüm sunucusu.
func sahteSunucu() string {
	if s := os.Getenv("INTERNETGOSTERGESI_GUNCEL"); strings.HasPrefix(s, "http://127.0.0.1:") {
		return s
	}
	return ""
}

func al(adres string) ([]byte, error) {
	q, err := http.NewRequest("GET", adres, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", exeAdi)
	r, err := (&http.Client{Timeout: 2 * time.Minute}).Do(q)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", adres, r.Status)
	}
	return io.ReadAll(io.LimitReader(r.Body, 100<<20))
}

func surumParca(s string) (p [3]int, ok bool) {
	l := strings.Split(strings.TrimPrefix(s, "v"), ".")
	if len(l) != 3 {
		return p, false
	}
	for i, x := range l {
		n, err := strconv.Atoi(x)
		if err != nil || n < 0 {
			return p, false
		}
		p[i] = n
	}
	return p, true
}

// Yeni sürüm varsa adını, yoksa boş döner.
func yenisi(ad, simdiki string) string {
	a, ok := surumParca(ad)
	b, _ := surumParca(simdiki)
	if !ok {
		return ""
	}
	for i := range a {
		if a[i] != b[i] {
			if a[i] > b[i] {
				return fmt.Sprintf("%d.%d.%d", a[0], a[1], a[2])
			}
			return ""
		}
	}
	return ""
}

func surumAl() (*Surum, error) {
	adres := sonSurum
	if s := sahteSunucu(); s != "" {
		adres = s
	}
	b, err := al(adres)
	if err != nil {
		return nil, err
	}
	var s Surum
	return &s, json.Unmarshal(b, &s)
}

func (u *Uyg) denetle() error {
	s, err := surumAl()
	u.kilit.Lock()
	defer u.kilit.Unlock()
	if err != nil {
		u.denetim = time.Now().Add(time.Hour) // ulaşılamadı, bir saat sonra yeniden
		return err
	}
	u.yeni, u.denetim = yenisi(s.Ad, surum), time.Now().Add(24*time.Hour)
	return nil
}
func (u *Uyg) denetimVakti() bool {
	u.kilit.Lock()
	defer u.kilit.Unlock()
	if !u.kurulu || u.deneme || time.Now().Before(u.denetim) {
		return false
	}
	u.denetim = time.Now().Add(time.Hour)
	return true
}

// Zip'in içindeki uygulamayı hedef klasöre açar; uygulama dışındaki dosyaları almaz.
func uygulamayiAc(b []byte, hedef string) error {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return err
	}
	const kok = exeAdi + ".app/"
	n := 0
	for _, f := range z.File {
		r, icinde := strings.CutPrefix(f.Name, kok)
		if !icinde || r == "" || strings.HasSuffix(r, "/") {
			continue
		}
		if !filepath.IsLocal(r) {
			return fmt.Errorf("zip içinde beklenmeyen yol: %s", f.Name)
		}
		o, err := f.Open()
		if err != nil {
			return err
		}
		d, err := io.ReadAll(o)
		o.Close()
		if err != nil {
			return err
		}
		y := filepath.Join(hedef, filepath.FromSlash(r))
		if err := os.MkdirAll(filepath.Dir(y), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(y, d, f.Mode().Perm()); err != nil {
			return err
		}
		n++
	}
	if n == 0 {
		return errors.New("zip içinde uygulama yok")
	}
	return nil
}

// Dönüş: hata iletisi; boşsa dosyalar değişti ve süreç yeniden başlamalı.
func (u *Uyg) guncelle() string {
	if u.deneme || !u.kurulu {
		return "Yalnız kurulu uygulama güncellenebilir."
	}
	if !u.guncelKilit.TryLock() {
		return "Güncelleme zaten sürüyor."
	}
	defer u.guncelKilit.Unlock()
	olmadi := func(err error, ileti string) string { u.gunluk("güncelleme: " + err.Error()); return ileti }

	s, err := surumAl()
	if err != nil {
		return olmadi(err, "GitHub'a ulaşılamadı.")
	}
	if yenisi(s.Ad, surum) == "" {
		return "Zaten son sürümdesin."
	}
	adres, ozet, kok := "", "", indirme
	if sahteSunucu() != "" {
		kok = "http://127.0.0.1:"
	}
	for _, d := range s.Dosyalar {
		if d.Ad == macZip && strings.HasPrefix(d.Adres, kok) {
			adres, ozet = d.Adres, d.Ozet
		}
	}
	if adres == "" || ozet == "" {
		return "Yeni sürümün kurulum dosyası bulunamadı."
	}
	b, err := al(adres)
	if err != nil {
		return olmadi(err, "GitHub'a ulaşılamadı.")
	}
	if h := sha256.Sum256(b); "sha256:"+hex.EncodeToString(h[:]) != ozet {
		return "İndirilen dosya bozuk çıktı, kurulmadı."
	}

	const kalan = "Dosya değiştirilemedi, eski sürüm çalışmaya devam ediyor."
	hedef := kuruluUyg()
	yeni, eski := hedef+".yeni", hedef+".eski"
	os.RemoveAll(yeni)
	os.RemoveAll(eski)
	defer os.RemoveAll(yeni)
	if err := uygulamayiAc(b, yeni); err != nil {
		return olmadi(err, kalan)
	}
	if c, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", yeni).CombinedOutput(); err != nil {
		return olmadi(fmt.Errorf("%w %s", err, c), "Yeni sürümün imzası bozuk çıktı, kurulmadı.")
	}
	if err := os.Rename(hedef, eski); err != nil {
		return olmadi(err, kalan)
	}
	if err := os.Rename(yeni, hedef); err != nil {
		os.Rename(eski, hedef)
		return olmadi(err, kalan)
	}
	os.RemoveAll(eski)
	return ""
}

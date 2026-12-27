package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestYenisi(t *testing.T) {
	for _, x := range [][3]string{
		{"v3.2.1", "3.2.0", "3.2.1"}, {"v3.10.0", "3.9.9", "3.10.0"}, {"v4.0.0", "3.2.0", "4.0.0"},
		{"v3.2.0", "3.2.0", ""}, {"v3.1.9", "3.2.0", ""}, {"v2.9.9", "3.0.0", ""},
		{"", "3.2.0", ""}, {"v3.3", "3.2.0", ""}, {"v9.a.0", "3.2.0", ""}, {"v9.0.0-beta", "3.2.0", ""},
	} {
		if s := yenisi(x[0], x[1]); s != x[2] {
			t.Errorf("yenisi(%q, %q) = %q, beklenen %q", x[0], x[1], s, x[2])
		}
	}
}

func zipYap(t *testing.T, dosyalar map[string]string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for ad, icerik := range dosyalar {
		w, err := z.Create(ad)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(icerik))
	}
	z.Close()
	return b.Bytes()
}

func TestUygulamayiAc(t *testing.T) {
	h := filepath.Join(t.TempDir(), "yeni.app")
	if err := uygulamayiAc(zipYap(t, map[string]string{"InternetGostergesi.app/Contents/Info.plist": "a", "OKU.txt": "b"}), h); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(h, "Contents", "Info.plist")); string(b) != "a" {
		t.Error("uygulama dosyası açılmadı")
	}
	if varMi(filepath.Join(h, "OKU.txt")) {
		t.Error("uygulama dışındaki dosya da açıldı")
	}
	d := t.TempDir()
	if uygulamayiAc(zipYap(t, map[string]string{"InternetGostergesi.app/../../kacak": "x"}), filepath.Join(d, "a", "b")) == nil || varMi(filepath.Join(d, "kacak")) {
		t.Error("klasör dışına yazan zip kabul edildi")
	}
	if uygulamayiAc(zipYap(t, map[string]string{"OKU.txt": "b"}), filepath.Join(d, "c")) == nil {
		t.Error("uygulamasız zip kabul edildi")
	}
}

package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const yolVPN = `Routing tables

Internet:
Destination        Gateway            Flags               Netif Expire
default            link#22            UCSg                utun4
default            192.168.1.1        UGScIg                en0
127                127.0.0.1          UCS                   lo0
`
const sayacCikti = `Name       Mtu   Network       Address            Ipkts Ierrs     Ibytes    Opkts Oerrs     Obytes  Coll
en0        1500  <Link#14>   3c:22:fb:aa:bb:cc  9000     0  %I%  5000     0  %O%     0
en0        1500  fe80::1cb%en fe80:e::1cb:           9000     -  %I%  5000     -  %O%     -
en0        1500  192.168.1     192.168.1.34         9000     -  %I%  5000     -  %O%     -
`

func sahte(i, o, acilis, nettop string) {
	komut = func(ad string, a ...string) string {
		switch filepath.Base(ad) {
		case "netstat":
			if a[0] == "-rn" {
				return yolVPN
			}
			return strings.NewReplacer("%I%", i, "%O%", o).Replace(sayacCikti)
		case "arp":
			return "? (192.168.1.1) at 02:00:5E:9:1:c8 on en0 ifscope [ethernet]\n"
		case "sysctl":
			return "{ sec = " + acilis + ", usec = 0 } Sat Dec 26 10:00:00 2026\n"
		case "nettop":
			return nettop
		case "ps":
			return "/Applications/Google Chrome.app/Contents/Frameworks/G.framework/Helpers/Google Chrome Helper.app/Contents/MacOS/Google Chrome Helper\n"
		}
		return ""
	}
}

func TestVPNAcikkenFizikselKart(t *testing.T) {
	sahte("1", "1", "5", "")
	a := bagliAg()
	if a == nil || a.Kart != "en0" || a.Modem != "192.168.1.1" || a.Kimlik != "02:00:5e:09:01:c8" {
		t.Fatalf("%+v", a)
	}
}

func TestAdim(t *testing.T) {
	progAralik = 0
	defer func() { progAralik = 55 * time.Second }()
	ev := func(string) string { return "Yurt" }
	m := Olcer{adlar: map[string]string{}}
	bekle := func(ne string, i, o uint64) map[string]Prog {
		t.Helper()
		ag, gi, g, p := m.adim(ev)
		if ag != "Yurt" || gi != i || g != o {
			t.Fatalf("%s: %s %d %d, beklenen %d %d", ne, ag, gi, g, i, o)
		}
		return p
	}
	sahte("5000000", "100000", "5", ",bytes_in,bytes_out,\nGoogle Chrome H.812,4000000,90000,\n")
	bekle("ilk okuma geçmişi saymaz", 0, 0)
	sahte("9000000", "150000", "5", ",bytes_in,bytes_out,\nGoogle Chrome H.812,7000000,120000,\n")
	p := bekle("artış", 4000000, 50000)
	if p["Google Chrome"] != (Prog{3000000, 30000}) {
		t.Fatalf("program: %+v", p)
	}
	sahte("9500000", "160000", "5", ",bytes_in,bytes_out,\nGoogle Chrome H.812,99000000,130000,\n")
	if p = bekle("program toplamı ağı aşamaz", 500000, 10000); p["Google Chrome"].I != 500000 {
		t.Fatalf("tavan: %+v", p)
	}
	sahte("9600000", "161000", "8", "")
	bekle("saat düzeltmesi yeniden açılış sayılmaz", 100000, 1000)
	sahte("1000", "1000", "99", "")
	bekle("yeniden açılışta sayaç sıfırlanır", 0, 0)
	sahte("4294000000", "2000", "99", "")
	bekle("büyük artış", 4293999000, 1000)
	sahte("32704", "3000", "99", "")
	bekle("4 GB'ta başa dönme", 1000000, 1000)
	ev = func(string) string { return "Kafe" }
	sahte("50000000", "9000", "99", "")
	if ag, i, _, _ := m.adim(ev); ag != "Kafe" || i != 0 {
		t.Fatalf("ağ değişince aradaki fark yeni ağa yazılmamalı: %s %d", ag, i)
	}
}

func TestIletiGecerli(t *testing.T) {
	id := strings.Repeat("a", 32)
	for ne, x := range map[string]struct {
		m  Ileti
		ok bool
	}{
		"düzgün":      {Ileti{V: 1, U: id, G: map[string]int64{"2026-12-20": 5}}, true},
		"eksi":        {Ileti{V: 1, U: id, G: map[string]int64{"2026-12-20": -5}}, false},
		"gün bozuk":   {Ileti{V: 1, U: id, G: map[string]int64{"../x": 5}}, false},
		"kimlik":      {Ileti{V: 1, U: "x", G: map[string]int64{}}, false},
		"paket aşırı": {Ileti{V: 1, U: id, G: map[string]int64{}, P: &Paket{Paket: 1e9, Yenilenme: 10}}, false},
	} {
		if iletiGecerli(&x.m) != x.ok {
			t.Error(ne)
		}
	}
}

func TestVisCoz(t *testing.T) {
	for g, b := range map[string]string{
		"M-DM-0nternet GM-CM-6stergesi": "İnternet Göstergesi",
		"IM-EM-^_M-DM-1k":               "Işık",
		"Google Chrome":                 "Google Chrome",
		"İnternet Göstergesi":           "İnternet Göstergesi",
		"BM-W Kayıt":                    "BM-W Kayıt", // çözülünce bozuk metin çıkıyor, olduğu gibi kalmalı
	} {
		if c := visCoz(g); c != b {
			t.Errorf("%q -> %q, beklenen %q", g, c, b)
		}
	}
}

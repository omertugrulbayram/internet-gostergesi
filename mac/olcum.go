package main

// macOS ölçümü. Geçmiş kullanım kaydı olmadığı için 20 saniyede bir ağ kartının sayacı okunur
// ve artış, o an bağlı olunan ağın bugününe yazılır. Ağ, modemin MAC adresinden tanınır:
// Wi-Fi adını okumak macOS'ta konum izni ister, bu istemez.

import (
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Denemede gerçek komutların yerine geçirilebilir.
var komut = func(ad string, arg ...string) string {
	c := exec.Command(ad, arg...)
	c.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // launchd dil ayarı vermez, Türkçe harfler bozulur
	b, err := c.Output()
	if err != nil {
		return ""
	}
	return string(b)
}

type Ag struct{ Kart, Modem, Kimlik string }

// Varsayılan yol: VPN açıkken de fiziksel karta (en*) bakılır.
func bagliAg() *Ag {
	for _, s := range strings.Split(komut("/usr/sbin/netstat", "-rn", "-f", "inet"), "\n") {
		f := strings.Fields(s)
		if len(f) < 4 || f[0] != "default" || net.ParseIP(f[1]) == nil || !strings.HasPrefix(f[3], "en") {
			continue
		}
		a := &Ag{Kart: f[3], Modem: f[1]}
		a.Kimlik = macAdresi(komut("/usr/sbin/arp", "-n", a.Modem))
		return a
	}
	return nil
}

var macRe = regexp.MustCompile(`\bat ([0-9a-f]{1,2}(?::[0-9a-f]{1,2}){5})\b`)

func macAdresi(s string) string {
	m := macRe.FindStringSubmatch(strings.ToLower(s))
	if m == nil {
		return ""
	}
	p := strings.Split(m[1], ":")
	for i := range p {
		if len(p[i]) == 1 {
			p[i] = "0" + p[i]
		}
	}
	return strings.Join(p, ":")
}

// netstat -ibn: Name Mtu Network [Address] Ipkts Ierrs Ibytes Opkts Oerrs Obytes Coll
func sayac(kart string) (i, o uint64, ok bool) {
	for _, s := range strings.Split(komut("/usr/sbin/netstat", "-ibn", "-I", kart), "\n") {
		f := strings.Fields(s)
		if len(f) < 10 || strings.TrimSuffix(f[0], "*") != kart || !strings.HasPrefix(f[2], "<Link#") {
			continue
		}
		i, e1 := strconv.ParseUint(f[len(f)-5], 10, 64)
		o, e2 := strconv.ParseUint(f[len(f)-2], 10, 64)
		return i, o, e1 == nil && e2 == nil
	}
	return 0, 0, false
}

var bootRe = regexp.MustCompile(`sec = (\d+)`)

func acilis() string {
	if m := bootRe.FindStringSubmatch(komut("/usr/sbin/sysctl", "-n", "kern.boottime")); m != nil {
		return m[1]
	}
	return ""
}

// Saat eşitlenince macOS açılış zamanını birkaç saniye oynatabiliyor; bu yeniden açılış sayılmamalı.
func ayniAcilis(a, b string) bool {
	x, e1 := strconv.ParseInt(a, 10, 64)
	y, e2 := strconv.ParseInt(b, 10, 64)
	return e1 == nil && e2 == nil && x-y <= 15 && y-x <= 15
}

// Sayaç bazı macOS sürümlerinde 4 GB'ta başa dönüyor.
func fark(once, simdi uint64) uint64 {
	const tur = 1 << 32
	if simdi >= once {
		return simdi - once
	}
	if once < tur && once > tur/2 {
		return tur - once + simdi
	}
	return 0
}

type Prog struct{ I, O uint64 }

// nettop: program başına birikmiş bayt. Satır: "Ad.pid,giren,çıkan,"
func programlar() map[string]Prog {
	r := map[string]Prog{}
	for _, s := range strings.Split(komut("/usr/bin/nettop", "-P", "-L", "1", "-x", "-t", "wifi", "-t", "wired", "-J", "bytes_in,bytes_out"), "\n") {
		f := strings.Split(strings.TrimSpace(s), ",")
		if len(f) < 3 {
			continue
		}
		for k := 0; k+2 < len(f); k++ { // başta saat sütunu olabilir
			n := strings.LastIndex(f[k], ".")
			if n <= 0 {
				continue
			}
			if _, e := strconv.Atoi(f[k][n+1:]); e != nil {
				continue
			}
			i, e1 := strconv.ParseUint(f[k+1], 10, 64)
			o, e2 := strconv.ParseUint(f[k+2], 10, 64)
			if e1 == nil && e2 == nil {
				r[f[k]] = Prog{i, o}
			}
			break
		}
	}
	return r
}

// ps, dil ayarı yoksa "İ" yerine "M-DM-0" yazar (vis biçimi). Geri çevirir; sonuç düzgün metin değilse dokunmaz.
func visCoz(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		switch {
		case strings.HasPrefix(s[i:], "M-^") && i+3 < len(s):
			b, i = append(b, 0x80|s[i+3]^0x40), i+3
		case strings.HasPrefix(s[i:], "M-") && i+2 < len(s):
			b, i = append(b, 0x80|s[i+2]), i+2
		default:
			b = append(b, s[i])
		}
	}
	if !utf8.Valid(b) {
		return s
	}
	return string(b)
}

// "/Applications/Google Chrome.app/…/Google Chrome Helper.app/…" -> "Google Chrome"
func programAdi(anahtar string) string {
	n := strings.LastIndex(anahtar, ".")
	yol := visCoz(strings.TrimSpace(komut("/bin/ps", "-p", anahtar[n+1:], "-o", "comm=")))
	if k := strings.Index(yol, ".app/"); k > 0 {
		return yol[strings.LastIndex(yol[:k], "/")+1 : k]
	}
	if yol != "" {
		return yol[strings.LastIndex(yol, "/")+1:]
	}
	return anahtar[:n]
}

type Durak struct { // son okunan sayaç; uygulama yeniden başlasa da aynı açılışta kaldığı yerden sürer
	Kart, Ag, Acilis string
	I, O             uint64
	An               int64
}

type Olcer struct {
	son    Durak
	prog   map[string]Prog
	progAn time.Time
	bekI   uint64 // programlara dağıtılacak, son program okumasından beri geçen toplam
	bekO   uint64
	adlar  map[string]string
}

// Bir ölçüm adımı: hangi ağ, kaç bayt, (dakikada bir) hangi programlar.
func (m *Olcer) adim(etiket func(string) string) (ag string, i, o uint64, uyg map[string]Prog) {
	a := bagliAg()
	if a == nil {
		return
	}
	ag = etiket(a.Kimlik)
	si, so, ok := sayac(a.Kart)
	if !ok {
		return
	}
	bt := acilis()
	if m.son.Kart == a.Kart && ayniAcilis(m.son.Acilis, bt) && m.son.Ag == ag {
		i, o = fark(m.son.I, si), fark(m.son.O, so)
	}
	m.son = Durak{a.Kart, ag, bt, si, so, time.Now().UnixMilli()}
	m.bekI += i
	m.bekO += o
	if time.Since(m.progAn) < progAralik {
		return
	}
	yeni := programlar()
	if m.prog != nil && len(yeni) > 0 {
		uyg = map[string]Prog{}
		var ti, to uint64
		for k, v := range yeni {
			e := m.prog[k]
			if v.I < e.I || v.O < e.O {
				continue
			}
			d := Prog{v.I - e.I, v.O - e.O}
			if d.I+d.O == 0 {
				continue
			}
			ad, var_ := m.adlar[k]
			if !var_ {
				ad = programAdi(k)
				m.adlar[k] = ad
			}
			p := uyg[ad]
			uyg[ad] = Prog{p.I + d.I, p.O + d.O}
			ti += d.I
			to += d.O
		}
		// Programların toplamı ağın toplamını aşamaz.
		for k, v := range uyg {
			if ti > m.bekI && ti > 0 {
				v.I = uint64(float64(v.I) * float64(m.bekI) / float64(ti))
			}
			if to > m.bekO && to > 0 {
				v.O = uint64(float64(v.O) * float64(m.bekO) / float64(to))
			}
			uyg[k] = v
		}
	}
	if len(yeni) > 0 {
		m.prog = yeni
	}
	m.bekI, m.bekO, m.progAn = 0, 0, time.Now()
	return
}

var progAralik = 55 * time.Second

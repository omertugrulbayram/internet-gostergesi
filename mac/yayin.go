package main

// Aynı Wi-Fi'daki göstergelerle konuşma. Windows sürümüyle aynı ileti (bkz. windows/Ortak.cs).

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const encok = 1400

type Kisi struct {
	Ad     string  `json:"ad"`
	Gb     float64 `json:"gb"`
	Gun    string  `json:"gun"`
	Tahmin bool    `json:"tahmin"`
}
type Paket struct {
	Paket     float64 `json:"paket"`
	Kalan     float64 `json:"kalan"`
	KalanGun  string  `json:"kalanGun"`
	Yenilenme int     `json:"yenilenme"`
	Kisiler   []Kisi  `json:"kisiler"`
	An        int64   `json:"an"`
	Yazan     string  `json:"yazan"`
	Sinirsiz  bool    `json:"sinirsiz"` // kotasız internet; 3.0 bu alanı tanımaz
}
type Ileti struct {
	V  int              `json:"v"`
	U  string           `json:"u"`
	Ad string           `json:"ad"`
	B  string           `json:"b,omitempty"` // sayımın başladığı gün
	G  map[string]int64 `json:"g"`
	P  *Paket           `json:"p"`
}

var gunRe = regexp.MustCompile(`^20\d\d-[01]\d-[0-3]\d$`)
var kimlikRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

func paketGecerli(p *Paket) bool {
	if p.Paket <= 0 || p.Paket > 100000 || p.Kalan < 0 || p.Kalan > 100000 || p.Yenilenme < 1 || p.Yenilenme > 31 || len(p.Kisiler) > 8 || p.KalanGun != "" && !gunRe.MatchString(p.KalanGun) {
		return false
	}
	for _, k := range p.Kisiler {
		if k.Gb < 0 || k.Gb > 100000 || utf8.RuneCountInString(k.Ad) > 24 || k.Gun != "" && !gunRe.MatchString(k.Gun) {
			return false
		}
	}
	return true
}
func iletiGecerli(m *Ileti) bool {
	if m.V != 1 || !kimlikRe.MatchString(m.U) || m.G == nil || len(m.G) > 70 || m.B != "" && !gunRe.MatchString(m.B) {
		return false
	}
	for g, v := range m.G {
		if !gunRe.MatchString(g) || v < 0 || v >= 5000000 {
			return false
		}
	}
	return m.P == nil || paketGecerli(m.P)
}
func kisalt(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

func (u *Uyg) dinle() {
	c, err := net.ListenPacket("udp4", u.dinleAdres)
	if err != nil {
		u.gunluk("dinleme: " + err.Error())
		return
	}
	b := make([]byte, encok+1)
	for {
		n, _, err := c.ReadFrom(b)
		if err != nil || n > encok || !u.evde() {
			continue
		}
		var m Ileti
		if json.Unmarshal(b[:n], &m) == nil && iletiGecerli(&m) && u.geldi(&m) {
			u.soyle()
		}
	}
}

func (u *Uyg) soyle() {
	if !u.evde() {
		return
	}
	m := u.iletim()
	b, _ := json.Marshal(m)
	for len(b) > encok && len(m.G) > 1 {
		g := make([]string, 0, len(m.G))
		for k := range m.G {
			g = append(g, k)
		}
		sort.Strings(g)
		delete(m.G, g[0])
		b, _ = json.Marshal(m)
	}
	hedef := u.gonderAdres
	if hedef == "" {
		a := bagliAg()
		if a == nil {
			return
		}
		y := yayinAdresi(a.Kart)
		if y == "" {
			return
		}
		hedef = y + ":47818"
	}
	c, err := net.Dial("udp4", hedef)
	if err == nil {
		_, err = c.Write(b)
		c.Close()
	}
	// Yerel ağ izni verilmemişse macOS gönderimi "no route to host" ile reddeder.
	u.kilit.Lock()
	u.izin = err == nil
	u.kilit.Unlock()
}

func yayinAdresi(kart string) string {
	n, err := net.InterfaceByName(kart)
	if err != nil {
		return ""
	}
	l, _ := n.Addrs()
	for _, a := range l {
		if ip, ok := a.(*net.IPNet); ok && ip.IP.To4() != nil {
			v, ms := ip.IP.To4(), net.IP(ip.Mask).To4()
			if ms == nil {
				continue
			}
			y := make(net.IP, 4)
			for k := range y {
				y[k] = v[k] | ^ms[k]
			}
			return y.String()
		}
	}
	return ""
}

func kimlik() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

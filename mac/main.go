// İnternet Göstergesi, macOS sürümü. Windows sürümüyle aynı ekranı ve aynı yerel ağ iletisini kullanır.
//
//	(boş)      kurulu değilse kurulum ekranı, kuruluysa göstergeyi açar
//	--arka     launchd'nin başlattığı arka plan süreci: ölçer, sunar, paylaşır
//	--deneme <klasör> <http kapısı> <dinle> <gönder> <sahte komut klasörü>   Mac olmadan deneme
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed gomulu/panel.html
var panel []byte

//go:embed gomulu/simge.ico
var simge []byte

const (
	etiket = "com.internetgostergesi.arka"
	paket  = "com.internetgostergesi.app"
	uygAdi = "İnternet Göstergesi.app"
	exeAdi = "InternetGostergesi"
)

type UygKaydi struct {
	ID string `json:"id"`
	I  uint64 `json:"i"`
	O  uint64 `json:"o"`
}
type GunKaydi struct {
	T   string     `json:"t"`
	I   uint64     `json:"i"`
	O   uint64     `json:"o"`
	Uyg []UygKaydi `json:"uyg"`
}
type Depo struct {
	Okundu  string                          `json:"okundu"`
	Adlar   map[string]string               `json:"adlar"`
	Aglar   map[string]map[string]*GunKaydi `json:"aglar"`
	Hatalar []string                        `json:"hatalar"`
	Bas     string                          `json:"bas"` // sayımın başladığı gün
	Son     Durak                           `json:"son"`
}
type Ayar struct {
	ID       string            `json:"id"`
	Ad       string            `json:"ad"`
	Superbox []string          `json:"superbox"`
	Ortak    Paket             `json:"ortak"`
	Modemler map[string]string `json:"modemler"` // modem MAC -> görünen ad
}
type Arkadas struct {
	Ad  string           `json:"ad"`
	Son int64            `json:"son"`
	B   string           `json:"b"`
	G   map[string]int64 `json:"g"`
}

type Uyg struct {
	kilit                   sync.Mutex
	klasor                  string
	kapi                    int
	dinleAdres, gonderAdres string
	depo                    Depo
	ayar                    Ayar
	arkadaslar              map[string]*Arkadas
	izin, kurulu, deneme    bool
	bagli                   string // şu anki ağın görünen adı
	olcer                   Olcer
	sonIstek                time.Time
	aralik                  time.Duration
	yeni                    string    // GitHub'daki daha yeni sürüm
	denetim                 time.Time // bir sonraki sürüm denetimi
	guncelKilit             sync.Mutex
}

func (u *Uyg) yol(ad string) string { return filepath.Join(u.klasor, ad) }
func (u *Uyg) adres() string        { return fmt.Sprintf("http://localhost:%d", u.kapi) }
func (u *Uyg) gunluk(s string) {
	f, err := os.OpenFile(u.yol("hata.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		fmt.Fprintln(f, time.Now().Format("2006-01-02T15:04:05"), s)
		f.Close()
	}
}
func oku(yol string, o any) {
	b, err := os.ReadFile(yol)
	if err == nil && json.Unmarshal(b, o) != nil {
		os.WriteFile(yol+".bozuk", b, 0o600)
	}
}
func kaydet(yol string, o any) {
	b, err := json.Marshal(o)
	if err == nil && os.WriteFile(yol+".tmp", b, 0o600) == nil {
		os.Rename(yol+".tmp", yol)
	}
}

func yeniUyg(klasor string) *Uyg {
	u := &Uyg{klasor: klasor, kapi: 47817, dinleAdres: ":47818", izin: true, aralik: 20 * time.Second, arkadaslar: map[string]*Arkadas{}}
	os.MkdirAll(klasor, 0o700)
	return u
}
func (u *Uyg) yukle() {
	u.ayar.Ortak = Paket{Paket: 1000, Yenilenme: 1}
	oku(u.yol("ayar.json"), &u.ayar)
	oku(u.yol("veri.json"), &u.depo)
	oku(u.yol("arkadaslar.json"), &u.arkadaslar)
	if u.ayar.ID == "" {
		u.ayar.ID = kimlik()
	}
	if u.ayar.Ad == "" {
		ad := strings.Fields(komut("/usr/bin/id", "-F"))
		if len(ad) > 0 {
			u.ayar.Ad = kisalt(ad[0], 24)
		}
	}
	if u.ayar.Modemler == nil {
		u.ayar.Modemler = map[string]string{}
	}
	if u.ayar.Superbox == nil {
		u.ayar.Superbox = []string{}
	}
	if u.ayar.Ortak.Kisiler == nil {
		u.ayar.Ortak.Kisiler = []Kisi{}
	}
	if u.depo.Adlar == nil {
		u.depo.Adlar = map[string]string{}
	}
	if u.depo.Aglar == nil {
		u.depo.Aglar = map[string]map[string]*GunKaydi{}
	}
	if u.depo.Hatalar == nil {
		u.depo.Hatalar = []string{}
	}
	u.olcer = Olcer{son: u.depo.Son, adlar: map[string]string{}}
	kaydet(u.yol("ayar.json"), u.ayar)
}

// Modemi tanınmayan ağlar tek satırda toplanır; adını okumak konum izni isterdi.
func (u *Uyg) agAdi(modem string) string {
	u.kilit.Lock()
	defer u.kilit.Unlock()
	if ad := u.ayar.Modemler[modem]; modem != "" && ad != "" {
		return ad
	}
	return "Diğer ağlar"
}
func (u *Uyg) evde() bool {
	u.kilit.Lock()
	defer u.kilit.Unlock()
	return u.kurulu && icinde(u.ayar.Superbox, u.bagli)
}
func icinde(l []string, s string) bool {
	for _, x := range l {
		if x == s && s != "" {
			return true
		}
	}
	return false
}

func (u *Uyg) olc() {
	ag, i, o, uyg := u.olcer.adim(u.agAdi)
	u.kilit.Lock()
	defer u.kilit.Unlock()
	u.bagli = ag
	simdi := time.Now()
	u.depo.Okundu = simdi.Format("2006-01-02T15:04:05-07:00")
	if ag == "" {
		return
	}
	gun := simdi.Format("2006-01-02")
	if u.depo.Bas == "" {
		u.depo.Bas = gun
	}
	if u.depo.Aglar[ag] == nil {
		u.depo.Aglar[ag] = map[string]*GunKaydi{}
	}
	g := u.depo.Aglar[ag][gun]
	if g == nil {
		g = &GunKaydi{T: gun, Uyg: []UygKaydi{}}
		u.depo.Aglar[ag][gun] = g
	}
	g.I += i
	g.O += o
	for ad, v := range uyg {
		u.depo.Adlar[ad] = ad
		k := sort.Search(len(g.Uyg), func(k int) bool { return g.Uyg[k].ID >= ad })
		if k == len(g.Uyg) || g.Uyg[k].ID != ad {
			g.Uyg = append(g.Uyg, UygKaydi{})
			copy(g.Uyg[k+1:], g.Uyg[k:])
			g.Uyg[k] = UygKaydi{ID: ad}
		}
		g.Uyg[k].I += v.I
		g.Uyg[k].O += v.O
	}
	u.depo.Son = u.olcer.son
	kaydet(u.yol("veri.json"), u.depo)
}

func (u *Uyg) iletim() *Ileti {
	u.kilit.Lock()
	defer u.kilit.Unlock()
	m := &Ileti{V: 1, U: u.ayar.ID, Ad: u.ayar.Ad, B: u.depo.Bas, G: map[string]int64{}}
	if u.ayar.Ortak.An > 0 {
		p := u.ayar.Ortak
		m.P = &p
	}
	ilk := time.Now().AddDate(0, 0, -31).Format("2006-01-02")
	for _, a := range u.ayar.Superbox {
		for t, g := range u.depo.Aglar[a] {
			if t >= ilk {
				m.G[t] += int64((g.I + g.O) / 1048576)
			}
		}
	}
	return m
}

// Dönüş: karşı taraf uzun süredir ortada yoktuysa ona da kendimizi söyleyelim.
func (u *Uyg) geldi(m *Ileti) bool {
	u.kilit.Lock()
	defer u.kilit.Unlock()
	if m.U == u.ayar.ID {
		return false
	}
	a, simdi := u.arkadaslar[m.U], time.Now().UnixMilli()
	if a == nil {
		if len(u.arkadaslar) >= 20 {
			return false
		}
		a = &Arkadas{G: map[string]int64{}}
		u.arkadaslar[m.U] = a
	}
	tanis := simdi-a.Son > 90000
	a.Ad, a.Son, a.B = kisalt(m.Ad, 24), simdi, m.B
	for t, v := range m.G {
		a.G[t] = v
	}
	kaydet(u.yol("arkadaslar.json"), u.arkadaslar)
	if m.P != nil && m.P.An > u.ayar.Ortak.An && m.P.An < simdi+3600000 {
		u.ayar.Ortak = *m.P
		if u.ayar.Ortak.Kisiler == nil {
			u.ayar.Ortak.Kisiler = []Kisi{}
		}
		kaydet(u.yol("ayar.json"), u.ayar)
	}
	return tanis
}

/* ---------- yerel sunucu ---------- */

func (u *Uyg) yaz(w http.ResponseWriter, o any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(o)
}

func (u *Uyg) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	koken := r.Header.Get("Origin")
	// Başka bir site bu kapıya istek atıp verileri okuyamasın, ayar değiştiremesin.
	if r.Host != fmt.Sprintf("localhost:%d", u.kapi) || koken != "" && koken != u.adres() || r.Method != "GET" && koken == "" {
		w.WriteHeader(403)
		return
	}
	u.kilit.Lock()
	u.sonIstek = time.Now()
	u.kilit.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	var govde []byte
	if r.Method == "POST" {
		govde, _ = io.ReadAll(io.LimitReader(r.Body, 20001))
		if len(govde) > 20000 {
			w.WriteHeader(413)
			return
		}
	}
	switch r.Method + " " + r.URL.Path {
	case "GET /":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(panel)
	case "GET /favicon.ico":
		w.Header().Set("Content-Type", "image/x-icon")
		w.Write(simge)
	case "GET /canli":
		a, i, o := bagliAg(), uint64(0), uint64(0)
		ad := ""
		if a != nil {
			i, o, _ = sayac(a.Kart)
			ad = u.agAdi(a.Kimlik)
		}
		u.yaz(w, map[string]any{"ag": ad, "i": i, "o": o, "an": time.Now().UnixMilli()})
	case "GET /veri":
		u.kilit.Lock()
		adlar := []string{}
		for _, ad := range u.ayar.Modemler {
			if !icinde(adlar, ad) {
				adlar = append(adlar, ad)
			}
		}
		sort.Strings(adlar)
		b, _ := json.Marshal(map[string]any{"okuyor": false, "depo": u.depo, "arkadaslar": u.arkadaslar, "ayar": u.ayar, "durum": map[string]any{
			"platform": "mac", "kurulu": u.kurulu, "eskiVar": varMi(kuruluExe()), "izin": u.izin, "bagli": u.bagli, "surum": surum, "yeni": u.yeni, "basladi": basladi, "aglar": adlar, "acilis": acilisVar(), "bas": u.depo.Bas}})
		u.kilit.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	case "POST /ayar":
		var y Ayar
		if json.Unmarshal(govde, &y) != nil || !u.ayarYaz(&y) {
			w.WriteHeader(400)
			return
		}
		u.yaz(w, struct{}{})
		go u.soyle()
	case "POST /unut":
		u.kilit.Lock()
		delete(u.arkadaslar, string(govde))
		kaydet(u.yol("arkadaslar.json"), u.arkadaslar)
		u.kilit.Unlock()
		u.yaz(w, struct{}{})
	case "POST /acilis":
		if !u.deneme {
			ajanYaz(string(govde) == "1")
		}
		u.yaz(w, struct{}{})
	case "POST /izin":
		komut("/usr/bin/open", "x-apple.systempreferences:com.apple.preference.security?Privacy_LocalNetwork")
		u.soyle()
		u.yaz(w, map[string]any{"izin": false})
	case "POST /guncel":
		hata := ""
		if err := u.denetle(); err != nil {
			u.gunluk("sürüm denetimi: " + err.Error())
			hata = "GitHub'a ulaşılamadı."
		}
		u.kilit.Lock()
		yeni := u.yeni
		u.kilit.Unlock()
		u.yaz(w, map[string]any{"yeni": yeni, "hata": hata})
	case "POST /guncelle":
		hata := u.guncelle()
		u.yaz(w, map[string]any{"hata": hata})
		if hata == "" {
			// Hata koduyla çıkınca launchd (KeepAlive) süreci yeni dosyadan yeniden başlatır.
			go func() { time.Sleep(300 * time.Millisecond); os.Exit(3) }()
		}
	case "POST /kur":
		var k struct {
			Ad, Ag string
			Acilis bool
			Paket  *Paket
		}
		if u.kurulu || json.Unmarshal(govde, &k) != nil {
			w.WriteHeader(409)
			return
		}
		if err := u.kur(k.Ad, k.Ag, k.Acilis, k.Paket); err != nil {
			u.gunluk("kurulum: " + err.Error())
			w.WriteHeader(500)
			io.WriteString(w, err.Error())
			return
		}
		u.yaz(w, struct{}{})
		go func() { time.Sleep(300 * time.Millisecond); ajanBaslat(); os.Exit(0) }()
	case "POST /kaldir":
		u.yaz(w, struct{}{})
		if !u.deneme {
			go func() { time.Sleep(300 * time.Millisecond); u.kaldir() }()
		}
	case "POST /cik":
		u.yaz(w, struct{}{})
		go func() { time.Sleep(200 * time.Millisecond); os.Exit(0) }()
	default:
		w.WriteHeader(404)
	}
}

func (u *Uyg) ayarYaz(y *Ayar) bool {
	u.kilit.Lock()
	defer u.kilit.Unlock()
	for i := range y.Ortak.Kisiler {
		y.Ortak.Kisiler[i].Ad = kisalt(y.Ortak.Kisiler[i].Ad, 24)
	}
	if y.Ortak.Kisiler == nil {
		y.Ortak.Kisiler = []Kisi{}
	}
	if !paketGecerli(&y.Ortak) {
		return false
	}
	if ad := kisalt(y.Ad, 24); ad != "" {
		u.ayar.Ad = ad
	}
	if len(y.Superbox) > 0 && len(y.Superbox) <= 4 {
		u.ayar.Superbox = y.Superbox
	}
	y.Ortak.An, y.Ortak.Yazan = u.ayar.Ortak.An, u.ayar.Ortak.Yazan
	a, _ := json.Marshal(y.Ortak)
	b, _ := json.Marshal(u.ayar.Ortak)
	if !bytes.Equal(a, b) {
		y.Ortak.An, y.Ortak.Yazan = max(time.Now().UnixMilli(), u.ayar.Ortak.An+1), u.ayar.ID
		u.ayar.Ortak = y.Ortak
	}
	kaydet(u.yol("ayar.json"), u.ayar)
	return true
}

func (u *Uyg) sun() bool {
	var l []net.Listener
	for _, a := range []string{"127.0.0.1", "[::1]"} {
		if x, err := net.Listen("tcp", fmt.Sprintf("%s:%d", a, u.kapi)); err == nil {
			l = append(l, x)
		} else if a == "127.0.0.1" {
			return false
		}
	}
	for _, x := range l {
		go http.Serve(x, u)
	}
	return true
}

/* ---------- kurulum ---------- */

func ev() string { h, _ := os.UserHomeDir(); return h }
func veriKlasoru() string {
	return filepath.Join(ev(), "Library", "Application Support", "InternetGostergesi")
}
func kuruluUyg() string   { return filepath.Join(ev(), "Applications", uygAdi) }
func kuruluExe() string   { return filepath.Join(kuruluUyg(), "Contents", "MacOS", exeAdi) }
func plistYolu() string   { return filepath.Join(ev(), "Library", "LaunchAgents", etiket+".plist") }
func varMi(y string) bool { _, e := os.Stat(y); return e == nil }
func alan() string        { return fmt.Sprintf("gui/%d", os.Getuid()) }

func ayni(a, b string) bool {
	x, e1 := os.Stat(a)
	y, e2 := os.Stat(b)
	return e1 == nil && e2 == nil && os.SameFile(x, y)
}

func (u *Uyg) kur(ad, ag string, acilis bool, p *Paket) error {
	ben, err := os.Executable()
	if err != nil {
		return err
	}
	kaynak := filepath.Dir(filepath.Dir(filepath.Dir(ben))) // …/X.app/Contents/MacOS/exe
	if !strings.HasSuffix(kaynak, ".app") {
		return fmt.Errorf("uygulama paketi bulunamadı: %s", kaynak)
	}
	a := bagliAg()
	if a == nil || a.Kimlik == "" {
		return fmt.Errorf("Wi-Fi'a bağlı değilsin ya da modem tanınamadı")
	}
	// Yanına kopyala, sonra yer değiştir: yarım kalan kopya çalışan sürümü bozmasın.
	hedef, yeni := kuruluUyg(), kuruluUyg()+".yeni"
	os.RemoveAll(yeni)
	if err := agacKopyala(kaynak, yeni); err != nil {
		return err
	}
	if err := os.RemoveAll(hedef); err != nil {
		return err
	}
	if err := os.Rename(yeni, hedef); err != nil {
		return err
	}
	u.kilit.Lock()
	if ad = kisalt(ad, 24); ad != "" {
		u.ayar.Ad = ad
	}
	if ag = kisalt(ag, 32); ag == "" {
		ag = "Ev interneti"
	}
	u.ayar.Modemler[a.Kimlik] = ag
	u.ayar.Superbox = []string{ag}
	u.ilkPaket(p)
	kaydet(u.yol("ayar.json"), u.ayar)
	u.kilit.Unlock()
	return ajanYaz(acilis)
}

// Kurulumda yazılan paket. an=1: arkadaşların daha önce yazdığı paket varsa onlarınki geçerli kalsın.
func (u *Uyg) ilkPaket(p *Paket) {
	if p == nil || u.ayar.Ortak.An != 0 {
		return
	}
	if p.Kisiler = []Kisi{}; paketGecerli(p) {
		p.An, p.Yazan = 1, u.ayar.ID
		u.ayar.Ortak = *p
	}
}

func agacKopyala(kaynak, hedef string) error {
	return filepath.WalkDir(kaynak, func(y string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, _ := filepath.Rel(kaynak, y)
		h := filepath.Join(hedef, r)
		if d.IsDir() {
			return os.MkdirAll(h, 0o755)
		}
		b, err := os.ReadFile(y)
		if err != nil {
			return err
		}
		i, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(h, b, i.Mode().Perm())
	})
}

func plist(acilista bool) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>` + etiket + `</string>
<key>AssociatedBundleIdentifiers</key><array><string>` + paket + `</string></array>
<key>ProgramArguments</key><array><string>` + kuruluExe() + `</string><string>--arka</string></array>
<key>RunAtLoad</key><` + fmt.Sprint(acilista) + `/>
<key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
<key>ProcessType</key><string>Background</string>
</dict></plist>
`
}
func ajanYaz(acilista bool) error {
	os.MkdirAll(filepath.Dir(plistYolu()), 0o755)
	return os.WriteFile(plistYolu(), []byte(plist(acilista)), 0o644)
}
func acilisVar() bool {
	b, _ := os.ReadFile(plistYolu())
	return strings.Contains(string(b), "<key>RunAtLoad</key><true/>")
}
func ajanBaslat() {
	komut("/bin/launchctl", "bootout", alan()+"/"+etiket)
	for k := 0; k < 10; k++ { // bootout bitmeden bootstrap "zaten yüklü" diyebiliyor
		if exec.Command("/bin/launchctl", "bootstrap", alan(), plistYolu()).Run() == nil {
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	komut("/bin/launchctl", "kickstart", alan()+"/"+etiket)
}

func (u *Uyg) kaldir() {
	os.RemoveAll(u.klasor)
	os.RemoveAll(kuruluUyg())
	os.Remove(plistYolu())
	komut("/bin/launchctl", "bootout", alan()+"/"+etiket) // bu süreci de kapatır
	os.Exit(0)
}

func (u *Uyg) pencere() {
	if varMi("/Applications/Google Chrome.app") {
		komut("/usr/bin/open", "-na", "Google Chrome", "--args", "--app="+u.adres()+"/", "--window-size=1240,900")
		return
	}
	komut("/usr/bin/open", u.adres()+"/")
}

func calisiyor(adres string) bool {
	c := http.Client{Timeout: time.Second}
	r, err := c.Get(adres + "/canli")
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

func (u *Uyg) dongu() {
	for k := 0; ; k++ {
		u.olc()
		if k%3 == 0 {
			u.soyle()
		}
		if u.denetimVakti() {
			go func() {
				if err := u.denetle(); err != nil {
					u.gunluk("sürüm denetimi: " + err.Error())
				}
			}()
		}
		time.Sleep(u.aralik)
	}
}

func main() {
	arg := os.Args[1:]
	switch {
	case len(arg) == 6 && arg[0] == "--deneme":
		u := yeniUyg(arg[1])
		fmt.Sscan(arg[2], &u.kapi)
		u.dinleAdres, u.gonderAdres, u.kurulu, u.deneme, u.aralik = "127.0.0.1:"+arg[3], "127.0.0.1:"+arg[4], true, true, 1*time.Second
		progAralik = 2 * time.Second
		sahte := arg[5]
		komut = func(ad string, a ...string) string {
			b, _ := os.ReadFile(filepath.Join(sahte, filepath.Base(ad)+".txt"))
			return string(b)
		}
		u.yukle()
		if !u.sun() {
			fmt.Println("kapı dolu")
			os.Exit(1)
		}
		go u.dinle()
		u.dongu()

	case len(arg) == 1 && arg[0] == "--arka":
		u := yeniUyg(veriKlasoru())
		u.kurulu = true
		u.yukle()
		for k := 0; !u.sun(); k++ { // kurulum süreci kapıyı bırakana kadar bekle
			if k > 40 {
				u.gunluk("kapı alınamadı")
				os.Exit(1)
			}
			time.Sleep(250 * time.Millisecond)
		}
		go u.dinle()
		u.dongu()

	default:
		u := yeniUyg(veriKlasoru())
		ben, _ := os.Executable()
		if ayni(ben, kuruluExe()) {
			if !calisiyor(u.adres()) {
				ajanBaslat()
				for k := 0; k < 40 && !calisiyor(u.adres()); k++ {
					time.Sleep(250 * time.Millisecond)
				}
			}
			u.pencere()
			return
		}
		// Kurulum ekranı. Arkada çalışan eski sürüm varsa yerini alır.
		u.yukle()
		if q, err := http.NewRequest("POST", u.adres()+"/cik", nil); err == nil {
			q.Header.Set("Origin", u.adres())
			c := http.Client{Timeout: time.Second}
			if r, err := c.Do(q); err == nil {
				r.Body.Close()
			}
		}
		for k := 0; !u.sun(); k++ {
			if k > 40 {
				os.Exit(1)
			}
			time.Sleep(250 * time.Millisecond)
		}
		if a := bagliAg(); a != nil && a.Kimlik != "" {
			u.bagli = u.agAdi(a.Kimlik)
		}
		u.sonIstek = time.Now()
		u.pencere()
		for {
			time.Sleep(5 * time.Second)
			u.kilit.Lock()
			bos := time.Since(u.sonIstek)
			u.kilit.Unlock()
			if bos > 10*time.Minute {
				if varMi(plistYolu()) {
					ajanBaslat() // güncellemeden vazgeçildi, eskisi çalışmaya devam etsin
				}
				return
			}
		}
	}
}

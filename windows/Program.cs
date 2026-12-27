// İnternet Göstergesi, Windows sürümü: tek exe. Kurulu değilken kurulum ekranını, kuruluyken göstergeyi açar.
//   (boş)         pencereyi açar
//   --arka        pencere açmadan arka planda başlar (Windows açılışı)
//   --devral      kurulumdan sonra kapıyı eski süreçten devralır
//   --kaldir      uygulamayı kaldırır
//   --deneme <klasör> <http kapısı> <dinle> <gönder>   aynı bilgisayarda deneme, yalnız 127.0.0.1
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Net;
using System.Net.NetworkInformation;
using System.Reflection;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;
using Microsoft.Win32;
using Baglanti = Windows.Networking.Connectivity.NetworkInformation;

namespace InternetGostergesi
{
    static partial class Program
    {
        const string AD = "İnternet Göstergesi", DUVAR = "Internet Gostergesi", KOK = "InternetGostergesi";
        const string RUN = @"Software\Microsoft\Windows\CurrentVersion\Run", KALDIR = @"Software\Microsoft\Windows\CurrentVersion\Uninstall\" + KOK;
        static readonly string Yerel = Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData);
        static readonly string KurulumKlasoru = Path.Combine(Yerel, "Programs", KOK), KuruluExe = Path.Combine(KurulumKlasoru, KOK + ".exe");
        static readonly string Ben = Assembly.GetExecutingAssembly().Location;

        static string klasor = Path.Combine(Yerel, KOK);
        static int kapi = 47817; static bool deneme;
        static string adres => "http://localhost:" + kapi;
        static Depo depo; static Ayar ayar; static Dictionary<string, Arkadas> arkadaslar;
        static Yayin yayin; static bool izin;
        static Task okuma = Task.CompletedTask; static DateTime sonOkuma = DateTime.MinValue;
        static bool Kurulu => deneme || string.Equals(Ben, KuruluExe, StringComparison.OrdinalIgnoreCase);
        static string Yol(string ad) => Path.Combine(klasor, ad);
        static long Simdi => DateTimeOffset.UtcNow.ToUnixTimeMilliseconds();

        [STAThread]
        static void Main(string[] args)
        {
            if (args.Contains("--kaldir")) { Kaldir(args.Contains("--sessiz")); return; }
            int dinle = 47818, gonder = 47818;
            int d = Array.IndexOf(args, "--deneme");
            if (d >= 0) { deneme = true; klasor = args[d + 1]; kapi = int.Parse(args[d + 2]); dinle = int.Parse(args[d + 3]); gonder = int.Parse(args[d + 4]); }
            Directory.CreateDirectory(klasor);

            var sunucu = Baslat(args.Contains("--devral"));
            if (sunucu == null) { PencereAc(); return; } // zaten çalışıyor

            depo = Json.Dosya<Depo>(Yol("veri.json"));
            arkadaslar = Json.Dosya<Dictionary<string, Arkadas>>(Yol("arkadaslar.json"));
            ayar = AyarOku();
            yayin = new Yayin(dinle, gonder, deneme, Iletim, Geldi, Evde);
            izin = deneme || Kurulu && IzinVar();
            if (izin) yayin.DinlemeyeBasla();

            if (Kurulu && !deneme) Task.Run((Action)GuncellemeSonrasi);
            Task.Run(() => Sun(sunucu));
            Task.Run(Dongu);
            if (!args.Contains("--arka") && !args.Contains("--devral") && !deneme) PencereAc();
            if (deneme) Thread.Sleep(Timeout.Infinite);
            Application.EnableVisualStyles();
            using (var t = Tepsi()) Application.Run();
        }

        static HttpListener Baslat(bool devral)
        {
            // Başka klasörden açılan yeni sürüm, arkada çalışan kurulu sürümün yerine geçer.
            bool yerineGec = !deneme && !Kurulu, istendi = false;
            for (int k = 0; ; k++)
            {
                var s = new HttpListener(); s.Prefixes.Add(adres + "/");
                try { s.Start(); return s; }
                catch (HttpListenerException) { s.Close(); }
                if (!(devral || yerineGec) || k > 40) return null;
                if (yerineGec && !istendi) { istendi = true; try { var c = new WebClient(); c.Headers["Origin"] = adres; c.UploadString(adres + "/cik", ""); } catch { } }
                Thread.Sleep(250);
            }
        }

        static Ayar AyarOku()
        {
            var a = Json.Dosya<Ayar>(Yol("ayar.json"));
            try
            {   // 1. sürümün ayarını taşı
                var e = File.Exists(Yol("ayar.json")) ? Json.Oku<Dictionary<string, object>>(File.ReadAllText(Yol("ayar.json"))) : null;
                if (e != null && e.ContainsKey("paket"))
                {
                    string bugun = Kayit.GunAdi(DateTimeOffset.Now);
                    a.ortak.paket = Convert.ToDouble(e["paket"]); a.ortak.kalan = Convert.ToDouble(e["kalan"]); a.ortak.kalanGun = bugun;
                    foreach (Dictionary<string, object> k in (System.Collections.ArrayList)e["kisiler"])
                        a.ortak.kisiler.Add(new Kisi { ad = Yayin.Kisalt((string)k["ad"], 24), gb = Convert.ToDouble(k["gb"]), gun = bugun, tahmin = (string)k["ad"] == "Arkadaşlar" });
                    a.ortak.an = Simdi; a.ortak.yazan = a.id;
                    File.Copy(Yol("ayar.json"), Yol("ayar-v1.json"), true);
                }
            }
            catch { }
            if (a.ad == "") a.ad = Yayin.Kisalt(Environment.UserName, 24);
            Json.Kaydet(a, Yol("ayar.json")); // kimlik ilk açılışta sabitlensin
            return a;
        }

        static string BagliAg() { try { return Baglanti.GetInternetConnectionProfile()?.ProfileName; } catch { return null; } }
        static bool Evde() { var b = BagliAg(); lock (ayar) return Kurulu && b != null && ayar.superbox.Contains(b); }

        /* ---------- arka plan ---------- */
        static async Task Dongu()
        {
            for (int k = 0; ; k++)
            {
                if (Kurulu && DateTime.UtcNow - sonOkuma > TimeSpan.FromMinutes(20)) Oku();
                if (Kurulu && !deneme && DateTime.UtcNow > denetimVakti) _ = Task.Run(() => { try { Denetle(); } catch (Exception e) { Gunluk("sürüm denetimi " + e.Message); } });
                yayin.Soyle();
                await Task.Delay(deneme ? 2000 : 60000);
            }
        }

        static void Oku()
        {
            lock (klasor)
            {
                if (!okuma.IsCompleted) return;
                okuma = Task.Run(async () =>
                {
                    try { await Kayit.Guncelle(depo); lock (depo) Json.Kaydet(depo, Yol("veri.json")); }
                    catch (Exception e) { Gunluk("okuma " + e); }
                    sonOkuma = DateTime.UtcNow; yayin.Soyle();
                });
            }
        }
        static void Gunluk(string s) { try { File.AppendAllText(Yol("hata.log"), DateTime.Now.ToString("s") + " " + s + "\r\n"); } catch { } }

        static Ileti Iletim()
        {
            var g = new Dictionary<string, long>(); string ilk = Kayit.GunAdi(DateTimeOffset.Now.AddDays(-31));
            List<string> sb; Ileti m;
            lock (ayar) { sb = ayar.superbox.ToList(); m = new Ileti { v = 1, u = ayar.id, ad = ayar.ad, g = g, p = ayar.ortak.an > 0 ? ayar.ortak : null }; }
            lock (depo) foreach (var a in sb) if (depo.aglar.TryGetValue(a, out var gunler)) foreach (var x in gunler.Where(x => string.CompareOrdinal(x.Key, ilk) >= 0))
                { g.TryGetValue(x.Key, out var once); g[x.Key] = once + (x.Value.i + x.Value.o) / 1048576; }
            return m;
        }

        // Dönüş: karşı taraf uzun süredir ortada yoktuysa ona da kendimizi söyleyelim.
        static bool Geldi(Ileti m)
        {
            lock (ayar) if (m.u == ayar.id) return false;
            bool tanis;
            lock (arkadaslar)
            {
                if (!arkadaslar.TryGetValue(m.u, out var a)) { if (arkadaslar.Count >= 20) return false; arkadaslar[m.u] = a = new Arkadas(); }
                tanis = Simdi - a.son > 90000;
                a.ad = Yayin.Kisalt(m.ad, 24); a.son = Simdi; a.b = m.b ?? "";
                foreach (var x in m.g) a.g[x.Key] = x.Value;
                Json.Kaydet(arkadaslar, Yol("arkadaslar.json"));
            }
            lock (ayar) if (m.p != null && m.p.an > ayar.ortak.an && m.p.an < Simdi + 3600000) { ayar.ortak = m.p; Json.Kaydet(ayar, Yol("ayar.json")); }
            return tanis;
        }

        /* ---------- yerel sunucu ---------- */
        static async Task Sun(HttpListener s)
        {
            while (true)
            {
                var c = await s.GetContextAsync();
                var is_ = Isle(c);
                if (!c.Request.Url.AbsolutePath.StartsWith("/guncel")) await is_; // indirme sürerken ekran beklemesin
            }
        }
        static async Task Isle(HttpListenerContext c)
        {
            try { await Cevapla(c); }
            catch (Exception e) { Gunluk(c.Request.RawUrl + " " + e); try { c.Response.StatusCode = 500; c.Response.Close(); } catch { } }
        }

        static async Task Cevapla(HttpListenerContext c)
        {
            var q = c.Request; string koken = q.Headers["Origin"];
            // Başka bir site bu kapıya istek atıp verileri okuyamasın, ayar değiştiremesin.
            if (q.UserHostName != "localhost:" + kapi || koken != null && koken != adres || q.HttpMethod != "GET" && koken == null) { Kapat(c, 403); return; }
            switch (q.HttpMethod + " " + q.Url.AbsolutePath)
            {
                case "GET /": await Gonder(c, Kaynak("panel.html"), "text/html; charset=utf-8"); break;
                case "GET /favicon.ico": await Gonder(c, Kaynak("simge.ico"), "image/x-icon"); break;
                case "GET /canli": await Yaz(c, Canli()); break;
                case "GET /veri":
                    if (DateTime.UtcNow - sonOkuma > TimeSpan.FromMinutes(2)) Oku();
                    string d, a, y; lock (depo) d = Json.Yaz(depo); lock (arkadaslar) a = Json.Yaz(arkadaslar); lock (ayar) y = Json.Yaz(ayar);
                    await Gonder(c, Encoding.UTF8.GetBytes("{\"okuyor\":" + (okuma.IsCompleted ? "false" : "true") + ",\"depo\":" + d + ",\"arkadaslar\":" + a + ",\"ayar\":" + y + ",\"durum\":" + Json.Yaz(Durum()) + "}"), "application/json"); break;
                case "POST /ayar": AyarYaz(Json.Oku<Ayar>(Govde(q))); await Yaz(c, new { }); yayin.Soyle(); break;
                case "POST /unut": var kim = Govde(q); lock (arkadaslar) { arkadaslar.Remove(kim); Json.Kaydet(arkadaslar, Yol("arkadaslar.json")); } await Yaz(c, new { }); break;
                case "POST /acilis": AcilisYaz(Govde(q) == "1"); await Yaz(c, new { }); break;
                case "POST /izin": await Task.Run((Action)IzinIste); await Yaz(c, new { izin }); break;
                case "POST /guncel":
                    string sorun = await Task.Run(() => { try { Denetle(); return ""; } catch (Exception e) { Gunluk("sürüm denetimi " + e.Message); return "GitHub'a ulaşılamadı."; } });
                    await Yaz(c, new { yeni = yeniSurum, hata = sorun }); break;
                case "POST /guncelle":
                    string olmadi = await Task.Run((Func<string>)Guncelle);
                    await Yaz(c, new { hata = olmadi }); if (olmadi == "") Environment.Exit(0); break;
                case "POST /kur":
                    if (Kurulu) { Kapat(c, 409); return; }
                    var k = Json.Oku<Dictionary<string, object>>(Govde(q));
                    Kur(Yayin.Kisalt(k["ad"] as string, 24), k["ag"] as string, Equals(k["acilis"], true), !k.ContainsKey("izin") || Equals(k["izin"], true));
                    if (k.ContainsKey("paket")) IlkPaket(Json.Oku<Paket>(Json.Yaz(k["paket"])));
                    await Yaz(c, new { });
                    Process.Start(KuruluExe, "--devral"); Environment.Exit(0); break;
                case "POST /cik": await Yaz(c, new { }); Environment.Exit(0); break;
                default: Kapat(c, 404); break;
            }
        }

        static string Govde(HttpListenerRequest q)
        {
            using (var o = new StreamReader(q.InputStream, Encoding.UTF8)) { var t = new char[20001]; int n = o.ReadBlock(t, 0, t.Length); if (n > 20000) throw new InvalidDataException("istek büyük"); return new string(t, 0, n); }
        }
        static void Kapat(HttpListenerContext c, int kod) { c.Response.StatusCode = kod; c.Response.Close(); }
        static Task Yaz(HttpListenerContext c, object o) => Gonder(c, Encoding.UTF8.GetBytes(Json.Yaz(o)), "application/json");
        static async Task Gonder(HttpListenerContext c, byte[] b, string tur)
        {
            c.Response.ContentType = tur; c.Response.Headers["Cache-Control"] = "no-store"; c.Response.ContentLength64 = b.Length;
            await c.Response.OutputStream.WriteAsync(b, 0, b.Length); c.Response.Close();
        }
        static byte[] Kaynak(string ad) { using (var s = Assembly.GetExecutingAssembly().GetManifestResourceStream(ad)) using (var m = new MemoryStream()) { s.CopyTo(m); return m.ToArray(); } }

        static object Durum() => new
        {
            kurulu = Kurulu, eskiVar = File.Exists(KuruluExe), izin, evde = Evde(), bagli = BagliAg(), surum = SURUM, yeni = yeniSurum, basladi = Basladi, platform = "windows",
            aglar = Baglanti.GetConnectionProfiles().Where(p => p.IsWlanConnectionProfile || p.NetworkAdapter?.IanaInterfaceType == 6).Select(p => p.ProfileName).Distinct().ToList(),
            acilis = AcilisVar()
        };

        // Bağlı ağ kartının açılıştan beri saydığı bayt; hız sayfada iki okuma arasından hesaplanır.
        static object Canli()
        {
            var p = Baglanti.GetInternetConnectionProfile(); string kart = p?.NetworkAdapter?.NetworkAdapterId.ToString("B");
            var s = NetworkInterface.GetAllNetworkInterfaces().FirstOrDefault(x => string.Equals(x.Id, kart, StringComparison.OrdinalIgnoreCase))?.GetIPStatistics();
            return new { ag = p?.ProfileName, i = s?.BytesReceived ?? 0, o = s?.BytesSent ?? 0, an = Simdi };
        }

        static void AyarYaz(Ayar y)
        {
            lock (ayar)
            {
                if (!string.IsNullOrWhiteSpace(y.ad)) ayar.ad = Yayin.Kisalt(y.ad, 24);
                if (y.superbox != null) ayar.superbox = y.superbox.Where(x => !string.IsNullOrEmpty(x)).Take(4).ToList();
                if (y.ortak != null)
                {
                    foreach (var k in y.ortak.kisiler) k.ad = Yayin.Kisalt(k.ad, 24);
                    if (!Yayin.PaketGecerli(y.ortak)) throw new InvalidDataException("paket geçersiz");
                    y.ortak.an = ayar.ortak.an; y.ortak.yazan = ayar.ortak.yazan;
                    if (Json.Yaz(y.ortak) != Json.Yaz(ayar.ortak)) { y.ortak.an = Math.Max(Simdi, ayar.ortak.an + 1); y.ortak.yazan = ayar.id; ayar.ortak = y.ortak; }
                }
                Json.Kaydet(ayar, Yol("ayar.json"));
            }
        }

        /* ---------- kurulum ---------- */
        static string Masaustu => Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.DesktopDirectory), AD + ".lnk");
        static string BaslatMenusu => Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.Programs), AD + ".lnk");

        static void Kur(string ad, string ag, bool acilis, bool izinSor)
        {
            Directory.CreateDirectory(KurulumKlasoru);
            for (int k = 0; ; k++) try { File.WriteAllBytes(KuruluExe, File.ReadAllBytes(Ben)); break; } // Copy değil: "internetten indirildi" işareti taşınmasın
                catch (IOException) when (k < 20) { Thread.Sleep(250); }
            lock (ayar) { if (ad != "") ayar.ad = ad; if (!string.IsNullOrEmpty(ag)) ayar.superbox = new List<string> { ag }; Json.Kaydet(ayar, Yol("ayar.json")); }
            Kisayol(Masaustu); Kisayol(BaslatMenusu); AcilisYaz(acilis);
            using (var r = Registry.CurrentUser.CreateSubKey(KALDIR))
            {
                r.SetValue("DisplayName", AD); r.SetValue("DisplayIcon", KuruluExe); r.SetValue("DisplayVersion", SURUM); r.SetValue("Publisher", AD);
                r.SetValue("InstallLocation", KurulumKlasoru); r.SetValue("UninstallString", "\"" + KuruluExe + "\" --kaldir");
                r.SetValue("NoModify", 1); r.SetValue("NoRepair", 1); r.SetValue("EstimatedSize", (int)(new FileInfo(Ben).Length / 1024));
            }
            if (izinSor) IzinIste();
        }

        // Kurulumda yazılan paket. an = 1: arkadaşların daha önce yazdığı paket varsa onlarınki geçerli kalsın.
        static void IlkPaket(Paket p)
        {
            lock (ayar)
            {
                if (p == null || ayar.ortak.an != 0) return;
                p.kisiler = new List<Kisi>(); if (!Yayin.PaketGecerli(p)) return;
                p.an = 1; p.yazan = ayar.id; ayar.ortak = p; Json.Kaydet(ayar, Yol("ayar.json"));
            }
        }

        static void Kisayol(string yol)
        {
            // WScript.Shell yolu ANSI'ye çeviriyor: "İ" bozulmasın diye önce düz adla oluştur, sonra adlandır.
            string gecici = Path.Combine(Path.GetTempPath(), KOK + ".lnk");
            dynamic kabuk = Activator.CreateInstance(Type.GetTypeFromProgID("WScript.Shell"));
            dynamic s = kabuk.CreateShortcut(gecici); s.TargetPath = KuruluExe; s.WorkingDirectory = KurulumKlasoru; s.IconLocation = KuruluExe + ",0"; s.Save();
            File.Copy(gecici, yol, true); File.Delete(gecici);
        }

        static bool AcilisVar() { using (var r = Registry.CurrentUser.OpenSubKey(RUN)) return r?.GetValue(KOK) != null; }
        static void AcilisYaz(bool ac)
        {
            if (deneme) return;
            using (var r = Registry.CurrentUser.CreateSubKey(RUN)) if (ac) r.SetValue(KOK, "\"" + KuruluExe + "\" --arka"); else r.DeleteValue(KOK, false);
        }

        /* Güvenlik duvarı: yalnız bu exe, yalnız UDP 47818, yalnız aynı yerel ağdan. */
        static int Netsh(string arg, bool yonetici)
        {
            var i = new ProcessStartInfo(Path.Combine(Environment.SystemDirectory, "netsh.exe"), "advfirewall firewall " + arg) { UseShellExecute = yonetici, CreateNoWindow = true, WindowStyle = ProcessWindowStyle.Hidden };
            if (yonetici) i.Verb = "runas";
            try { using (var p = Process.Start(i)) { p.WaitForExit(120000); return p.HasExited ? p.ExitCode : -1; } } catch (System.ComponentModel.Win32Exception) { return -1; } // "Hayır" denildi
        }
        static bool IzinVar() => Netsh("show rule name=\"" + DUVAR + "\"", false) == 0;
        static void IzinIste()
        {
            if (!IzinVar()) Netsh("add rule name=\"" + DUVAR + "\" dir=in action=allow program=\"" + KuruluExe + "\" protocol=UDP localport=47818 remoteip=localsubnet profile=any", true);
            izin = IzinVar(); if (izin && Kurulu) { yayin.DinlemeyeBasla(); yayin.Soyle(); }
        }

        static void Kaldir(bool sessiz)
        {
            if (!sessiz && MessageBox.Show(AD + " kaldırılsın mı? Biriken kullanım kaydı da silinir.", AD, MessageBoxButtons.YesNo, MessageBoxIcon.Question) != DialogResult.Yes) return;
            try { var c = new WebClient(); c.Headers["Origin"] = adres; c.UploadString(adres + "/cik", ""); } catch { }
            AcilisYaz(false); File.Delete(Masaustu); File.Delete(BaslatMenusu); Registry.CurrentUser.DeleteSubKey(KALDIR, false);
            if (IzinVar()) Netsh("delete rule name=\"" + DUVAR + "\"", true);
            foreach (var f in new[] { "veri.json", "ayar.json", "ayar-v1.json", "arkadaslar.json", "hata.log" }) File.Delete(Yol(f));
            try { Directory.Delete(klasor); } catch { }
            // Çalışan exe kendini silemez; kapandıktan sonra yalnız bu dosyayı ve boş klasörünü sil.
            Process.Start(new ProcessStartInfo("cmd.exe", "/c ping -n 3 127.0.0.1 >nul & del \"" + KuruluExe + "\" \"" + Eski + "\" & rmdir \"" + KurulumKlasoru + "\"") { CreateNoWindow = true, UseShellExecute = false, WorkingDirectory = Path.GetTempPath() });
        }

        /* ---------- pencere ve tepsi ---------- */
        static void PencereAc()
        {
            foreach (var ad in new[] { "brave.exe", "chrome.exe", "msedge.exe" })
                foreach (var kok in new[] { Registry.CurrentUser, Registry.LocalMachine })
                    using (var r = kok.OpenSubKey(@"SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\" + ad))
                        if (r?.GetValue(null) is string y && File.Exists(y = y.Trim('"'))) { Process.Start(new ProcessStartInfo(y, "--app=" + adres + "/ --window-size=1240,900") { UseShellExecute = false }); return; }
            Process.Start(adres + "/");
        }

        static NotifyIcon Tepsi()
        {
            Icon simge; using (var m = new MemoryStream(Kaynak("simge.ico"))) simge = new Icon(m, SystemInformation.SmallIconSize);
            var t = new NotifyIcon { Icon = simge, Text = AD, Visible = true };
            var menu = new ContextMenuStrip();
            menu.Items.Add("Göstergeyi aç", null, (s, e) => PencereAc());
            if (Kurulu)
            {
                var a = new ToolStripMenuItem("Windows ile başlasın") { Checked = AcilisVar() };
                a.Click += (s, e) => { AcilisYaz(!AcilisVar()); a.Checked = AcilisVar(); };
                menu.Opening += (s, e) => a.Checked = AcilisVar();
                menu.Items.Add(a);
            }
            menu.Items.Add("Kapat", null, (s, e) => { t.Visible = false; Environment.Exit(0); });
            t.ContextMenuStrip = menu; t.MouseClick += (s, e) => { if (e.Button == MouseButtons.Left) PencereAc(); };
            return t;
        }
    }
}

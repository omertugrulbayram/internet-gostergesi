using System;
using System.Collections.Generic;
using System.Linq;
using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Text;
using System.Text.RegularExpressions;
using System.Threading.Tasks;

namespace InternetGostergesi
{
    public class Kisi { public string ad { get; set; } public double gb { get; set; } public string gun { get; set; } public bool tahmin { get; set; } }
    /// Herkeste aynı olan paket bilgisi. En son yazan geçerlidir (an).
    public class Paket
    {
        public double paket { get; set; } = 1000;
        public double kalan { get; set; }
        public string kalanGun { get; set; } = "";     // kalan'ın yazıldığı gün; boşsa hiç yazılmadı
        public int yenilenme { get; set; } = 1;        // ayın kaçında
        public bool sinirsiz { get; set; }             // kotasız internet; 3.0 bu alanı tanımaz, paket'i kullanır
        public List<Kisi> kisiler { get; set; } = new List<Kisi>();
        public long an { get; set; }
        public string yazan { get; set; } = "";
    }
    public class Ayar
    {
        public string id { get; set; } = Guid.NewGuid().ToString("N");
        public string ad { get; set; } = "";
        public List<string> superbox { get; set; } = new List<string>();
        public Paket ortak { get; set; } = new Paket();
    }
    public class Arkadas { public string ad { get; set; } public long son { get; set; } public string b { get; set; } public Dictionary<string, long> g { get; set; } = new Dictionary<string, long>(); }
    /// Ağda dolaşan tek ileti: ad + günlük toplam MB + ortak paket. Program ya da başka ağ bilgisi yoktur.
    public class Ileti { public int v { get; set; } public string u { get; set; } public string ad { get; set; } /* sayımın başladığı gün, yalnız Mac yollar */ public string b { get; set; } public Dictionary<string, long> g { get; set; } public Paket p { get; set; } }

    /// Aynı Wi-Fi'daki göstergeler birbirine UDP yayınıyla günlük toplamını söyler.
    public class Yayin
    {
        const int ENCOK = 1400;
        readonly int dinle, gonder; readonly bool yerel;
        readonly Func<Ileti> iletim; readonly Func<Ileti, bool> geldi; readonly Func<bool> evde;
        UdpClient kulak;
        public bool Dinliyor => kulak != null;

        public Yayin(int dinle, int gonder, bool yerel, Func<Ileti> iletim, Func<Ileti, bool> geldi, Func<bool> evde)
        { this.dinle = dinle; this.gonder = gonder; this.yerel = yerel; this.iletim = iletim; this.geldi = geldi; this.evde = evde; }

        public void DinlemeyeBasla()
        {
            if (kulak != null) return;
            try { kulak = new UdpClient(new IPEndPoint(yerel ? IPAddress.Loopback : IPAddress.Any, dinle)); } catch (SocketException) { return; }
            Task.Run(async () =>
            {
                while (true)
                {
                    try
                    {
                        var r = await kulak.ReceiveAsync();
                        if (r.Buffer.Length > ENCOK || !evde()) continue;
                        var m = Json.Oku<Ileti>(Encoding.UTF8.GetString(r.Buffer));
                        if (Gecerli(m) && geldi(m)) Soyle();
                    }
                    catch (ObjectDisposedException) { return; }
                    catch { await Task.Delay(200); }
                }
            });
        }

        public void Soyle()
        {
            try
            {
                if (!evde()) return;
                var m = iletim(); byte[] b;
                while ((b = Encoding.UTF8.GetBytes(Json.Yaz(m))).Length > ENCOK && m.g.Count > 1) m.g.Remove(m.g.Keys.OrderBy(x => x, StringComparer.Ordinal).First());
                if (yerel) { using (var c = new UdpClient(new IPEndPoint(IPAddress.Loopback, 0))) c.Send(b, b.Length, new IPEndPoint(IPAddress.Loopback, gonder)); return; }
                var a = Adres(); if (a == null) return;
                using (var c = new UdpClient(new IPEndPoint(a.Item1, 0)) { EnableBroadcast = true }) c.Send(b, b.Length, new IPEndPoint(a.Item2, gonder));
            }
            catch (SocketException) { }
        }

        // İnternete çıkan kartın adresi ve o ağın yayın adresi.
        static Tuple<IPAddress, IPAddress> Adres()
        {
            var id = Windows.Networking.Connectivity.NetworkInformation.GetInternetConnectionProfile()?.NetworkAdapter?.NetworkAdapterId.ToString("B");
            var n = NetworkInterface.GetAllNetworkInterfaces().FirstOrDefault(x => string.Equals(x.Id, id, StringComparison.OrdinalIgnoreCase));
            var u = n?.GetIPProperties().UnicastAddresses.FirstOrDefault(x => x.Address.AddressFamily == AddressFamily.InterNetwork);
            if (u == null) return null;
            byte[] ip = u.Address.GetAddressBytes(), ms = u.IPv4Mask.GetAddressBytes();
            for (int k = 0; k < 4; k++) ip[k] |= (byte)~ms[k];
            return Tuple.Create(u.Address, new IPAddress(ip));
        }

        static readonly Regex Gun = new Regex(@"^20\d\d-[01]\d-[0-3]\d$");
        static bool Gecerli(Ileti m) =>
            m != null && m.v == 1 && m.u != null && Regex.IsMatch(m.u, "^[0-9a-f]{32}$") && m.g != null && m.g.Count <= 70
            && m.g.All(x => Gun.IsMatch(x.Key) && x.Value >= 0 && x.Value < 5000000) && (string.IsNullOrEmpty(m.b) || Gun.IsMatch(m.b)) && (m.p == null || PaketGecerli(m.p));
        public static bool PaketGecerli(Paket p) =>
            p.paket > 0 && p.paket <= 100000 && p.kalan >= 0 && p.kalan <= 100000 && p.yenilenme >= 1 && p.yenilenme <= 31
            && (string.IsNullOrEmpty(p.kalanGun) || Gun.IsMatch(p.kalanGun)) && p.kisiler != null && p.kisiler.Count <= 8
            && p.kisiler.All(k => k != null && k.gb >= 0 && k.gb <= 100000 && (k.ad ?? "").Length <= 24 && (string.IsNullOrEmpty(k.gun) || Gun.IsMatch(k.gun)));
        public static string Kisalt(string s, int n) { s = (s ?? "").Trim(); return s.Length > n ? s.Substring(0, n) : s; }
    }
}

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using Windows.Networking.Connectivity;

namespace InternetGostergesi
{
    public class UygKaydi { public string id { get; set; } public long i { get; set; } public long o { get; set; } }
    public class GunKaydi { public string t { get; set; } public long i { get; set; } public long o { get; set; } public List<UygKaydi> uyg { get; set; } = new List<UygKaydi>(); }
    public class Depo
    {
        public string okundu { get; set; }
        public Dictionary<string, string> adlar { get; set; } = new Dictionary<string, string>();
        // ağ adı -> gün -> kayıt. Windows ~60 gün tutar; burada biriken günler silinmez.
        public Dictionary<string, Dictionary<string, GunKaydi>> aglar { get; set; } = new Dictionary<string, Dictionary<string, GunKaydi>>();
        public List<string> hatalar { get; set; } = new List<string>();
    }

    public static class Json
    {
        static JavaScriptSerializer Yeni() => new JavaScriptSerializer { MaxJsonLength = int.MaxValue };
        public static string Yaz(object o) => Yeni().Serialize(o);
        public static T Oku<T>(string s) => Yeni().Deserialize<T>(s);
        public static T Dosya<T>(string yol) where T : new()
        {
            try { if (File.Exists(yol)) { var v = Oku<T>(File.ReadAllText(yol)); if (v != null) return v; } }
            catch { try { File.Copy(yol, yol + ".bozuk", true); } catch { } }
            return new T();
        }
        public static void Kaydet(object o, string yol)
        {
            File.WriteAllText(yol + ".tmp", Yaz(o));
            if (File.Exists(yol)) File.Replace(yol + ".tmp", yol, null); else File.Move(yol + ".tmp", yol);
        }
    }

    static class Bekle
    {
        // WinRT işlemini Task'a çevirir (System.Runtime.WindowsRuntime başvurusu gerekmesin diye elle).
        public static Task<T> Gorev<T>(this Windows.Foundation.IAsyncOperation<T> op)
        {
            var t = new TaskCompletionSource<T>(TaskCreationOptions.RunContinuationsAsynchronously);
            op.Completed = (o, s) =>
            {
                try { if (s == Windows.Foundation.AsyncStatus.Completed) t.TrySetResult(o.GetResults()); else if (s == Windows.Foundation.AsyncStatus.Canceled) t.TrySetCanceled(); else t.TrySetException(o.ErrorCode); }
                catch (Exception e) { t.TrySetException(e); }
            };
            return t.Task;
        }
    }

    /// Windows'un kendi ağ kullanım kaydını okur ve gün gün biriktirir.
    public static class Kayit
    {
        const int GUN = 60, TAZE = 3, PARALEL = 8;
        static readonly CultureInfo Iv = CultureInfo.InvariantCulture;
        public static string GunAdi(DateTimeOffset t) => t.ToString("yyyy-MM-dd", Iv);

        public static async Task Guncelle(Depo d)
        {
            var durum = new NetworkUsageStates { Roaming = TriStates.DoNotCare, Shared = TriStates.DoNotCare };
            var simdi = DateTimeOffset.Now;
            var bugun = new DateTimeOffset(simdi.Date, simdi.Offset);
            // Son okumadan bu yana geçen günler + TAZE gün yeniden okunur, ilk açılışta 60 gün.
            int kac = GUN;
            if (d.okundu != null && DateTimeOffset.TryParse(d.okundu, Iv, DateTimeStyles.None, out var once)) kac = Math.Max(TAZE, Math.Min(GUN, (int)(bugun.Date - once.Date).TotalDays + TAZE));
            var ilk = bugun.AddDays(-(kac - 1));
            var hatalar = new ConcurrentBag<string>();
            var adlar = new ConcurrentDictionary<string, string>(d.adlar);
            var sonuc = new ConcurrentBag<Tuple<string, GunKaydi>>();
            var kapi = new SemaphoreSlim(PARALEL);

            async Task Sirayla(Func<Task> isi, string ne)
            {
                await kapi.WaitAsync();
                try { await isi(); }
                catch (Exception e) { hatalar.Add(ne + ": " + e.Message); }
                finally { kapi.Release(); }
            }

            var dolu = new ConcurrentBag<ConnectionProfile>();
            await Task.WhenAll(NetworkInformation.GetConnectionProfiles().Select(p => Sirayla(async () =>
            {
                long n = 0;
                foreach (var u in await p.GetNetworkUsageAsync(ilk, simdi, DataUsageGranularity.Total, durum).Gorev()) n += (long)(u.BytesReceived + u.BytesSent);
                if (n > 1000000) dolu.Add(p);
            }, p.ProfileName)).ToList());

            var isler = new List<Task>();
            foreach (var p in dolu)
                for (var g = ilk; g < simdi; g = g.AddDays(1))
                {
                    var bas = g; var son = g.AddDays(1) < simdi ? g.AddDays(1) : simdi; var ag = p.ProfileName; var pr = p;
                    isler.Add(Sirayla(async () =>
                    {
                        var k = new GunKaydi { t = GunAdi(bas) };
                        foreach (var u in await pr.GetNetworkUsageAsync(bas, son, DataUsageGranularity.Total, durum).Gorev()) { k.i += (long)u.BytesReceived; k.o += (long)u.BytesSent; }
                        if (k.i + k.o == 0) return;
                        foreach (var a in await pr.GetAttributedNetworkUsageAsync(bas, son, durum).Gorev())
                        {
                            if (a.BytesReceived + a.BytesSent < 100000) continue;
                            string id = a.AttributionId ?? "", isim = a.AttributionName;
                            adlar.GetOrAdd(id, x => Ad(x, isim));
                            k.uyg.Add(new UygKaydi { id = id, i = (long)a.BytesReceived, o = (long)a.BytesSent });
                        }
                        sonuc.Add(Tuple.Create(ag, k));
                    }, ag + " " + GunAdi(bas)));
                }
            await Task.WhenAll(isler);

            lock (d)
            {
                foreach (var s in sonuc)
                {
                    if (!d.aglar.TryGetValue(s.Item1, out var gunler)) d.aglar[s.Item1] = gunler = new Dictionary<string, GunKaydi>();
                    gunler[s.Item2.t] = s.Item2;
                }
                d.adlar = new Dictionary<string, string>(adlar);
                d.hatalar = hatalar.ToList();
                // Hata varsa okuma tarihini ilerletme: eksik kalan günler sonraki okumada tamamlanır.
                if (hatalar.IsEmpty || d.okundu == null) d.okundu = simdi.ToString("yyyy-MM-ddTHH:mm:sszzz", Iv);
            }
        }

        static string Ad(string id, string ad)
        {
            if (id == "") return "";
            if (!string.IsNullOrWhiteSpace(ad)) return ad;
            if (id.StartsWith(@"\device\", StringComparison.OrdinalIgnoreCase))
            {
                int k = id.IndexOf('\\', @"\device\".Length);
                string yol = k > 0 ? "C:" + id.Substring(k) : id;
                try { var f = FileVersionInfo.GetVersionInfo(yol); if (!string.IsNullOrWhiteSpace(f.FileDescription)) return f.FileDescription.Trim(); } catch { }
                return yol.Substring(yol.LastIndexOf('\\') + 1);
            }
            try
            {
                var paket = new Windows.Management.Deployment.PackageManager().FindPackagesForUser("", id).FirstOrDefault();
                if (paket != null && !string.IsNullOrWhiteSpace(paket.DisplayName)) return paket.DisplayName;
            }
            catch { }
            int alt = id.LastIndexOf('_');
            return alt > 0 ? id.Substring(0, alt) : id;
        }
    }
}

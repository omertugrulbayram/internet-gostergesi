// Güncelleme: günde bir kez GitHub'daki son sürüme bakar. Kullanıcı "Güncelle"ye basarsa kurulum dosyasını indirir,
// GitHub'ın bildirdiği özetle (SHA-256) karşılaştırır ve kendini değiştirir. Bir şey ters giderse eski sürüm yerinde kalır.
using System;
using System.Collections;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Linq;
using System.Net;
using System.Security.Cryptography;
using System.Threading;
using Microsoft.Win32;

namespace InternetGostergesi
{
    static partial class Program
    {
        const string SURUM = "3.2.0";
        const string SON_SURUM = "https://api.github.com/repos/omertugrulbayram/internet-gostergesi/releases/latest";
        const string INDIRME = "https://github.com/omertugrulbayram/internet-gostergesi/releases/download/";
        static readonly long Basladi = Simdi;
        static volatile string yeniSurum = ""; static DateTime denetimVakti = DateTime.MinValue; static int guncelleniyor;
        static string Eski => KuruluExe + ".eski";

        // Yalnız denemeler için: bu bilgisayardaki sahte bir sürüm sunucusu.
        static string Sahte { get { var s = Environment.GetEnvironmentVariable("INTERNETGOSTERGESI_GUNCEL"); return s != null && s.StartsWith("http://127.0.0.1:") ? s : null; } }

        class Istemci : WebClient
        {
            protected override WebRequest GetWebRequest(Uri a)
            {
                var r = (HttpWebRequest)base.GetWebRequest(a); r.UserAgent = KOK; r.Timeout = 20000; return r;
            }
        }
        static byte[] Al(string adres) { using (var c = new Istemci()) return c.DownloadData(adres); }
        static Dictionary<string, object> SonSurum() => Json.Oku<Dictionary<string, object>>(System.Text.Encoding.UTF8.GetString(Al(Sahte ?? SON_SURUM)));

        // Yeni sürüm varsa adını, yoksa boş döner.
        static string Yenisi(Dictionary<string, object> s) =>
            Version.TryParse(((s["tag_name"] as string) ?? "").TrimStart('v'), out var v) && v > new Version(SURUM) ? v.ToString() : "";

        static void Denetle()
        {
            denetimVakti = DateTime.UtcNow.AddHours(1); // ulaşılamazsa bir saat sonra yeniden
            yeniSurum = Yenisi(SonSurum());
            denetimVakti = DateTime.UtcNow.AddHours(24);
        }

        // Dönüş: hata iletisi; boşsa yeni sürüm başladı ve bu süreç kapanmalı.
        static string Guncelle()
        {
            if (deneme || !Kurulu) return "Yalnız kurulu uygulama güncellenebilir.";
            if (Interlocked.Exchange(ref guncelleniyor, 1) == 1) return "Güncelleme zaten sürüyor.";
            try
            {
                var s = SonSurum(); if (Yenisi(s) == "") { yeniSurum = ""; return "Zaten son sürümdesin."; }
                var d = ((ArrayList)s["assets"]).Cast<Dictionary<string, object>>().FirstOrDefault(x => x["name"] as string == KOK + "-Setup.exe");
                object ozet = null; d?.TryGetValue("digest", out ozet);
                if (!(d?["browser_download_url"] is string adres) || !adres.StartsWith(Sahte == null ? INDIRME : "http://127.0.0.1:") || ozet == null) return "Yeni sürümün kurulum dosyası bulunamadı.";
                var b = Al(adres);
                using (var h = SHA256.Create())
                    if ("sha256:" + BitConverter.ToString(h.ComputeHash(b)).Replace("-", "").ToLowerInvariant() != ozet as string) return "İndirilen dosya bozuk çıktı, kurulmadı.";

                // Çalışan exe silinemez ama adı değiştirilebilir. Yeni sürüm açılınca .eski dosyasını siler.
                File.Delete(Eski); File.Move(KuruluExe, Eski);
                try
                {
                    File.WriteAllBytes(KuruluExe, b);
                    using (var p = Process.Start(KuruluExe, "--devral")) if (p.WaitForExit(1500)) throw new IOException("yeni sürüm açılmadı");
                }
                catch { File.Delete(KuruluExe); File.Move(Eski, KuruluExe); throw; }
                return "";
            }
            catch (WebException e) { Gunluk("güncelleme " + e.Message); return "GitHub'a ulaşılamadı."; }
            catch (Exception e) { Gunluk("güncelleme " + e); return "Dosya değiştirilemedi, eski sürüm çalışmaya devam ediyor."; }
            finally { guncelleniyor = 0; }
        }

        // Kurulu sürüm her açılışta: önceki güncellemeden kalanı temizle, Programlar listesindeki sürümü düzelt.
        static void GuncellemeSonrasi()
        {
            using (var r = Registry.CurrentUser.OpenSubKey(KALDIR, true)) if (r != null && r.GetValue("DisplayVersion") as string != SURUM) r.SetValue("DisplayVersion", SURUM);
            for (int k = 0; k < 40 && File.Exists(Eski); k++) try { File.Delete(Eski); } catch { Thread.Sleep(500); }
        }
    }
}

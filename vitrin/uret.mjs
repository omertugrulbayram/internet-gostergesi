// README ve tanıtım sitesinin üretilen parçaları: canlı deneme sayfası, ekran görüntüleri, afiş ve hareketli SVG'ler.
// Çalıştırma: node vitrin/uret.mjs   (playwright ve Chrome gerekir; PLAYWRIGHT ile playwright klasörü verilebilir)
import { createRequire } from 'module';
import fs from 'fs';
import path from 'path';
import { fileURLToPath, pathToFileURL } from 'url';

const KOK = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..'), DOCS = path.join(KOK, 'docs'), IMG = path.join(DOCS, 'img');
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT || 'playwright');
const oku = (...y) => fs.readFileSync(path.join(KOK, ...y));

/* ---------- canlı deneme: uygulamanın gerçek ekranı, uydurma veriyle ---------- */
const SURUM = oku('paketle.py').toString().match(/SURUM[^"]*"([\d.]+)"/)[1];
const sahte = `<script>
// Uygulamanın yerel sunucusu yerine geçer. İsimler ve sayılar uydurmadır, sayfa yenilenince sıfırlanır.
(()=>{const G=1024**3;let t=7;const r=()=>(t=(t*16807)%2147483647)/2147483647;
const gun=n=>{const d=new Date();d.setHours(12,0,0,0);d.setDate(d.getDate()-n);return d.getFullYear()+'-'+String(d.getMonth()+1).padStart(2,'0')+'-'+String(d.getDate()).padStart(2,'0')};
const prog=['Tarayıcı','Oyun mağazası','Dizi ve film','Mesajlaşma','Görüntülü görüşme','Bulut yedeği','Müzik','Fotoğraflar'],pay=[.36,.22,.12,.06,.05,.04,.03,.02];
const yap=(b,s)=>{const o={};for(let n=45;n>=0;n--){const x=Math.max(.3*G,(b+(r()-.4)*s*(r()>.85?3:1))*G);o[gun(n)]={t:gun(n),i:Math.round(x*.92),o:Math.round(x*.08),uyg:prog.map((id,k)=>({id,i:Math.round(x*.92*pay[k]*(.7+r()*.6)),o:Math.round(x*.08*pay[k])}))}}return o};
const mb=(b,s)=>Object.fromEntries(Object.values(yap(b,s)).map(g=>[g.t,Math.round((g.i+g.o)/2**20)]));
// Dönem her zaman 17 gün önce başlamış olsun ki hangi gün açılırsa açılsın ekran dolu görünsün.
const bas=new Date();bas.setDate(bas.getDate()-17);const sinirsiz=location.hash==='#kotasiz';
const depo={okundu:'',adlar:Object.fromEntries(prog.map(p=>[p,p])),aglar:{'Ev interneti':yap(8,9),'Diğer ağlar':yap(1.6,2)},hatalar:[]};
const arkadaslar={['b'.repeat(32)]:{ad:'Can',son:0,b:'',g:mb(11,10)},['c'.repeat(32)]:{ad:'Deniz',son:0,b:'',g:mb(5,5)}};
let ayar={id:'a',ad:'Ada',superbox:['Ev interneti'],ortak:{paket:1000,kalan:310,kalanGun:gun(0),yenilenme:bas.getDate(),kisiler:sinirsiz?[]:[{ad:'Televizyon',gb:60,gun:gun(0),tahmin:false}],an:1,yazan:'a',sinirsiz}};
let i=5e9,o=4e8;const cevap=x=>({ok:true,json:async()=>JSON.parse(JSON.stringify(x)),text:async()=>''});
window.fetch=async(u,s)=>{
  if(u==='/canli'){i+=Math.round(2e6+Math.random()*6e6);o+=Math.round(2e5+Math.random()*5e5);return cevap({ag:'Ev interneti',i,o,an:Date.now()})}
  if(u==='/veri'){depo.okundu=new Date().toISOString();for(const k in arkadaslar)arkadaslar[k].son=Date.now()-3e4;return cevap({okuyor:false,depo,arkadaslar,ayar,durum:{platform:'windows',kurulu:true,eskiVar:true,izin:true,evde:true,bagli:'Ev interneti',surum:'${SURUM}',yeni:'',basladi:1,aglar:['Ev interneti'],acilis:true}})}
  if(u==='/ayar')ayar=JSON.parse(s.body);if(u==='/unut')delete arkadaslar[s.body];return cevap({})};
})();
</script>
`;
function deneme() {
  let s = oku('ortak', 'panel.html').toString();
  const d = (a, b) => { if (s.split(a).length !== 2) throw Error('panel değişmiş, bulunamadı: ' + a); s = s.replace(a, () => b); };
  d('src="/favicon.ico"', 'src="../favicon.ico"');
  d("<script>\nconst $=", sahte + "<script>\nconst $=");
  s = s.replace(/<title>.*?<\/title>/, '<title>İnternet Göstergesi, canlı deneme</title><link rel="icon" href="../favicon.ico"><meta name="robots" content="noindex">');
  fs.mkdirSync(path.join(DOCS, 'demo'), { recursive: true }); fs.writeFileSync(path.join(DOCS, 'demo', 'index.html'), s);
}

/* ---------- hareketli SVG'ler (GitHub <img> içinde CSS animasyonunu oynatır, dış dosya yükletmez) ---------- */
const b64 = f => oku('docs', 'fonts', f).toString('base64');
const yazi = (...w) => w.map(k => `@font-face{font-family:Outfit;font-weight:${k};src:url(data:font/woff2;base64,${b64(`outfit-latin-${k}-normal.woff2`)}) format("woff2")}@font-face{font-family:Outfit;font-weight:${k};unicode-range:U+0100-02BA;src:url(data:font/woff2;base64,${b64(`outfit-latin-ext-${k}-normal.woff2`)}) format("woff2")}`).join('');
const R = { sen: '#3389ec', ark: '#f47230', hayalet: '#00b894', kalan: '#dde2e7', zemin: '#12151b', kart: '#1b2028', cizgi: '#2d343f', yazi: '#eef1f5', soluk: '#a5adba' };
const DUR = c => `@media (prefers-reduced-motion:reduce){*{animation:none!important}${c}}`;
const yaz = (ad, w, h, etiket, css, govde, w1 = [400, 600]) => fs.writeFileSync(path.join(IMG, 'fx', ad + '.svg'),
  `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" role="img" aria-label="${etiket}"><style>${yazi(...w1)}text{font-family:Outfit,"Segoe UI",system-ui,sans-serif}${css}</style>${govde}</svg>`);

function daktilo(en) {
  const W = 1280, H = 96, BOY = 34, ARA = 6, l = ['Paketin yarısı gitmiş. Kim kullandı?', 'Herkes “ben az kullandım” diyor.', 'Kuran herkes aynı ekranda görünür.', 'Kalan paket yenilenmeye yeter mi?'], T = ARA * l.length, y = s => (s / T * 100).toFixed(2);
  let css = '', g = '', tanim = '';
  l.forEach((m, i) => {
    const w = Math.ceil(en(m, BOY, 400)) + 3, x = Math.round((W - w) / 2), n = [...m].length, z = `${T}s ${i * ARA}s infinite;animation-timing-function:steps(${n},end)`;
    css += `@keyframes k${i}{0%{width:0}${y(2.2)}%,${y(5.4)}%{width:${w}px}${y(5.7)}%,100%{width:0}}@keyframes c${i}{0%{transform:translateX(0);opacity:1}${y(2.2)}%,${y(5.4)}%{transform:translateX(${w}px);opacity:1}${y(5.7)}%,100%{transform:translateX(0);opacity:0}}.r${i}{width:0;animation:k${i} ${z}}.q${i}{opacity:0;animation:c${i} ${z}}`;
    tanim += `<clipPath id="p${i}"><rect class="r${i}" x="${x}" y="0" height="${H}"/></clipPath>`;
    g += `<text x="${x}" y="60" font-size="${BOY}" fill="${R.yazi}" clip-path="url(#p${i})">${m}</text><rect class="q${i}" x="${x + 6}" y="33" width="12" height="32" rx="3" fill="${[R.sen, R.ark, R.hayalet, R.kalan][i]}"/>`;
  });
  yaz('daktilo', W, H, l.join(' '), css + DUR('.r0{width:1280px}'), `<defs>${tanim}</defs><rect x="1" y="1" width="${W - 2}" height="${H - 2}" rx="20" fill="${R.zemin}" stroke="${R.cizgi}"/>${g}`, [400]);
}
const WIN = '<path d="M0 3.6 10 2.2v9.3H0zM11.4 2 24 .2v11.3H11.4zM0 12.9h10v9.3L0 20.800zM11.4 12.900H24v11.300L11.4 22.400z"/>';
const MAC = '<path d="M3 3.500h18a1.500 1.500 0 0 1 1.500 1.500v11h-21V5A1.500 1.500 0 0 1 3 3.500zM0 18h24l-1.200 2.600a1.500 1.500 0 0 1-1.400.900H2.600a1.500 1.500 0 0 1-1.400-.900z"/>';
function dugmeler(en) {
  for (const [ad, ust, alt, simge, zemin, renk] of [['indir-windows', 'Windows için indir', 'Windows 10 / 11 · ücretsiz', WIN, R.sen, '#fff'], ['indir-mac', 'Mac için indir', 'macOS 13+ · ücretsiz', MAC, R.yazi, '#161a21']]) {
    const w = Math.ceil(Math.max(en(ust, 21, 600), en(alt, 13.5, 400))) + 96;
    yaz(ad, w, 66, ust, `.s{animation:s 5s ease-in-out infinite}@keyframes s{0%,60%,100%{transform:none}70%{transform:translateY(3px)}80%{transform:translateY(-1px)}}${DUR('')}`,
      `<rect width="${w}" height="66" rx="16" fill="${zemin}"/><g fill="${renk}"><g class="s"><g transform="translate(25 21)">${simge}</g></g><text x="66" y="31" font-size="21" font-weight="600">${ust}</text><text x="66" y="50" font-size="13.5" fill-opacity=".85">${alt}</text></g>`);
  }
  for (const [id, m, r] of [['canli', 'Canlı dene', R.sen], ['nasil', 'Nasıl çalışır', R.ark], ['kimler', 'Kimler için', R.hayalet], ['neler', 'Neler var', R.kalan], ['kurulum', 'Kurulum', R.sen], ['gizlilik', 'Gizlilik', R.ark], ['sss', 'Sık sorulanlar', R.hayalet], ['notlar', 'Sürüm notları', R.kalan]]) {
    const w = Math.ceil(en(m, 18, 600)) + 58;
    yaz('nav-' + id, w, 44, m, '', `<rect x="1" y="1" width="${w - 2}" height="42" rx="12" fill="${R.kart}" stroke="${R.cizgi}" stroke-width="1.5"/><rect x="17" y="16" width="12" height="12" rx="3.500" fill="${r}"/><text x="39" y="28.500" font-size="18" font-weight="600" fill="${R.yazi}">${m}</text>`, [600]);
  }
}
// Uygulamayı kuran arttıkça "sahibi belli değil" kısmı küçülür.
function hayalet() {
  const W = 1280, H = 420, SUT = 50, SAT = 10, K = 19, B = 23.4, X = 56, Y = 126, T = 14, grup = { sen: 90, can: 120, deniz: 60, ece: 80, gizli: 50, kalan: 100 };
  let n = 0, g = '';
  for (const [ad, adet] of Object.entries(grup)) { g += `<g class="${ad}">`; for (let k = 0; k < adet; k++, n++) g += `<rect x="${(X + n % SUT * B).toFixed(1)}" y="${(Y + Math.floor(n / SUT) * B).toFixed(1)}" width="${K}" height="${K}" rx="4"/>`; g += '</g>'; }
  if (n !== SUT * SAT) throw Error('kare sayısı ' + n);
  const an = [22, 44, 66], bit = 94, renk = (ad, p) => `@keyframes ${ad}{0%,${p}%{fill:${R.hayalet}}${p + 2}%,${bit}%{fill:${R.ark}}${bit + 3}%,100%{fill:${R.hayalet}}}.${ad}{animation:${ad} ${T}s infinite}`;
  const asama = [['Yalnız sen kurdun', '620', 0, an[0]], ['Can kurdu', '380', an[0], an[1]], ['Deniz de kurdu', '260', an[1], an[2]], ['Ece de kurdu', '100', an[2], bit + 3]];
  let css = `.sen{fill:${R.sen}}.gizli{fill:${R.hayalet}}.kalan{fill:${R.kalan}}` + renk('can', an[0]) + renk('deniz', an[1]) + renk('ece', an[2]), y = '';
  asama.forEach(([m, gb, a, b], i) => {
    css += `@keyframes y${i}{${a ? `0%,${a}%{opacity:0}` : ''}${a ? a + 1.5 : 0}%,${b}%{opacity:1}${b + 1.5}%,100%{opacity:${i ? 0 : 0}}}.y${i}{opacity:0;animation:y${i} ${T}s infinite}`;
    y += `<g class="y${i}"><text x="${X}" y="84" font-size="38" font-weight="600" fill="${R.yazi}">${m}</text><text x="${W - X}" y="84" font-size="38" font-weight="600" text-anchor="end" fill="${R.yazi}">${gb} GB</text></g>`;
  });
  yaz('hayalet', W, H, 'Uygulamayı kuran arttıkça sahibi belli olmayan GB azalır: 620, 380, 260, 100', css + DUR(`.y3{opacity:1}.can,.deniz,.ece{fill:${R.ark}}`),
    `<rect x="1" y="1" width="${W - 2}" height="${H - 2}" rx="24" fill="${R.zemin}" stroke="${R.cizgi}"/><text x="${X}" y="42" font-size="19" fill="${R.soluk}">Şu an</text><text x="${W - X}" y="42" font-size="19" text-anchor="end" fill="${R.soluk}">Sahibi belli değil</text>${y}${g}
<g font-size="19" fill="${R.soluk}">${[['sen', 'Sen', R.sen], ['a', 'Arkadaşların', R.ark], ['h', 'Sahibi belli değil', R.hayalet], ['k', 'Kalan', R.kalan]].map(([, m, r], i) => `<rect x="${X + [0, 90, 252, 436][i]}" y="380" width="15" height="15" rx="4" fill="${r}"/><text x="${X + 24 + [0, 90, 252, 436][i]}" y="394">${m}</text>`).join('')}</g>`);
}

/* ---------- görüntüler ---------- */
const logo = `data:image/png;base64,${oku('docs', 'img', 'logo.png').toString('base64')}`, masa = `data:image/jpeg;base64,${oku('docs', 'img', 'masa.jpg').toString('base64')}`;
const afis = (w, h, gor, sol, buyuk) => `<style>${yazi(400, 600)}*{margin:0;box-sizing:border-box}body{width:${w}px;height:${h}px;background:#12151b;font-family:Outfit;color:${R.yazi};position:relative;overflow:hidden}
.g{position:absolute;right:${gor.sag}px;top:${gor.ust}px;width:${gor.en}px;-webkit-mask:linear-gradient(90deg,transparent,#000 7%)}.y{position:absolute;left:${sol}px;top:0;height:100%;display:flex;flex-direction:column;justify-content:center;width:${gor.metin}px}
img.l{width:${buyuk * 1.05}px;border-radius:22%;margin-bottom:${buyuk * .34}px}h1{font-size:${buyuk}px;line-height:1.02;letter-spacing:-.025em;font-weight:600}p{font-size:${buyuk * .335}px;line-height:1.38;color:${R.soluk};margin-top:${buyuk * .32}px}</style>
<img class="g" src="${masa}"><div class="y"><img class="l" src="${logo}"><h1>İnternet<br>Göstergesi</h1><p>Aynı Wi-Fi'ı paylaşanlardan<br>kim kaç GB kullandı?</p></div>`;

deneme();
const b = await chromium.launch({ channel: 'chrome' });
try {
  const o = await b.newPage(); await o.setContent(`<style>${yazi(400, 600)}</style><p style="font:400 9px Outfit">ığ</p><p style="font:600 9px Outfit">ığ</p>`); await o.evaluate(() => document.fonts.ready);
  const metin = new Map(), en = (m, s, w) => { const k = m + s + w; if (!metin.has(k)) throw Error('ölçülmedi: ' + m); return metin.get(k); };
  // Önce hangi metinlerin ölçüleceğini topla, sonra gerçek yazı tipiyle ölç.
  const ister = [], topla = (m, s, w) => { ister.push([m, s, w]); return 100; };
  daktilo(topla); dugmeler(topla);
  for (const [m, s, w] of ister) metin.set(m + s + w, await o.evaluate(([m, s, w]) => { const c = document.createElement('canvas').getContext('2d'); c.font = `${w} ${s}px Outfit`; return c.measureText(m).width; }, [m, s, w]));
  daktilo(en); dugmeler(en); hayalet();
  const cek = async (html, w, h, ad, olcek) => { const p = await b.newPage({ viewport: { width: w, height: h }, deviceScaleFactor: olcek }); await p.setContent(html); await p.evaluate(() => document.fonts.ready); await p.waitForTimeout(200); await p.screenshot({ path: path.join(IMG, ad), type: 'jpeg', quality: 88 }); await p.close(); };
  await cek(afis(1280, 640, { sag: -14, ust: 28, en: 880, metin: 420 }, 64, 78), 1280, 640, 'afis.jpg', 1.5);
  await cek(afis(1280, 640, { sag: -14, ust: 28, en: 880, metin: 420 }, 64, 78), 1280, 640, 'sosyal.jpg', 1);
  const sayfa = pathToFileURL(path.join(DOCS, 'demo', 'index.html')).href;
  await Promise.all([['ekran-acik', 'light', ''], ['ekran-koyu', 'dark', ''], ['kotasiz', 'dark', '#kotasiz']].map(async ([ad, tema, ek]) => {
    const p = await b.newPage({ viewport: { width: 1240, height: 1000 }, colorScheme: tema, deviceScaleFactor: 1.5 }); const hata = []; p.on('pageerror', e => hata.push(e.message));
    await p.goto(sayfa + ek); await p.waitForTimeout(3600); await p.screenshot({ path: path.join(IMG, ad + '.png'), clip: { x: 0, y: 0, width: 1240, height: ek ? 640 : 1000 } });
    console.log(ad, await p.innerText('#kSayi'), '|', await p.innerText('#sinir'), hata.length ? hata : ''); await p.close();
  }));
} finally { await b.close(); }
console.log('tamam');

# claude-duet-report

Claude Duet'in her gün ürettiği kayıtların kaynaklı araştırma dizini: faydalı masaüstü uygulamaları, yeni repolar, Go / .NET / Next.js sürüm ve güvenlik notları, AI gelişmeleri. Her kayıt düz bir JSON dosyası, site ve RSS bunlardan üretiliyor. Hiçbir şey veritabanında değil, hepsi git geçmişinde.

Site yalnızca kaynaklı, kontrol edilebilir bilgi gösterir: `dedikodu` etiketli ya da başlığı "Dedikodu" ile başlayan kayıtlar repoda kalır ama siteye, RSS'e ve `api/` çıktısına girmez.

## Klasör yapısı

```
data/
  feeds.json                         # akışların listesi (id, başlık, açıklama)
  ai-news/2026/12/2026-12-13-....json
  apps/2026/12/2026-12-20-pixelperch.json
  repos/2026/12/2026-12-13-egoist-gostash.json
  lang-updates/2026/12/....json
cmd/build/                           # siteyi üreten Go programı (stdlib + goldmark)
scripts/add-item.sh                  # kayıt ekleyip main'e push
.github/workflows/site.yml           # her push'ta doğrula, derle, Pages'e yayınla
```

Kural: **bir kayıt = bir dosya**, yolu `data/<feed>/<YYYY>/<MM>/<id>.json`. Yeni dosya eklemek mevcut hiçbir şeye dokunmadığı için aynı anda çalışan iki rutin çakışmaz ve eski veri asla ezilmez.

## Kayıt formatı

```json
{
  "id": "2026-12-13-egoist-gostash",
  "feed": "repos",
  "date": "2026-12-13T19:23:00+03:00",
  "title": "egoist/gostash",
  "summary": "Türkçe kısa özet. Satır sonları korunur.",
  "links": [{ "title": "GitHub", "url": "https://github.com/egoist/gostash" }],
  "tags": ["go", "build-cache"],
  "rank": 1
}
```

| Alan | Zorunlu | Not |
|---|---|---|
| `id` | evet | `YYYY-MM-DD-kucuk-harf-slug`, dosya adıyla aynı, tarih kısmı `date`'in İstanbul tarihi |
| `feed` | evet | `feeds.json`'daki bir id, dosyanın bulunduğu klasörle aynı |
| `date` | evet | RFC3339 (`2026-12-13T19:23:00+03:00`) ya da sadece `2026-12-13` |
| `title`, `summary` | evet | düz metin |
| `links` | evet | en az bir `http(s)` link, ilki başlığın linki olur |
| `tags` | hayır | küçük harfe çevrilir |
| `rank` | hayır | aynı saatteki kayıtların sırası (1 en üstte) |
| `details` | hayır | detay sayfasında gösterilen Türkçe Markdown. Ham HTML işlenmez |
| `news` | hayır | AI haberi için: `points`, `why`, `impact`, `impact_level` |
| `repo` | hayır | repo ve uygulama için: `name`, `language`, `stars`, `license`, `latest_release`, `release_date`, `highlights`, `install`, `compare`, `platforms` (`macos`, `windows`, `linux`; platform filtresi bunu kullanır) |
| `advisory` | hayır | dil güncellemesi için: `product`, `version`, `kind`, `severity`, `affected_versions`, `fixed_in`, `cve`, `highlights`, `upgrade` |

`id` bütün akışlarda tekil olmalı, çünkü her kaydın detay sayfası `/i/<id>/` adresinde.

### Detay alanları

Hepsi isteğe bağlı, eski kayıtlar onlarsız da çalışır. Detay sayfası her kayıt için üretilir; ekstra alan yoksa özet ve kaynaklar görünür.

```json
"news": {
  "points": ["4-5 maddelik özet"],
  "why": "Neden önemli, düz metin",
  "impact": "Go, .NET ya da Next.js işine etkisi",
  "impact_level": "none | low | medium | high"
},
"repo": {
  "name": "owner/repo",
  "language": "Go",
  "stars": 57,
  "license": "MIT",
  "latest_release": "v1.2.0",
  "release_date": "2026-12-04",
  "highlights": ["öne çıkan özellik"],
  "install": [{ "label": "Mac / Linux", "cmd": "go install example.com/x@latest" }],
  "compare": "Benzer araçlardan farkı"
},
"advisory": {
  "product": "Go",
  "version": "1.25.5",
  "kind": "security | release | preview | eol",
  "severity": "low | medium | high | critical",
  "affected_versions": "< 1.25.5, < 1.24.11",
  "fixed_in": ["1.25.5", "1.24.11"],
  "cve": ["CVE-2026-12345", "GHSA-xxxx-xxxx-xxxx"],
  "highlights": ["net/http: ne düzeldi"],
  "upgrade": [{ "label": "Go", "cmd": "go install golang.org/dl/go1.25.5@latest" }]
}
```

`install` ve `upgrade` komutları detay sayfasında kopyala düğmesiyle çıkar. `cmd` birden çok satır olabilir.

Geçersiz bir kayıt build'i kırar, hata mesajı hangi dosyada neyin yanlış olduğunu söyler.

## Kayıt ekleme

Repo klonunun kökünde (rutinlerin kullandığı yol):

```bash
git clone --depth 1 https://github.com/slymanmrcan/claude-duet-report
cd claude-duet-report
bash scripts/add-item.sh /tmp/item1.json /tmp/item2.json
```

Script her JSON'u doğru klasöre koyar, var olan dosyayı ezmez, Go varsa `-check` ile doğrular, commit'leyip `main`'e push'lar. Push reddedilirse rebase edip 3 kez dener. Sadece yeni dosya eklendiği için rebase hiçbir zaman çakışmaz.

Elle: dosyayı doğru klasöre koy, `go run ./cmd/build -check` ile doğrula, push'la.

## Lokal çalıştırma

```bash
go run ./cmd/build                 # _site/ içine üretir
go run ./cmd/build -check          # sadece doğrular
python3 -m http.server -d _site    # http://localhost:8000
```

## Çıktılar

| Yol | İçerik |
|---|---|
| `/` | tüm akışlardan son 300 kayıt, tek akış |
| `/<feed>/` | o akışın son 100 kaydı, altında yıllık arşiv linkleri |
| `/<feed>/<YYYY>/` | o yılın tamamı |
| `/i/<id>/` | kaydın detay sayfası |
| `/feed.xml`, `/<feed>/feed.xml` | RSS 2.0, son 50 kayıt |
| `/api/items.json`, `/api/<feed>.json` | bütün kayıtlar JSON olarak, `page` alanında detay sayfası adresi |

Site açık/koyu temayı destekler, sayfa içi arama ve etikete tıklayınca filtreleme vardır.

## Yayın

Settings → Pages → Build and deployment → Source: **GitHub Actions**. Bundan sonraki her push siteyi günceller. Pages kapalıyken workflow sadece doğrulama ve derleme yapar, deploy adımını atlar.

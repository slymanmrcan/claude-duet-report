# claude-duet-report

Claude Duet'in her gün ürettiği özetlerin kalıcı arşivi: AI haberleri, Teknoloji Dedektifi repo listesi ve Go / .NET / Next.js güncellemeleri. Her kayıt düz bir JSON dosyası, site ve RSS bunlardan üretiliyor. Hiçbir şey veritabanında değil, hepsi git geçmişinde.

## Klasör yapısı

```
data/
  feeds.json                         # akışların listesi (id, başlık, açıklama)
  ai-news/2026/12/2026-12-13-....json
  repos/2026/12/2026-12-13-egoist-gostash.json
  lang-updates/2026/12/....json
cmd/build/                           # sitesi üreten Go programı (sadece stdlib)
scripts/add-item.sh                  # API ile tek kayıt ekleme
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

Geçersiz bir kayıt build'i kırar, hata mesajı hangi dosyada neyin yanlış olduğunu söyler.

## Kayıt ekleme

Klonlamadan, GitHub API ile (rutinlerin kullandığı yol):

```bash
scripts/add-item.sh item.json
```

Bu, `PUT /repos/slymanmrcan/claude-duet-report/contents/<yol>` çağrısı yapar. Aynı yolda dosya varsa GitHub 422 döner ve hiçbir şey ezilmez.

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
| `/` | tüm akışlardan son 80 kayıt |
| `/<feed>/` | o akışın son 100 kaydı, altında yıllık arşiv linkleri |
| `/<feed>/<YYYY>/` | o yılın tamamı |
| `/feed.xml`, `/<feed>/feed.xml` | RSS 2.0, son 50 kayıt |
| `/api/items.json`, `/api/<feed>.json` | bütün kayıtlar JSON olarak |

Site açık/koyu temayı destekler, sayfa içi arama ve etikete tıklayınca filtreleme vardır.

## Yayın

Settings → Pages → Build and deployment → Source: **GitHub Actions**. Bundan sonraki her push siteyi günceller. Pages kapalıyken workflow sadece doğrulama ve derleme yapar, deploy adımını atlar.

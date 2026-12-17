# 15 · Zaman (time)

`time.Time`, layout ile biçimlendirme ve parse, saat dilimleri, `Duration` aritmetiği, yaş ve iş günü hesabı, test edilebilir zaman.

## İçerik

| Dosya | Tanımlar | Açıklama |
| --- | --- | --- |
| `format.go` | `FormatTR`, `ParseTR`, `ToIstanbul` | Türk tarih biçimi ve `Europe/Istanbul` saat dilimi |
| `calc.go` | `DiffDaysHours`, `Age`, `AddBusinessDays` | Süre farkı, yaş ve hafta sonlarını atlayan gün ekleme |
| `logger.go` | `FormatLogAt` | 01'deki `LogLevel` ile zaman damgalı log satırı |

## Öğrendiklerim

**Go neden `2006-01-02 15:04:05` diye biçimlendirir?**
Go `YYYY-MM-DD` gibi kodlar yerine bir referans zamanı kullanır: `Mon Jan 2 15:04:05 MST 2006`. Parçaları sırayla 1, 2, 3, 4, 5, 6, 7'dir (ay 1, gün 2, saat 15 yani 3, dakika 4, saniye 5, yıl 6, saat dilimi -7). Biçim, bu tarihin istenen şekilde yazılmış halidir: `"02.01.2006 15:04"` → `16.12.2026 09:05`.

**Saat dilimiyle çalışırken nelere dikkat etmeli?**
`time.Time` bir an ve bir konum taşır. `ToIstanbul` anı değiştirmez, sadece gösterildiği konumu değiştirir: 09:00 UTC ile 12:00 İstanbul aynı andır ve `Equal` true döner. `time.LoadLocation` işletim sisteminin saat dilimi veritabanına ihtiyaç duyar; `time/tzdata` import'u bu veritabanını programın içine gömer, böylece Windows'ta ve minimal Docker imajlarında da çalışır.

**Zamana bağlı kod nasıl test edilir?**
`time.Now()` function içinde çağrılırsa sonuç her çalıştırmada değişir. `Age(birth, now)` ve `FormatLogAt(..., now)` şimdiki zamanı parametre olarak alır; testler sabit bir tarih verir ve sonucu kesin olarak kontrol eder.

**`AddDate` ile `Add` farkı nedir?**
`Add(24 * time.Hour)` tam 24 saat ekler. `AddDate(0, 0, 1)` takvim günü ekler. `AddBusinessDays` gün gün ilerleyip Cumartesi ve Pazar'ı saymaz; negatif değerle geriye gider.

## Dikkat edilecekler

- `time.Parse` saat dilimi bilgisi olmayan metni UTC kabul eder; yerel saat isteniyorsa `time.ParseInLocation` kullanılır.
- İki zaman `==` ile değil `Equal` ile karşılaştırılmalı; `==` konumu ve monotonic saati de karşılaştırır.
- `AddDate` ay sonlarında normalleştirme yapar: 31 Ocak + 1 ay → 3 Mart (2026'da).
- Biçimde yanlış sayı kullanmak (2006 yerine 2025 yazmak) hata vermez; o sayı metin olarak çıktıya yazılır.
- `DiffDaysHours` farkın mutlak değerini alır; sıra önemli değil.
- `Age` doğum gününe göre hesaplar: doğum günü henüz gelmediyse bir eksik döner.

## Çalıştırma

```bash
go test -v ./15-time
```

## Kaynaklar

- [pkg.go.dev: time](https://pkg.go.dev/time)
- [pkg.go.dev: time (layout sabitleri)](https://pkg.go.dev/time#pkg-constants)
- [pkg.go.dev: time.Time.Format](https://pkg.go.dev/time#Time.Format)
- [pkg.go.dev: time.LoadLocation](https://pkg.go.dev/time#LoadLocation)
- [pkg.go.dev: time.Time.AddDate](https://pkg.go.dev/time#Time.AddDate)
- [pkg.go.dev: time/tzdata](https://pkg.go.dev/time/tzdata)

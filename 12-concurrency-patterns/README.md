# 12 · Eşzamanlılık Desenleri

Worker pool, fan-in, pipeline, semaphore ve mutex ile korunan istatistikler. `select` ve `context` gerektiren desenler (timeout, cancel, graceful shutdown, errgroup, rate limiter) henüz eklenmedi.

## İçerik

| Dosya           | Tanımlar                                                                 | Açıklama                                                |
| --------------- | ------------------------------------------------------------------------ | ------------------------------------------------------- |
| `workerpool.go` | `ProcessAll`                                                             | jobs / results channel'ları ve N worker ile worker pool |
| `stats.go`      | `PoolStats`, `RecordSuccess`, `RecordFailure`, `Snapshot`, `ProcessWithStats` | Worker pool'a mutex ile korunan sayaçlar eklemek   |
| `merge.go`      | `Merge`                                                                  | Generic fan-in: birden fazla channel'ı tek channel'da birleştirme |
| `pipeline.go`   | `Gen`, `Square`, `FilterEven`                                            | Aşamaları channel'larla bağlanan pipeline               |
| `semaphore.go`  | `LimitConcurrency`                                                       | Buffered channel ile eşzamanlı iş sayısını sınırlama    |

## Öğrendiklerim

**Worker pool hangi problemi çözer?**
Her iş için ayrı goroutine açmak yerine sabit sayıda worker işleri bir kuyruktan (`jobs`) alır. Böylece aynı anda çalışan iş sayısı kontrol altında kalır; veritabanı bağlantısı, HTTP isteği gibi sınırlı kaynaklar tükenmez.

**Bir channel'ı kim kapatmalı?**
Gönderen taraf. Birden fazla gönderen varsa hiçbiri tek başına kapatamaz; `ProcessAll` ve `Merge`'de ayrı bir goroutine `wg.Wait()` ile tüm göndericilerin bitmesini bekler, sonra `close` eder. Bir worker `results`'ı kapatsaydı diğerleri kapalı channel'a yazıp panic verirdi.

**Pipeline nasıl çalışır?**
Her aşama bir channel alır, yeni bir channel döndürür ve kendi goroutine'inde çalışır: `Gen → Square → FilterEven`. Aşamalar aynı anda çalışır; biri ikinci değeri üretirken diğeri ilkini işler. Her aşama işi bitince kendi çıkış channel'ını kapatır ve kapanma zincir boyunca sona yayılır.

**Semaphore nedir?**
Kapasitesi `limit` olan bir buffered channel, boş yer sayacı gibi kullanılır. İş başlamadan channel'a bir `struct{}` konur, doluysa yer açılana kadar beklenir; iş bitince bir değer alınıp yer açılır. 12 iş, limit 3 ve her biri 20 ms → yaklaşık 80 ms sürer.

**Sonuçlar neden sırasız?**
Hangi worker'ın önce bitireceği belli değildir. Sıra önemliyse sonuçlar index ile taşınır ya da toplandıktan sonra sıralanır; testler ve Example'lar bu yüzden sonucu sıralayarak karşılaştırır.

## Dikkat edilecekler

- `ProcessAll`'da `jobs`'u besleyen ve `results`'ı kapatan ayrı goroutine'ler var; ikisi de ana goroutine'de olsaydı unbuffered channel'lar yüzünden deadlock olurdu.
- `PoolStats.Snapshot` iki sayacı aynı kilit altında okur; ayrı ayrı okumak tutarsız bir görüntü verebilir.
- `ProcessWithStats` başarılı sonuçları ayrı bir mutex ile korunan slice'ta toplar; birden fazla goroutine aynı slice'a `append` yaparsa data race olur.
- Pipeline'da tüketici erken durursa üretici goroutine'ler sonsuza kadar bekler (goroutine leak). Çözümü `context` ile iptal; bu kısım `select` ve `context` öğrenilince eklenecek.
- `struct{}` bellekte yer kaplamaz; sadece sinyal taşıyan channel'larda tercih edilir.

## Çalıştırma

```bash
go test -v ./12-concurrency-patterns
go test -race ./12-concurrency-patterns
```

## Kaynaklar

- [Blog: Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [Blog: Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Blog: Go Concurrency Patterns: Timing out, moving on](https://go.dev/blog/concurrency-timeouts)
- [Talk: Go Concurrency Patterns (Rob Pike)](https://go.dev/talks/2012/concurrency.slide)
- [Spec: Select statements](https://go.dev/ref/spec#Select_statements)
- [Effective Go: Channels of channels](https://go.dev/doc/effective_go#chan_of_chan)
- [Effective Go: A leaky buffer](https://go.dev/doc/effective_go#leaky_buffer)
- [pkg.go.dev: context](https://pkg.go.dev/context)
- [pkg.go.dev: errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)

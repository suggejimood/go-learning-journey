# 12 · Eşzamanlılık Desenleri

Worker pool, fan-in, pipeline, semaphore ve mutex ile korunan istatistikler; ardından `select` ile timeout ve non-blocking işlemler, `context` ile iptal, graceful shutdown, "ilk error'da hepsini iptal et" ve `time.Ticker` ile rate limiter.

## İçerik

| Dosya           | Tanımlar                                                                 | Açıklama                                                |
| --------------- | ------------------------------------------------------------------------ | ------------------------------------------------------- |
| `workerpool.go` | `ProcessAll`                                                             | jobs / results channel'ları ve N worker ile worker pool |
| `stats.go`      | `PoolStats`, `RecordSuccess`, `RecordFailure`, `Snapshot`, `ProcessWithStats` | Worker pool'a mutex ile korunan sayaçlar eklemek   |
| `merge.go`      | `Merge`                                                                  | Generic fan-in: birden fazla channel'ı tek channel'da birleştirme |
| `pipeline.go`   | `Gen`, `Square`, `FilterEven`                                            | Aşamaları channel'larla bağlanan pipeline               |
| `semaphore.go`  | `LimitConcurrency`                                                       | Buffered channel ile eşzamanlı iş sayısını sınırlama    |
| `timeout.go`    | `ErrTimeout`, `WaitWithTimeout`, `DoWithTimeout`                         | `select` ve `time.After` ile süre sınırlı bekleme       |
| `nonblocking.go`| `TrySend`, `TryReceive`                                                  | `select` + `default` ile bloklamayan gönderim / okuma   |
| `context.go`    | `GenCtx`, `SquareCtx`, `TakeSquares`, `SumUntilDone`                     | `context.WithCancel` / `WithTimeout` ile durdurulabilen pipeline |
| `shutdown.go`   | `Pool`, `NewPool`, `Start`, `Submit`, `Shutdown`                         | Kuyruktaki işleri bitirip düzgünce kapanan worker pool  |
| `group.go`      | `Group`, `WithContext`, `Go`, `Wait`, `FetchAll`                         | errgroup benzeri: ilk error'da diğer işleri iptal etme  |
| `ratelimit.go`  | `Limiter`, `NewLimiter`, `Wait`, `Stop`, `RateLimited`                   | `time.Ticker` ile saniyede N iş                         |

## Öğrendiklerim

**Worker pool hangi problemi çözer?**
Her iş için ayrı goroutine açmak yerine sabit sayıda worker işleri bir kuyruktan (`jobs`) alır. Böylece aynı anda çalışan iş sayısı kontrol altında kalır; veritabanı bağlantısı, HTTP isteği gibi sınırlı kaynaklar tükenmez.

**Bir channel'ı kim kapatmalı?**
Gönderen taraf. Birden fazla gönderen varsa hiçbiri tek başına kapatamaz; `ProcessAll` ve `Merge`'de ayrı bir goroutine `wg.Wait()` ile tüm göndericilerin bitmesini bekler, sonra `close` eder. Bir worker `results`'ı kapatsaydı diğerleri kapalı channel'a yazıp panic verirdi.

**Pipeline nasıl çalışır?**
Her aşama bir channel alır, yeni bir channel döndürür ve kendi goroutine'inde çalışır: `Gen → Square → FilterEven`. Aşamalar aynı anda çalışır; biri ikinci değeri üretirken diğeri ilkini işler. Her aşama işi bitince kendi çıkış channel'ını kapatır ve kapanma zincir boyunca sona yayılır.

**Semaphore nedir?**
Kapasitesi `limit` olan bir buffered channel, boş yer sayacı gibi kullanılır. İş başlamadan channel'a bir `struct{}` konur, doluysa yer açılana kadar beklenir; iş bitince bir değer alınıp yer açılır. 12 iş, limit 3 ve her biri 20 ms → yaklaşık 80 ms sürer.

**`select` nasıl çalışır?**
Birden fazla channel işlemini aynı anda bekler ve ilk hazır olanı çalıştırır. Birden fazlası aynı anda hazırsa Go rastgele birini seçer; bu yüzden case'lerin sırasına güvenilmez. `time.After(d)` d süre sonra değer gönderen bir channel döndürür, `select` içinde timeout olarak kullanılır. `default` case'i varsa ve hiçbir channel hazır değilse `select` beklemez, `default`'u çalıştırır: `TrySend` ve `TryReceive` bu şekilde bloklamadan dener.

**context neden function'ların ilk parameter'ı olur?**
`context.Context` iptal sinyalini ve süre sınırını çağrı zinciri boyunca taşır. Her goroutine `select` içinde `<-ctx.Done()`'ı da dinler; context iptal edilince işini bırakıp çıkar. `GenCtx` sonsuz sayı üretir, ama `TakeSquares` istediği kadar aldıktan sonra `cancel()` çağırınca hem üretici hem kare alan goroutine durur. Go'da kural, context'i struct'ta saklamak yerine ilk parameter olarak `ctx` adıyla geçirmektir.

**Graceful shutdown nedir?**
Programı kapatırken yarım iş bırakmamak. `Pool.Shutdown` önce yeni iş kabulünü kapatır (`closed = true`), sonra `jobs` channel'ını kapatır; worker'lar kuyrukta kalan işleri bitirip `range`'den çıkar, `wg.Wait()` hepsinin bitmesini bekler. `sync.Once` sayesinde `Shutdown` iki kez çağrılsa bile channel iki kez kapatılmaz (panic olmaz).

**"İlk error'da hepsini iptal et" nasıl kurulur?**
`Group` paylaşılan bir context oluşturur. Bir iş error dönerse `sync.Once` ile yalnızca ilk error saklanır ve `cancel()` çağrılır; context'i dinleyen diğer işler beklemeyi bırakır. `Wait` tüm goroutine'leri bekleyip ilk error'ı döndürür. Bu, `golang.org/x/sync/errgroup`'un sadeleştirilmiş halidir; gerçek projede o paket kullanılır: `g, ctx := errgroup.WithContext(ctx)`, `g.Go(...)`, `g.Wait()`.

**Rate limiter nasıl çalışır?**
`time.Ticker` her `interval`'da bir değer gönderir. Her işten önce `Wait` bir tick bekler, böylece işler en fazla `interval` aralıkla çalışır. `Wait` context'i de dinler; iptal edilirse beklemeyi bırakıp `ctx.Err()` döner. İş bitince `Stop()` çağrılmazsa ticker kaynakları serbest bırakılmaz.

## Dikkat edilecekler

- `ProcessAll`'da `jobs`'u besleyen ve `results`'ı kapatan ayrı goroutine'ler var; ikisi de ana goroutine'de olsaydı unbuffered channel'lar yüzünden deadlock olurdu.
- `PoolStats.Snapshot` iki sayacı aynı kilit altında okur; ayrı ayrı okumak tutarsız bir görüntü verebilir.
- Pipeline'da tüketici erken durursa üretici goroutine'ler sonsuza kadar bekler (goroutine leak). Eski `Gen` bu soruna açık; `GenCtx` her gönderimde `ctx.Done()`'ı da dinlediği için leak olmaz.
- `DoWithTimeout`'ta sonuç channel'ı buffered (kapasite 1). Unbuffered olsaydı timeout sonrası kimse okumadığı için iş goroutine'i sonsuza kadar bloklanırdı. Timeout işi durdurmaz, sadece beklemeyi bırakır.
- `time.After` döngü içinde kullanılırsa her turda yeni timer oluşur; uzun döngülerde `time.NewTimer` veya context tercih edilir.
- `Pool.Submit` `Start`'a verilen context iptal edildiyse de `false` döner; aksi halde worker'lar çıkmışken gönderim sonsuza kadar beklerdi.
- `FetchAll`'da her goroutine sonucunu kendi index'ine yazar; farklı index'lere yazmak data race değildir, `append` olsaydı race olurdu.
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
- [pkg.go.dev: time.After](https://pkg.go.dev/time#After)
- [pkg.go.dev: time.Ticker](https://pkg.go.dev/time#Ticker)
- [pkg.go.dev: errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)

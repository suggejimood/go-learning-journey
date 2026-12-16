# 11 · Eşzamanlılık Temelleri

Goroutine, buffered ve unbuffered channel, channel yönü, `close` ve `range`, `sync.WaitGroup`, `sync.Mutex`, `sync.RWMutex`, `sync/atomic` ve `sync.Once`.

## İçerik

| Dosya          | Tanımlar                                               | Açıklama                                               |
| -------------- | ------------------------------------------------------ | ------------------------------------------------------ |
| `channels.go`  | `PingPong`, `Generate`, `Collect`, `BufferDemo`        | Unbuffered / buffered channel, yön, `close` ve `range` |
| `waitgroup.go` | `ParallelSquares`                                      | `sync.WaitGroup` ile goroutine'leri bekleme            |
| `counter.go`   | `CounterMutex`, `CounterAtomic`                        | Ortak sayaç: `sync.Mutex` ve `atomic.Int64`            |
| `safemap.go`   | `SafeMap`, `NewSafeMap`, `Get`, `Set`, `Delete`, `Len` | `sync.RWMutex` ile korunan generic map                 |
| `config.go`    | `Config`, `GetConfig`, `ConfigLoadCount`               | `sync.Once` ile tek seferlik başlatma                  |

## Öğrendiklerim

**Goroutine nedir?**
`go f()` ile başlatılan, Go runtime'ının yönettiği hafif bir iş parçasıdır. OS thread'inden çok daha ucuzdur; binlercesi aynı anda çalışabilir. `main` (veya çağıran function) bitince goroutine'ler beklenmez; beklemek için channel veya `WaitGroup` gerekir.

**Unbuffered ve buffered channel farkı nedir?**
Unbuffered channel'da gönderen, alıcı değeri alana kadar bekler; iki goroutine o anda buluşur. `PingPong` bu senkronizasyonla sırayı korur. Buffered channel (`make(chan int, n)`) kapasite dolana kadar beklemeden gönderir; `BufferDemo` alıcı olmadan tam `capacity` kadar değer gönderebilir.

**Channel ne zaman ve kim tarafından kapatılır?**
Sadece gönderen taraf, başka değer gelmeyeceğini bildirmek için kapatır. `for v := range ch` channel kapanınca biter; `Generate` bu yüzden `defer close(ch)` kullanır. Kapalı bir channel'a göndermek panic verir, kapalı bir channel'dan okumak zero value döner.

**Channel yönü neden belirtilir?**
`Generate` `<-chan int` döndürür; çağıran sadece okuyabilir, yanlışlıkla gönderemez veya kapatamaz. Bu kural derleyici tarafından kontrol edilir.

**Mutex ile atomic ne zaman seçilir?**
Tek bir sayıyı artırmak gibi basit işlemler için `atomic.Int64` yeterlidir ve daha hafiftir. Birden fazla değişkeni birlikte değiştiren veya map gibi bir yapıyı koruyan işlemler için `sync.Mutex` gerekir. Senkronizasyonsuz `count++` data race'tir ve sonuç eksik çıkar.

**`RWMutex` ne kazandırır?**
Birden fazla okuyucu `RLock` ile aynı anda okuyabilir; yazıcı `Lock` ile tek başına çalışır. Okumanın yazmadan çok olduğu `SafeMap` gibi yapılarda beklemeyi azaltır.

**`sync.Once` ne işe yarar?**
Verilen function'ı kaç goroutine çağırırsa çağırsın sadece bir kez çalıştırır ve diğerlerini bitene kadar bekletir. `GetConfig` kaç kez çağrılırsa çağrılsın `ConfigLoadCount` 1 kalır.

## Dikkat edilecekler

- Go 1.22'den beri döngü değişkenleri her iterasyonda yenidir; `ParallelSquares`'taki goroutine'ler `i` ve `n`'i güvenle kullanır.
- `ParallelSquares` her goroutine farklı bir index'e yazdığı için kilit gerektirmez; aynı elemana yazılsaydı data race olurdu.
- `wg.Add(1)` goroutine'in içinde değil, başlatılmadan **önce** çağrılmalı; yoksa `Wait` erken dönebilir.
- `Generate`'ten okuyan taraf erken durursa gönderen goroutine sonsuza kadar bekler (goroutine leak); bunu çözmek için `context` veya `done` channel'ı gerekir.
- `defer mu.Unlock()` panic durumunda da kilidi bırakır; `Mutex` içeren struct'lar kopyalanmamalı, pointer ile taşınmalı.
- Race detector (`make race`) Windows'ta cgo ve bir C derleyicisi gerektirir.

## Çalıştırma

```bash
go test -v ./11-concurrency-basics
go test -race ./11-concurrency-basics
```

## Kaynaklar

- [Tour of Go: Concurrency](https://go.dev/tour/concurrency/1)
- [Effective Go: Concurrency](https://go.dev/doc/effective_go#concurrency)
- [Spec: Go statements](https://go.dev/ref/spec#Go_statements)
- [Spec: Channel types](https://go.dev/ref/spec#Channel_types)
- [The Go Memory Model](https://go.dev/ref/mem)
- [Blog: Share Memory By Communicating](https://go.dev/blog/codelab-share)
- [Blog: Fixing For Loops in Go 1.22](https://go.dev/blog/loopvar-preview)
- [Data Race Detector](https://go.dev/doc/articles/race_detector)
- [pkg.go.dev: sync](https://pkg.go.dev/sync)
- [pkg.go.dev: sync/atomic](https://pkg.go.dev/sync/atomic)

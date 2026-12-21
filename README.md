# Go Learning Journey

[![CI](https://github.com/suggejimood/go-learning-journey/actions/workflows/ci.yml/badge.svg)](https://github.com/suggejimood/go-learning-journey/actions/workflows/ci.yml)

Go dilini konu konu ele alan bir öğrenme reposu. Her konu kendi paketi olarak duruyor; her paketin table-driven testleri var ve her konunun README'sinde öğrenilenler, dikkat edilecek noktalar ve resmi kaynaklar yer alıyor.

## Konular

| # | Konu | Neler var | Durum |
|---|---|---|---|
| 01 | [Temeller](./01-basics) | Variable, zero value, constant, iota, type conversion, logger | ✅ |
| 02 | [Kontrol Akışı](./02-control-flow) | if / switch, for'un tüm biçimleri, break / continue, FizzBuzz | ✅ |
| 03 | [Fonksiyonlar](./03-functions) | Çoklu dönüş, variadic, recursion, closure, memoization, matematik kütüphanesi | ✅ |
| 04 | [Koleksiyonlar (Array, Slice, Map)](./04-collections) | Array, slice iç yapısı, `make` / `append`, map, pointer | ✅ |
| 05 | [String ve Rune](./05-strings-runes) | UTF-8, rune, `strings`, `strconv`, `regexp`, `text/template`, `.env` parser | ✅ |
| 06 | [Struct ve Metotlar](./06-structs-methods) | Constructor, value / pointer receiver, composition, embedding, struct tag | ✅ |
| 07 | [Interface'ler](./07-interfaces) | Örtük interface, type switch, type assertion, interface embedding | ✅ |
| 08 | [Hata Yönetimi](./08-errors) | Sentinel error, özel error type, `errors.Is` / `As` / `Join`, `recover`, banka sistemi | ✅ |
| 09 | [Paketler ve Modüller](./09-packages-modules) | Alt paket, exported / unexported, `internal`, `init` sırası | ✅ |
| 10 | [Generics](./10-generics) | Type parameter, constraint, `comparable`, `cmp.Ordered`, generic Stack ve Set | ✅ |
| 11 | [Eşzamanlılık Temelleri](./11-concurrency-basics) | Goroutine, channel, WaitGroup, Mutex / RWMutex, atomic, `sync.Once` | ✅ |
| 12 | [Eşzamanlılık Desenleri](./12-concurrency-patterns) | Worker pool, fan-in, pipeline, semaphore, `select`, `context`, graceful shutdown, rate limiter | ✅ |
| 13 | [Test](./13-testing) | Table-driven test, `t.Helper`, `t.TempDir`, benchmark, fuzzing, fake | ✅ |
| 14 | [I/O ve JSON](./14-io-json) | Dosya okuma / yazma, `io.Reader`, JSON, özel `MarshalJSON`, `flag` | ✅ |
| 15 | [Zaman (time)](./15-time) | Biçimlendirme, saat dilimi, yaş ve iş günü hesabı | ✅ |
| 16 | [HTTP (net/http)](./16-net-http) | Go 1.22 routing, middleware, kişi yöneticisi REST API, `httptest`, graceful shutdown | ✅ |

✅ tamamlandı · 🟡 kısmen · ⬜ henüz başlanmadı

## Alıştırmalar

Birden fazla konuyu birleştiren küçük programlar (`go run` ile çalışır).

| Alıştırma | Kullanılan konular | Durum |
|---|---|---|
| [word-counter](./exercises/word-counter) | 04, 05 | ⬜ |
| [in-memory-kv](./exercises/in-memory-kv) | 06, 08, 10, 11 | ⬜ |
| [url-checker](./exercises/url-checker) | 07, 11, 12, 16 | ⬜ |
| [cli-todo](./exercises/cli-todo) | 06, 08, 14, 15 | ⬜ |

## Yapı

```
go-learning-journey/
├── 01-basics/ … 16-net-http/   # her konu ayrı bir paket + README + testler
├── exercises/                  # konuları birleştiren programlar
├── Makefile
├── .golangci.yml
└── .github/workflows/ci.yml    # vet + golangci-lint + go test -race
```

## Çalıştırma

Go 1.24 veya üstü gerekir.

```bash
make test      # go test ./...
make race      # testleri race detector ile çalıştırır
make examples  # Example fonksiyonlarını -v ile çalıştırır
make bench     # benchmark'lar
make cover     # coverage raporu
make lint      # golangci-lint
```

Tek bir konu için:

```bash
go test -v ./05-strings-runes
```

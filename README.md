# Go Learning Journey

[![CI](https://github.com/suggejimood/go-learning-journey/actions/workflows/ci.yml/badge.svg)](https://github.com/suggejimood/go-learning-journey/actions/workflows/ci.yml)

Go dilini konu konu ele alan bir öğrenme reposu. Her konu kendi paketi olarak duruyor; fonksiyonlar `Example` fonksiyonlarıyla çalıştırılıp çıktıları doğrulanıyor.

## Konular

| # | Konu | Durum |
|---|---|---|
| 01 | [Temeller](./01-basics) | ⬜ |
| 02 | [Kontrol Akışı](./02-control-flow) | ⬜ |
| 03 | [Fonksiyonlar](./03-functions) | ⬜ |
| 04 | [Koleksiyonlar (Array, Slice, Map)](./04-collections) | ⬜ |
| 05 | [String ve Rune](./05-strings-runes) | ⬜ |
| 06 | [Struct ve Metotlar](./06-structs-methods) | ⬜ |
| 07 | [Interface'ler](./07-interfaces) | ⬜ |
| 08 | [Hata Yönetimi](./08-errors) | ⬜ |
| 09 | [Paketler ve Modüller](./09-packages-modules) | ⬜ |
| 10 | [Generics](./10-generics) | ⬜ |
| 11 | [Eşzamanlılık Temelleri](./11-concurrency-basics) | ⬜ |
| 12 | [Eşzamanlılık Desenleri](./12-concurrency-patterns) | ⬜ |
| 13 | [Test](./13-testing) | ⬜ |
| 14 | [I/O ve JSON](./14-io-json) | ⬜ |
| 15 | [Zaman (time)](./15-time) | ⬜ |
| 16 | [HTTP (net/http)](./16-net-http) | ⬜ |

## Alıştırmalar

- [word-counter](./exercises/word-counter)
- [url-checker](./exercises/url-checker)
- [in-memory-kv](./exercises/in-memory-kv)
- [cli-todo](./exercises/cli-todo)

## Çalıştırma

```bash
make test      # go test ./...
make examples  # Example fonksiyonlarını -v ile çalıştırır
make race      # race detector ile
make lint      # golangci-lint
```

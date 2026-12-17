# 13 · Test

`testing` paketi: unit test, table-driven test ve `t.Run`, yardımcı function'lar, `t.TempDir` / `t.Cleanup`, benchmark, fuzzing ve fake implementasyonlarla test. Bu klasördeki örneklere ek olarak 01–12 ve 14–15'in her paketinde bir `_test.go` dosyası var.

## İçerik

| Dosya | Tanımlar | Açıklama |
| --- | --- | --- |
| `greet.go` | `Greet` | Test edilecek basit function |
| `greet_test.go` | `TestGreet`, `TestGreetTable` | İlk test ve table-driven test |
| `assert_test.go` | `assertEqual` | `t.Helper()` kullanan generic yardımcı |
| `report.go`, `report_test.go` | `WriteReport`, `TestWriteReport` | `t.TempDir()` ve `t.Cleanup()` |
| `../02-control-flow/control_flow_test.go` | `TestGrade` | `Grade` ve `GradeSwitch` için sınır değerli table test |
| `../05-strings-runes/bench_test.go` | `BenchmarkJoinCSV*`, `BenchmarkEmail*` | `b.Loop()` ile benchmark |
| `../05-strings-runes/strings_test.go` | `FuzzReverseString` | Fuzz testi |
| `../07-interfaces/interfaces_test.go` | `fakeNotifier` | Interface ile sahte (fake) bağımlılık |

## Öğrendiklerim

**Bir test nasıl yazılır?**
Dosya adı `_test.go` ile biter, function `TestXxx(t *testing.T)` imzasındadır. `go test` bu dosyaları sadece test sırasında derler; `go build` görmez.

**`t.Errorf` ile `t.Fatalf` farkı nedir?**
`t.Errorf` hatayı kaydeder ve teste devam eder; aynı testte birden fazla hata görülebilir. `t.Fatalf` testi hemen durdurur; sonraki satırlar anlamsız olacaksa kullanılır (`WriteReport` hata verirse dosyayı okumaya çalışmanın anlamı yok).

**Table-driven test neden bu kadar yaygın?**
Girdiler ve beklenen sonuçlar bir slice'ta durur, test mantığı bir kez yazılır. Yeni bir durum eklemek tek satırdır. `t.Run(tt.name, ...)` her satırı ayrı bir subtest yapar; hangi durumun başarısız olduğu adıyla görünür ve `go test -run 'TestGreetTable/boş'` ile tek başına çalıştırılabilir.

**`t.Helper()` ne işe yarar?**
Yardımcı function'ı işaretler; test başarısız olduğunda hata satırı olarak yardımcının içi değil, onu çağıran test satırı gösterilir.

**Example, Test, Benchmark ve Fuzz farkı nedir?**
`TestXxx` doğruluğu kontrol eder. `ExampleXxx` hem belge hem testtir; çıktısı `// Output:` yorumuyla karşılaştırılır. `BenchmarkXxx` performansı ölçer (`go test -bench=.`). `FuzzXxx` rastgele girdiler üretip bir özelliğin her zaman doğru kaldığını kontrol eder (`go test -fuzz=FuzzReverseString`).

**Benchmark ne gösterdi?**
`JoinCSVPlus` (`+=`) yaklaşık 92 µs ve 398 allocation, `JoinCSVBuilder` yaklaşık 2 µs ve 9 allocation. Regexp'i her çağrıda derlemek, paket seviyesinde bir kez derlemekten yaklaşık 16 kat yavaş.

**Interface'ler test edilebilirliği nasıl artırır?**
`NotifyAll` somut bir type değil `Notifier` interface'i aldığı için testte gerçek e-posta göndermeyen bir `fakeNotifier` verilebilir; fake hangi mesajların gönderildiğini kaydeder ve istenirse hata döndürür.

## Dikkat edilecekler

- Testler birbirinin sırasına veya ortak global duruma güvenmemeli; `go test -shuffle=on` sırayı karıştırır.
- Zamana bağlı kod `time.Now()`'ı içeride çağırmak yerine parametre olarak almalı; aksi halde test edilemez (15'teki `Age` ve `FormatLogAt`).
- Sırası garanti olmayan sonuçlar (map, goroutine) karşılaştırılmadan önce sıralanmalı.
- Fuzz testi bulduğu hatalı girdiyi `testdata/fuzz/` altına kaydeder; bu dosyalar commit edilirse normal `go test`'te de çalışır.
- `02-control-flow/count-down.go` için test yok; function sonuna fazladan 0 ekliyor, düzeltilince eklenecek.
- Coverage yüzdesi kodun çalıştırıldığını gösterir, doğru çalıştığını değil.

## Çalıştırma

```bash
make test                         # go test ./...
make race                         # race detector ile
make bench                        # benchmark'lar
make cover                        # coverage raporu
go test -run=^$ -fuzz=FuzzReverseString -fuzztime=10s ./05-strings-runes
```

## Kaynaklar

- [pkg.go.dev: testing](https://pkg.go.dev/testing)
- [Tutorial: Add a test](https://go.dev/doc/tutorial/add-a-test)
- [Tutorial: Getting started with fuzzing](https://go.dev/doc/tutorial/fuzz)
- [Go Wiki: TableDrivenTests](https://go.dev/wiki/TableDrivenTests)
- [Blog: Using Subtests and Sub-benchmarks](https://go.dev/blog/subtests)
- [Blog: Testable Examples in Go](https://go.dev/blog/examples)
- [Blog: The cover story](https://go.dev/blog/cover)
- [pkg.go.dev: testing.B.Loop](https://pkg.go.dev/testing#B.Loop)

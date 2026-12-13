# 03 · Functions

Çoklu ve named return value'lar, error döndürme, variadic function'lar, recursion, function value'ları, closure'lar ve memoization.

## İçerik

| Dosya           | Tanımlar                                                      | Açıklama                                          |
| --------------- | ------------------------------------------------------------- | ------------------------------------------------- |
| `divide.go`     | `Divide`                                                      | `(sonuç, error)` döndürme                         |
| `min-max.go`    | `MinMax`                                                      | Named return value'lar ve variadic parametre      |
| `sum.go`        | `Sum`                                                         | Variadic toplam                                   |
| `factorial.go`  | `Factorial`, `FactorialRecursive`                             | Döngülü ve recursive faktöriyel                   |
| `fibonacci.go`  | `Fibonacci`, `FibonacciMemo`                                  | Recursive ve memoization'lı Fibonacci             |
| `apply.go`      | `Apply`                                                       | Function'ı parametre olarak alma                  |
| `counter.go`    | `NewCounter`                                                  | Closure ile durum tutan function                  |
| `calculator.go` | `Operation`, `Calculate`                                      | Function type ve function değerli map             |
| `mathlib.go`    | `Average`, `Median`, `Mode`, `Power`, `GCD`, `LCM`, `IsPrime` | Bölüm projesi: matematik kütüphanesi              |
| `compose.go`    | `Compose`, `Memoize`                                          | Ekstra: function birleştirme ve genel memoization |

## Öğrendiklerim

**Go neden hataları exception yerine return value olarak veriyor?**
Bir function'ın hata verebileceği imzasından belli olur: `(float64, error)`. Hataların nerede ele alındığı kodda açıkça görünür. Hata yoksa `nil` döner; çağıran taraf `if err != nil` ile kontrol eder. `panic` sadece programın devam edemeyeceği programcı hataları içindir.

**Named return value'lar ne zaman faydalı?**
Dönüş değerlerinin anlamını imzada belgeler (`(lo, hi int, err error)`) ve function başında zero value'larıyla hazır olurlar. Kısa function'larda okunurluğu artırır. Uzun function'larda naked `return` okumayı zorlaştırır. İsimleri built-in'lerle (`min`, `max`) çakıştırmamak gerekir.

**Closure bir değişkeni nasıl "yakalar"?**
İç function, dış function'daki variable'a referans tutar. Dış function bittikten sonra da o variable yaşamaya devam eder. `NewCounter` her çağrıldığında yeni bir `count` oluşur; bu yüzden iki sayaç birbirinden bağımsızdır.

**Function'ların "birinci sınıf" olması ne demek?**
Function'lar variable'a atanabilir, parametre olarak verilebilir, başka function'dan döndürülebilir ve map'te saklanabilir. `Apply`, `Calculate` ve `Compose` bunun örnekleri.

**Recursion ne zaman kullanılmalı?**
Her recursive function'ın bir base case'i (durma koşulu) ve problemi küçülten bir recursive case'i vardır. Faktöriyel gibi basit işlerde döngülü versiyon daha verimlidir. Recursion ağaç, klasör yapısı, parsing gibi doğası gereği iç içe problemlerde öne çıkar.

## Dikkat edilecekler

- Düz recursive `Fibonacci` aynı değerleri tekrar tekrar hesaplar: `Fibonacci(40)` yaklaşık 400 ms, `FibonacciMemo(40)` ise 0.1 ms'nin altında sürer.
- `Factorial` int ile hesaplandığı için 20'den büyük değerlerde taşar (overflow).
- `float64(a / b)` önce tamsayı bölmesi yapar, sonra convert eder. Doğrusu `float64(a) / float64(b)`.
- Slice'ı variadic bir function'a verirken `Sum(nums...)` yazılır; `...` olmadan compile olmaz.
- Recursive bir closure tanımlamak için önce variable declare edilir (`var fib func(int) int`), sonra atanır. Yoksa function kendi adını göremez.
- `Median` sıralamayı kopya üzerinde yapar (`slices.Clone`), çağıranın slice'ını bozmaz.

## Çalıştırma

```bash
go test -v ./03-functions
```

## Kaynaklar

- [Spec: Function declarations](https://go.dev/ref/spec#Function_declarations)
- [Spec: Function types](https://go.dev/ref/spec#Function_types)
- [Spec: Function literals](https://go.dev/ref/spec#Function_literals)
- [Spec: Calls](https://go.dev/ref/spec#Calls)
- [Spec: Passing arguments to ... parameters](https://go.dev/ref/spec#Passing_arguments_to_..._parameters)
- [Spec: Return statements](https://go.dev/ref/spec#Return_statements)
- [Effective Go: Functions](https://go.dev/doc/effective_go#functions)
- [Effective Go: Multiple return values](https://go.dev/doc/effective_go#multiple-returns)
- [Effective Go: Named result parameters](https://go.dev/doc/effective_go#named-results)
- [Tour of Go: Function closures](https://go.dev/tour/moretypes/25)

# 02 · Control Flow

if/else, short statement'lı if, switch'in iki biçimi, `for`'un tüm kullanımları, `break`/`continue` ve range.

## İçerik

| Dosya               | Tanımlar        | Açıklama                                        |
| ------------------- | --------------- | ----------------------------------------------- |
| `if.go`             | `Grade`         | if/else if zinciriyle puanı harf notuna çevirme |
| `switch.go`         | `GradeSwitch`   | Aynı iş, tag'siz (expressionless) switch ile    |
| `day.go`            | `DayType`       | Değerli switch, bir case'te birden fazla değer  |
| `fizzbuzz.go`       | `FizzBuzz`      | Birbirini dışlayan koşullar, `strconv.Itoa`     |
| `sum-classic.go`    | `SumClassic`    | Üç parçalı `for`                                |
| `sum-while.go`      | `SumWhile`      | While tarzı `for koşul { }`                     |
| `sum-infinite.go`   | `SumInfinite`   | Sonsuz `for { }` + `break`                      |
| `first-negative.go` | `FirstNegative` | `range` ve erken `return`                       |
| `sum-odd.go`        | `SumOdd`        | `continue` ile eleman atlama                    |
| `has-access.go`     | `HasAccess`     | Short statement'lı if ve comma ok kalıbı        |
| `find-pair.go`      | `FindPair`      | Toplamı hedef sayıya eşit çifti bulma           |
| `count-down.go`     | `Countdown`     | Geri sayım                                      |

## Öğrendiklerim

**Go'da neden sadece `for` var, `while` yok?**
Tek bir anahtar kelime üç biçimi de karşılıyor: üç parçalı `for i := 0; i < n; i++`, while tarzı `for koşul { }` ve sonsuz döngü `for { }`. Dil daha küçük kalıyor.

**Tag'siz switch ne zaman if-else zincirinden daha okunur?**
Birden fazla aralık ya da koşul kontrol edilirken. `GradeSwitch`'te geçersiz değerler ilk case'te elendiği için alttaki case'lerde sadece alt sınır yazmak yetiyor. Case'ler yukarıdan aşağı denenir ve ilk eşleşmede durulur; Go'da `break` yazmaya gerek yoktur.

**Değerli switch ile tag'siz switch farkı nedir?**
`switch day { case "Cumartesi", "Pazar": }` eşitlik karşılaştırması yapar. `switch { case score >= 90: }` ise her case'te bağımsız bir bool koşul değerlendirir. Aralık kontrolü için ikincisi gerekir.

**`break` ve `continue` ne yapar?**
`break` döngüden tamamen çıkar, `continue` sadece o turu atlayıp bir sonrakine geçer. while'ın devam koşulu ile break'in çıkış koşulu birbirinin tersidir: `for i <= n { }` ile `for { if i > n { break } }` aynı işi yapar.

**Comma ok kalıbı neden önemli?**
`v, ok := m[key]` ile key'in map'te gerçekten olup olmadığını öğrenirsin. Yoksa `v` zero value olur; `ok` olmadan "kayıtlı ama değeri false" ile "hiç kayıtlı değil" durumları ayırt edilemez.

## Dikkat edilecekler

- **Off-by-one:** `<` ile `<=`, `>` ile `>=` farkı döngünün son elemanı dahil edip etmeyeceğini belirler. Eşitlik (`==`) ile çıkış koşulu, sayaç hedefi atlarsa sonsuz döngüye yol açabilir.
- Slice'ı index ile dolaşırken `i <= len(s)` panic verir (index out of range). `range` bu hatayı önler.
- `for _, v := range nums` satırında `v` index değil, **değerin kendisidir**. `nums[v]` yazmak yanlış.
- Birbirini dışlayan durumlar (FizzBuzz gibi) ayrı ayrı `if`'lerle değil, if / else if / else zinciriyle yazılmalı. En özel durum (15'e bölünme) en başta kontrol edilmeli.
- Go'da `-3 % 2` sonucu `-1`'dir; tek sayı kontrolü `v%2 != 0` ile yapılmalı.

## Çalıştırma

```bash
go test -v ./02-control-flow
```

## Kaynaklar

- [Spec: If statements](https://go.dev/ref/spec#If_statements)
- [Spec: Switch statements](https://go.dev/ref/spec#Switch_statements)
- [Spec: For statements](https://go.dev/ref/spec#For_statements)
- [Spec: For statements with range clause](https://go.dev/ref/spec#For_range)
- [Spec: Break statements](https://go.dev/ref/spec#Break_statements)
- [Spec: Continue statements](https://go.dev/ref/spec#Continue_statements)
- [Spec: Fallthrough statements](https://go.dev/ref/spec#Fallthrough_statements)
- [Spec: Labeled statements](https://go.dev/ref/spec#Labeled_statements)
- [Effective Go: Control structures](https://go.dev/doc/effective_go#control-structures)
- [Effective Go: Switch](https://go.dev/doc/effective_go#switch)
- [Blog: Fixing For Loops in Go 1.22](https://go.dev/blog/loopvar-preview)
- [Tour of Go: Flow control](https://go.dev/tour/flowcontrol/1)

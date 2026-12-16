# 08 · Hata Yönetimi

Sentinel error'lar, özel error type'ları, `%w` ile sarmalama, `errors.Is` / `errors.As`, `errors.Join`, `defer` ile hata zenginleştirme ve `recover`.

## İçerik

| Dosya            | Tanımlar                                                                | Açıklama                                            |
| ---------------- | ----------------------------------------------------------------------- | --------------------------------------------------- |
| `sentinel.go`    | `ErrInsufficientFunds`, `ErrInvalidAmount`, `ErrAccountNotFound`, ...   | Paket seviyesinde sentinel error'lar                |
| `transaction.go` | `TransactionError`, `Error`, `Unwrap`                                   | Bağlam taşıyan özel error type'ı                    |
| `withdraw.go`    | `Withdraw`, `IsInsufficient`, `TransactionOp`                           | `errors.Is` ve `errors.As` ile hata kontrolü        |
| `bank.go`        | `Bank`, `Account`, `NewBank`, `OpenAccount`, `Deposit`, `Transfer`, ... | Hataları katmanlar arasında taşıyan küçük bir banka |
| `validate.go`    | `ValidateTransfer`                                                      | `errors.Join` ile birden fazla hatayı birleştirme   |
| `retry.go`       | `TempError`, `Temporary`, `Retry`                                       | Davranışa göre hata kontrolü (`Temporary() bool`)   |
| `defer.go`       | `DeferOrder`, `LoadConfig`, `SafeDivide`                                | `defer` sırası, named result ve `recover`           |

## Öğrendiklerim

**Go'da hata neden bir değerdir?**
Exception yok; hata, son dönüş değeri olarak döner ve hemen `if err != nil` ile kontrol edilir. Bu, hata yolunu kodda görünür kılar ve her çağrının başarısız olabileceğini açıkça gösterir.

**Sentinel error ile özel error type'ı ne zaman seçilir?**
Çağıranın sadece "hangi hata?" sorusunu sorması yetiyorsa sentinel (`ErrInsufficientFunds`) yeterlidir. Hatayla birlikte bağlam da (işlem, hesap, tutar) taşınacaksa `TransactionError` gibi bir struct kullanılır; içindeki `Err` alanı yine bir sentinel tutar.

**`errors.Is` ve `errors.As` farkı nedir?**
`errors.Is(err, ErrInsufficientFunds)` zincirde belirli bir **değeri** arar. `errors.As(err, &te)` zincirde belirli bir **type'ı** arar ve bulursa onu `te`'ye atar. İkisinin de zinciri dolaşabilmesi için sarmalayan type'ın `Unwrap() error` method'u olmalıdır.

**`%w` ile `%v` arasındaki fark nedir?**
`fmt.Errorf("...: %w", err)` hatayı sarmalar ve zincirde tutar; `%v` sadece metnini kopyalar ve zinciri koparır. `LoadConfig` ve `Retry` `%w` kullandığı için asıl hata `errors.Is` ile hâlâ bulunabilir.

**Birden fazla hata nasıl döndürülür?**
`errors.Join(errs...)` hataları tek bir error'da birleştirir; liste boşsa veya hepsi `nil` ise `nil` döner. `errors.Is` birleştirilmiş hatanın her parçasına bakar.

**`defer` hata yönetiminde nasıl kullanılır?**
Named result (`(err error)`) ile, `defer` içindeki function `return`'den **sonra** çalışıp dönen hatayı değiştirebilir. `LoadConfig` her hataya dosya adını ekler, `Transfer` her hatayı `TransactionError` ile sarar. `defer`'lar LIFO sırasıyla çalışır: `DeferOrder` `defer 3, defer 2, defer 1` döndürür.

**`recover` ne zaman kullanılır?**
Sadece `defer` içinde çağrıldığında işe yarar ve panic'i yakalayıp normal bir hataya çevirir (`SafeDivide` sıfıra bölmeyi yakalar). Beklenen hatalar için panic kullanılmaz; `recover` paket sınırında beklenmedik panic'lere karşı bir güvenlik ağıdır.

## Dikkat edilecekler

- Hata mesajları küçük harfle başlar ve noktalama ile bitmez; çünkü genelde başka bir mesajın içine eklenirler.
- Error type'ı pointer receiver'lı ise (`*TransactionError`) `errors.As`'e verilen hedef de aynı type'ta olmalı: `var te *TransactionError`.
- `Transfer` hatayı ikinci kez sarar; zincirde birden fazla `TransactionError` olur ve `errors.As` en dıştakini bulur (`TransactionOp` `"transfer"` döner).
- `Transfer`'de para yatırma başarısız olursa çekilen tutar geri eklenir; aksi halde para kaybolur.
- `Retry`'a `attempts <= 0` verilirse `f` hiç çağrılmaz ama yine de nil olmayan bir hata döner.
- Para için `float64` sadece örnek amaçlı; gerçek uygulamada kuruş cinsinden tamsayı kullanılmalı.

## Çalıştırma

```bash
go test -v ./08-errors
```

## Kaynaklar

- [Blog: Error handling and Go](https://go.dev/blog/error-handling-and-go)
- [Blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Blog: Errors are values](https://go.dev/blog/errors-are-values)
- [Blog: Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [Effective Go: Errors](https://go.dev/doc/effective_go#errors)
- [Effective Go: Recover](https://go.dev/doc/effective_go#recover)
- [Go Wiki: Error strings](https://go.dev/wiki/CodeReviewComments#error-strings)
- [pkg.go.dev: errors](https://pkg.go.dev/errors)
- [pkg.go.dev: fmt.Errorf](https://pkg.go.dev/fmt#Errorf)

# 01 · Basics

Variable declaration biçimleri, temel type'lar, zero value'lar, constant'lar, iota ile typed enum'lar ve type conversion.

## İçerik

| Dosya          | Tanımlar                                       | Açıklama                                                               |
| -------------- | ---------------------------------------------- | ---------------------------------------------------------------------- |
| `variables.go` | `ZeroValues`, `DeclarationStyles`              | Zero value'lar ve üç declaration biçimi (`var T = v`, `var = v`, `:=`) |
| `constants.go` | `AppName`, `Version`, `DefaultPort`, `AppInfo` | Typed ve untyped constant'lar                                          |
| `types.go`     | `Celsius`, `Fahrenheit`, `CToF`, `FToC`        | float64 tabanlı yeni type'lar ve aralarında conversion                 |
| `convert.go`   | `TruncateToInt`, `IntToString`                 | float64 → int ve int → string conversion                               |
| `weekday.go`   | `Weekday`, `String`, `IsWeekend`               | iota ile typed enum ve `fmt.Stringer`                                  |
| `logger.go`    | `LogLevel`, `FormatLog`, `ShouldLog`, `Log`    | Bölüm projesi: seviyeli basit logger                                   |

## Öğrendiklerim

**`var` ile `:=` arasındaki fark nedir?**
`var` her yerde kullanılabilir; type açıkça yazılabilir ya da value'dan çıkarılabilir. `:=` sadece function içinde kullanılır ve type'ı her zaman value'dan çıkarır. Package level'da her satır bir anahtar kelimeyle (`var`, `const`, `func`, `type`, `import`) başlamak zorunda olduğu için orada `:=` compile olmaz.

**Zero value neden önemli?**
Go'da değer verilmeden declare edilen her variable kendi type'ının zero value'suyla başlar: `""`, `0`, `false`, `nil`. Bu sayede "tanımsız değer" diye bir durum yoktur. Ama pointer'ın zero value'su `nil`'dir ve `nil` bir pointer'ın içi okunamaz (`*p` panic verir).

**Typed ve untyped constant farkı nedir?**
Untyped bir constant (`const Version = "1.2.3"`) kullanıldığı yere göre uygun type'ı alır. Typed bir constant (`const DefaultPort int = 3000`) sadece kendi type'ıyla kullanılabilir.

**iota nasıl artar?**
Her `const (...)` bloğunda 0'dan başlar ve her satırda 1 artar. İfade yazılmayan satırlar bir önceki ifadeyi tekrarlar; bu yüzden `Monday Weekday = iota + 1` yazınca altındaki sabitler de `Weekday` type'ında olur ve 2, 3, 4… diye devam eder.

**Neden `string(65)` bir sayıyı metne çevirmez?**
`string(int)`, sayıyı bir Unicode karakter kodu olarak yorumlar: `string(65)` → `"A"`. Sayıyı metne çevirmek için `strconv.Itoa` kullanılır.

## Dikkat edilecekler

- `9/5` iki untyped integer constant'ın bölümüdür ve sonucu **1**'dir. Kesirli sonuç için `9.0/5` yazılmalı ya da işlem float bir variable üzerinden yapılmalı (`c*9/5`).
- `Celsius` ile `Fahrenheit`'ın underlying type'ı aynı (float64) olsa da birbirine otomatik dönüşmezler; `Fahrenheit(...)` ile açıkça convert edilmeleri gerekir.
- `int(f)` ondalık kısmı yuvarlamaz, **keser**.
- Typed enum'lar geçersiz değerleri engellemez: `Weekday(42)` geçerli bir koddur. Bunu `String()` içindeki `default` ile ele almak gerekir.

## Çalıştırma

```bash
go test -v ./01-basics
```

## Kaynaklar

- [Spec: Variables](https://go.dev/ref/spec#Variables)
- [Spec: Variable declarations](https://go.dev/ref/spec#Variable_declarations)
- [Spec: Short variable declarations](https://go.dev/ref/spec#Short_variable_declarations)
- [Spec: Constants](https://go.dev/ref/spec#Constants)
- [Spec: Iota](https://go.dev/ref/spec#Iota)
- [Spec: The zero value](https://go.dev/ref/spec#The_zero_value)
- [Spec: Numeric types](https://go.dev/ref/spec#Numeric_types)
- [Spec: Conversions](https://go.dev/ref/spec#Conversions)
- [Effective Go: Names](https://go.dev/doc/effective_go#names)
- [Effective Go: Constants](https://go.dev/doc/effective_go#constants)
- [Blog: Constants](https://go.dev/blog/constants)
- [pkg.go.dev: strconv](https://pkg.go.dev/strconv)
- [Tour of Go: Basics](https://go.dev/tour/basics/1)

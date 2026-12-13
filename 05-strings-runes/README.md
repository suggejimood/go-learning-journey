# 05 · Strings, Runes & Standard Library

Byte ve rune farkı, UTF-8, `strings`, `strconv`, `unicode`, `fmt` verb'leri, `regexp` ve `text/template`.

## İçerik

| Dosya          | Tanımlar                                                    | Açıklama                                     |
| -------------- | ----------------------------------------------------------- | -------------------------------------------- |
| `rune-info.go` | `RuneInfo`                                                  | Byte ve rune sayısı                          |
| `reverse.go`   | `ReverseString`, `IsPalindrome`                             | Rune bazlı ters çevirme ve palindrom         |
| `join.go`      | `JoinCSVPlus`, `JoinCSVBuilder`                             | `+` ile ve `strings.Builder` ile birleştirme |
| `case.go`      | `ToUpperTR`                                                 | Türkçe kurallarla büyük harf                 |
| `parse.go`     | `ParseKeyValue`, `ParseQuantity`, `ParsePrice`, `ParseFlag` | `strings.Cut` ve `strconv` ile parse         |
| `format.go`    | `FormatRow`, `CountCategories`                              | `fmt` hizalama ve `unicode` kategorileri     |
| `validate.go`  | `IsValidEmail`, `IsValidTRPhone`, `FindProductCodes`        | `regexp` ile doğrulama ve arama              |
| `invoice.go`   | `Invoice`, `InvoiceItem`, `RenderInvoice`                   | `text/template` ile fatura metni             |
| `env.go`       | `ParseEnv`, `GetString`, `GetInt`, `GetBool`                | Bölüm projesi: `.env` config parser          |
| `cipher.go`    | `Caesar`, `Slugify`                                         | Ekstra: Türk alfabesiyle şifreleme ve slug   |

## Öğrendiklerim

**Byte, rune ve karakter arasındaki fark nedir?**
Go string'leri UTF-8 kodlu byte dizileridir. İngilizce harfler 1 byte, Türkçe harfler (ı, ş, ç, ğ, ü, ö) 2 byte, emoji'ler 4 byte kaplar. `rune` bir Unicode karakterdir (`int32`'nin diğer adı). `len(s)` byte sayar, `utf8.RuneCountInString(s)` karakter sayar: `"ışık"` → 7 byte, 4 rune.

**Go string'leri neden değiştirilemez?**
String'ler immutable olduğu için güvenle paylaşılabilir ve kopyalanmaları ucuzdur. `s[0] = 'x'` compile olmaz. Değiştirmek için önce `[]rune` ya da `[]byte`'a çevrilir.

**`strings.Builder` neden daha verimli?**
`+=` her seferinde yeni bir string oluşturup eski içeriği kopyalar. `Builder` ise tek bir büyüyen tampon kullanır. Döngüde birleştirme yaparken fark büyür.

**`text/template` ile `html/template` ne zaman kullanılır?**
HTML üretirken `html/template` kullanılır; değerleri otomatik escape ederek XSS'e karşı korur. Düz metin (e-posta, rapor, config) için `text/template` kullanılır; aksi halde `Bob's` gibi değerler `Bob&#39;s` olarak çıkar.

**Türkçe metinlerle çalışırken nelere dikkat etmeli?**
Karakter sayısı için rune kullanılmalı. Büyük/küçük harf dönüşümünde `strings.ToUpper("istanbul")` → `ISTANBUL` olur; doğrusu için `unicode.TurkishCase` ile `strings.ToUpperSpecial` kullanılmalı (`İSTANBUL`).

## Dikkat edilecekler

- `ReverseString`'i byte bazlı yazmak Türkçe karakterleri bozar; `[]rune` üzerinden yapılmalı.
- `strconv`'nin Format/`Itoa` grubu error döndürmez; Parse/`Atoi` grubu döndürür, çünkü her string bir sayı değildir.
- Regex'ler package level'da `regexp.MustCompile` ile bir kez derlenmeli. Function içinde her çağrıda derlemek yavaştır.
- `\b` regex'te kelime sınırıdır; `Z1000` içinde `Z100`'ün eşleşmesini önler.
- `fmt` genişlikleri rune bazında hesaplar: `%-15s` Türkçe metinlerde de doğru hizalar.
- Template'ler struct alanlarının yanı sıra method'ları da çağırabilir (`{{.Total}}`).

## Çalıştırma

```bash
go test -v ./05-strings-runes
```

## Kaynaklar

- [Spec: String types](https://go.dev/ref/spec#String_types)
- [Spec: Rune literals](https://go.dev/ref/spec#Rune_literals)
- [Spec: String literals](https://go.dev/ref/spec#String_literals)
- [Spec: Conversions to and from a string type](https://go.dev/ref/spec#Conversions_to_and_from_a_string_type)
- [Effective Go: Printing](https://go.dev/doc/effective_go#printing)
- [Blog: Strings, bytes, runes and characters in Go](https://go.dev/blog/strings)
- [pkg.go.dev: strings](https://pkg.go.dev/strings)
- [pkg.go.dev: strconv](https://pkg.go.dev/strconv)
- [pkg.go.dev: unicode](https://pkg.go.dev/unicode)
- [pkg.go.dev: unicode/utf8](https://pkg.go.dev/unicode/utf8)
- [pkg.go.dev: fmt](https://pkg.go.dev/fmt)
- [pkg.go.dev: regexp](https://pkg.go.dev/regexp)
- [pkg.go.dev: regexp/syntax](https://pkg.go.dev/regexp/syntax)
- [pkg.go.dev: text/template](https://pkg.go.dev/text/template)
- [pkg.go.dev: html/template](https://pkg.go.dev/html/template)

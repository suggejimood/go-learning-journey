# 14 · I/O ve JSON

Dosya okuma ve yazma, `bufio`, `io.Reader`, `errors.Is` ile `fs.ErrNotExist`, `encoding/json`, özel `MarshalJSON`, `filepath.WalkDir` ve `flag` ile komut satırı argümanları.

## İçerik

| Dosya | Tanımlar | Açıklama |
| --- | --- | --- |
| `lines.go` | `ReadLines`, `WriteLines`, `FileExists` | `bufio.Scanner` / `bufio.Writer` ve `fs.ErrNotExist` |
| `env.go` | `ParseEnvReader` | 05'teki `ParseEnv`'i `io.Reader` ile kullanma |
| `jsonio.go` | `SaveJSON`, `LoadJSON`, `DecodeStrict` | JSON dosyası okuma/yazma, bilinmeyen alanları reddetme |
| `money.go` | `Money`, `String`, `MarshalJSON` | Kuruş cinsinden para ve `"1.234,50 TL"` biçimi |
| `walk.go` | `ListGoFiles` | `filepath.WalkDir` ile klasör tarama |
| `contacts.go` | `SaveContacts`, `LoadContacts` | Bölüm projesi: kişi listesini JSON dosyasında tutma |
| `cmd/greet/main.go` | `main` | `flag` ile `-name` ve `-count` alan küçük program |

## Öğrendiklerim

**`io.Reader` ve `io.Writer` neden bu kadar önemli?**
Tek method'lu bu interface'ler dosya, string, ağ bağlantısı ve HTTP gövdesini aynı şekilde ele almayı sağlar. `ParseEnvReader` testte `strings.NewReader` ile, gerçek kullanımda `os.File` ile çalışır; function'ın değişmesi gerekmez.

**Dosya yok hatası nasıl ayırt edilir?**
`os.Stat` / `os.Open` dönen hata `errors.Is(err, fs.ErrNotExist)` ile kontrol edilir. `FileExists` "dosya yok" durumunu hata değil `false` olarak döndürür; izin hatası gibi diğer durumlar ise hata olarak kalır. `LoadContacts` da dosya yoksa boş liste ile başlar.

**`Close`'un hatası neden önemli?**
Yazma işlemlerinde veri ancak `Close` (veya `Flush`) sırasında diske gidebilir; disk doluysa hata orada çıkar. `WriteLines` named return ve `defer` ile `Close` hatasını da döndürür, ama daha önce oluşan bir hatayı ezmez.

**Struct tag'leri JSON'da nasıl çalışır?**
`json:"name"` alan adını belirler, `omitempty` boş değeri atlar, `json:"-"` alanı hiç yazmaz. Küçük harfle başlayan (unexported) alanlar JSON'a hiç yazılmaz ve okunmaz.

**`Marshal` / `Unmarshal` ile `Encoder` / `Decoder` farkı nedir?**
`Marshal` / `Unmarshal` tüm veriyi bellekte bir `[]byte` olarak ister. `Encoder` / `Decoder` bir stream üzerinde çalışır; büyük dosyalar ve ağ bağlantıları için uygundur. `DecodeStrict`, `Decoder`'ın `DisallowUnknownFields` özelliğini kullanır.

**Özel JSON biçimi nasıl yazılır?**
Type'a `MarshalJSON() ([]byte, error)` method'u eklenir; `encoding/json` bu method'u otomatik çağırır. `Money(123450)` JSON'da `"1.234,50 TL"` olur.

## Dikkat edilecekler

- `nil` slice JSON'da `null`, boş slice `[]` olur; API'lerde bu fark istemciyi bozabilir.
- JSON'daki sayılar `any`'ye decode edilince `float64` olur.
- `bufio.Scanner` varsayılan olarak 64 KB'tan uzun satırlarda hata verir; döngü sonrası `scanner.Err()` kontrol edilmeli.
- `os.ReadFile` tüm dosyayı belleğe alır; çok büyük dosyalar satır satır veya stream olarak işlenmeli.
- Para için `float64` yerine kuruş cinsinden tamsayı kullanmak yuvarlama hatalarını önler; `Money` bu yüzden `int64`.
- `ListGoFiles` `.git` gibi gizli klasörleri atlar.

## Çalıştırma

```bash
go test -v ./14-io-json
go run ./14-io-json/cmd/greet -name Mehmet -count 2
```

## Kaynaklar

- [pkg.go.dev: os](https://pkg.go.dev/os)
- [pkg.go.dev: io](https://pkg.go.dev/io)
- [pkg.go.dev: io/fs](https://pkg.go.dev/io/fs)
- [pkg.go.dev: bufio](https://pkg.go.dev/bufio)
- [pkg.go.dev: encoding/json](https://pkg.go.dev/encoding/json)
- [pkg.go.dev: path/filepath](https://pkg.go.dev/path/filepath)
- [pkg.go.dev: flag](https://pkg.go.dev/flag)
- [Blog: JSON and Go](https://go.dev/blog/json)

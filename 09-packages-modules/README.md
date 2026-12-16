# 09 · Paketler ve Modüller

Modül yolu ile import, alt paketler, exported / unexported isimler, `internal` dizini ve `init` sırası.

## İçerik

| Dosya                       | Tanımlar                          | Açıklama                                             |
| --------------------------- | --------------------------------- | ---------------------------------------------------- |
| `mathx/mathx.go`            | `Sum`, `Average`, `ErrEmptyInput` | Ayrı bir alt paket                                   |
| `stats.go`                  | `Report`, `describe`              | Alt paketi modül yoluyla import etme                 |
| `internal/secret/secret.go` | `Token`, `suffix`                 | Sadece üst dizin ağacından import edilebilen paket   |
| `token.go`                  | `MaskedToken`, `mask`             | `internal` paketini kullanma ve rune bazlı maskeleme |
| `init.go`                   | `InitOrder`, `record`             | Paket seviyesi değişkenler ve birden fazla `init`    |

## Öğrendiklerim

**Paket ile modül arasındaki fark nedir?**
Paket, aynı dizindeki `.go` dosyalarının oluşturduğu birimdir. Modül, `go.mod` ile tanımlanan ve birden fazla paketi içeren sürümlenebilir birimdir. Import yolu modül yolu + dizindir: `github.com/suggejimood/go-learning-journey/09-packages-modules/mathx`.

**Dizin adı ile paket adı aynı olmak zorunda mı?**
Hayır. `09-packages-modules` dizininin paketi `packagesmodules`, `08-errors`'unki `errs`'dir; çünkü paket adı geçerli bir identifier olmalı. Import edilen isim dizin değil, `package` satırındaki addır. Yine de genel gelenek ikisinin aynı olmasıdır.

**Exported ve unexported nasıl belirlenir?**
Büyük harfle başlayan isimler (`Report`, `Sum`) paket dışından görünür; küçük harfle başlayanlar (`describe`, `mask`, `suffix`) sadece paket içinde kullanılır. Go'da `public` / `private` anahtar kelimesi yoktur.

**`internal` dizini ne işe yarar?**
`.../09-packages-modules/internal/secret` paketi sadece `09-packages-modules` ve altındaki paketlerden import edilebilir; başka bir yerden import edilirse derleyici hata verir. Böylece dışarıya açmadan paketler arasında kod paylaşılır.

**`init` ne zaman ve hangi sırayla çalışır?**
Önce import edilen paketler başlatılır, ardından paket seviyesi değişkenler, en son `init` function'ları. Bir dosyada birden fazla `init` olabilir ve yazılış sırasıyla çalışırlar: `InitOrder` `package level variable, init 1, init 2` döndürür. `init` elle çağrılamaz.

## Dikkat edilecekler

- `init` içinde ağır iş veya hata verebilecek işlem yapılmamalı; hata döndüremez ve test edilmesi zordur. Açık bir constructor tercih edilmeli.
- Birden fazla dosyadaki `init`'lerin sırası dosya adı sırasına bağlıdır; bu sıraya güvenen kod yazılmamalı.
- `InitOrder` iç slice'ın bir kopyasını döndürür; aksi halde çağıran paketin durumunu değiştirebilir.
- `mask` `[]rune` üzerinde çalışır; `[]byte` kullansaydı çok baytlı karakterleri bölerdi.
- Kullanılmayan import derleme hatasıdır; sadece yan etkisi için import gerekiyorsa `import _ "paket"` yazılır.

## Çalıştırma

```bash
go test -v ./09-packages-modules/...
```

## Kaynaklar

- [How to Write Go Code](https://go.dev/doc/code)
- [Go Modules Reference](https://go.dev/ref/mod)
- [Spec: Packages](https://go.dev/ref/spec#Packages)
- [Spec: Exported identifiers](https://go.dev/ref/spec#Exported_identifiers)
- [Spec: Package initialization](https://go.dev/ref/spec#Package_initialization)
- [Effective Go: init](https://go.dev/doc/effective_go#init)
- [Effective Go: Package names](https://go.dev/doc/effective_go#package-names)
- [Go Command: Internal Directories](https://pkg.go.dev/cmd/go#hdr-Internal_Directories)
- [Blog: Package names](https://go.dev/blog/package-names)
- [Blog: Using Go Modules](https://go.dev/blog/using-go-modules)

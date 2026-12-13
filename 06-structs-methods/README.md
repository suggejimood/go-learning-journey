# 06 · Structs & Methods

Struct tanımlama, constructor deseni, value ve pointer receiver, composition, embedding, struct karşılaştırma ve struct tag'leri.

## İçerik

| Dosya           | Tanımlar                                                     | Açıklama                                    |
| --------------- | ------------------------------------------------------------ | ------------------------------------------- |
| `employee.go`   | `Employee`, `NewEmployee`, `FullName`, `Deactivate`, `Raise` | Constructor, value ve pointer receiver      |
| `address.go`    | `Address`, `FullAddress`, `Customer`, `ShippingLabel`        | Composition: struct içinde struct           |
| `base-model.go` | `BaseModel`, `Touch`                                         | Ortak alanlar ve pointer receiver'lı method |
| `product.go`    | `Product`                                                    | `BaseModel`'i embed eder                    |
| `user.go`       | `User`                                                       | `BaseModel`'i embed eder                    |
| `point.go`      | `Point`, `SamePoint`                                         | `==` ile struct karşılaştırma               |
| `api-user.go`   | `APIUser`                                                    | JSON struct tag'leri                        |

## Öğrendiklerim

**Value ve pointer receiver ne zaman seçilir?**
Method struct'ı değiştiriyorsa (`Deactivate`, `Raise`, `Touch`) pointer receiver gerekir; value receiver kopyayı değiştirir ve asıl struct etkilenmez. Sadece okuyan method'larda (`FullName`, `FullAddress`) value receiver yeterlidir. Büyük struct'larda kopyalama maliyetinden kaçınmak için de pointer tercih edilir.

**Go'da kalıtım yok; composition ve embedding bunun yerine ne sunuyor?**
Composition'da struct başka bir struct'ı isimli bir alan olarak içerir (`ShippingAddress Address`); erişim `c.ShippingAddress.City` şeklindedir. Embedding'de type isimsiz yazılır (`BaseModel`); alanları ve method'ları dış struct'a yükseltilir (promoted): `p.ID`, `p.Touch(...)`.

**Embedding ile kalıtım arasındaki fark ne?**
`Product` bir `BaseModel` **değildir**, bir `BaseModel` **içerir**. `BaseModel` bekleyen bir function'a `Product` verilemez. Embedding kod tekrarını önler, ama bir type hiyerarşisi kurmaz.

**Constructor function'ları neden `New` ile başlar?**
Go'da constructor diye bir dil özelliği yoktur; `NewEmployee` sıradan bir function'dır ve bu bir isimlendirme geleneğidir. Doğrulama yapıp `(*Employee, error)` döndürmesi, geçersiz bir nesnenin hiç oluşturulmamasını sağlar.

**Struct tag'leri ne işe yarar?**
Alanların yanındaki `` `json:"id"` `` gibi etiketleri Go'nun kendisi kullanmaz; `encoding/json` gibi paketler okur. `json:"-"` alanı JSON'a hiç yazmaz (şifre gibi), `omitempty` boşsa atlar.

## Dikkat edilecekler

- Constructor bir method olarak (`func (e *Employee) NewEmployee`) yazılırsa çağırmak için önce bir Employee gerekir; receiver'sız function olmalı.
- Yüzde hesabında `percent/100` unutulursa `Raise(10)` maaşı on katına çıkarır.
- Struct'a slice ya da map alanı eklenirse `==` ile karşılaştırma compile olmaz.
- `map[string]Employee` içinde `m["x"].Salary = 100` compile olmaz; değer okunup değiştirilip tekrar yazılmalı ya da map pointer tutmalı.
- `Base BaseModel` composition'dır, `BaseModel` embedding'dir. Promoted alanlar sadece ikincisinde çalışır.
- Bir type'ın method'larında value ve pointer receiver'ı karıştırmamak önerilir.

## Çalıştırma

```bash
go test -v ./06-structs-methods
```

## Kaynaklar

- [Spec: Struct types](https://go.dev/ref/spec#Struct_types)
- [Spec: Method declarations](https://go.dev/ref/spec#Method_declarations)
- [Spec: Method sets](https://go.dev/ref/spec#Method_sets)
- [Spec: Selectors](https://go.dev/ref/spec#Selectors)
- [Spec: Composite literals](https://go.dev/ref/spec#Composite_literals)
- [Spec: Method values](https://go.dev/ref/spec#Method_values)
- [Spec: Method expressions](https://go.dev/ref/spec#Method_expressions)
- [Spec: Comparison operators](https://go.dev/ref/spec#Comparison_operators)
- [Effective Go: Composite literals](https://go.dev/doc/effective_go#composite_literals)
- [Effective Go: Methods](https://go.dev/doc/effective_go#methods)
- [Effective Go: Pointers vs. Values](https://go.dev/doc/effective_go#pointers_vs_values)
- [Effective Go: Embedding](https://go.dev/doc/effective_go#embedding)
- [Go Wiki: Code Review Comments (Receiver Type)](https://go.dev/wiki/CodeReviewComments#receiver-type)

# 07 · Interfaces

Örtük (implicit) interface uygulama, polymorphism, `fmt.Stringer`, type switch, type assertion, interface embedding ve compile-time interface kontrolü.

## İçerik

| Dosya         | Tanımlar                                                                        | Açıklama                                               |
| ------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------ |
| `shape.go`    | `Shape`, `Rectangle`, `Circle`, `Triangle`, `TotalArea`, `Describe`, `AsCircle` | Interface, polymorphism, type switch ve type assertion |
| `notifier.go` | `Notifier`, `EmailNotifier`, `SMSNotifier`, `PushNotifier`, `NotifyAll`         | Tek method'lu küçük interface                          |
| `storage.go`  | `Saver`, `Loader`, `Storage`, `MemoryStorage`, `ErrNotFound`                    | Interface embedding ve map tabanlı uygulama            |

## Öğrendiklerim

**Go'da interface'ler neden örtük uygulanır?**
Bir type, interface'in method'larına sahipse onu otomatik olarak uygular; `implements` yazılmaz. Bu sayede interface'i, onu kullanan tarafta tanımlamak mümkün olur ve bağımlılıklar azalır.

**Küçük interface'ler neden tercih edilir?**
Tek method'lu bir interface'i uygulamak kolaydır ve çok farklı type'lar onu karşılayabilir (`io.Reader`, `fmt.Stringer`, `Notifier`). Büyük interface'ler küçüklerin embed edilmesiyle oluşturulur: `Storage` = `Saver` + `Loader`.

**nil interface ile içinde nil pointer olan interface farkı nedir?**
Bir interface değeri type ve değerden oluşur. İçine nil bir `*MyError` konmuş bir `error`'ın type kısmı dolu olduğu için `err != nil` true döner. Hata yoksa her zaman doğrudan `nil` döndürülmeli.

**Type switch ile type assertion ne zaman kullanılır?**
Tek bir type'ı kontrol etmek için comma ok'lu type assertion (`c, ok := s.(Circle)`); birden fazla olasılık için type switch (`switch x := v.(type)`). ok olmadan yanlış type'a assertion panic verir.

**Compile-time interface kontrolü nasıl yapılır?**
`var _ Shape = Rectangle{}` satırı, Rectangle bir method'u eksik bırakırsa kodu derletmez. Method'ları pointer receiver'lı olan type'lar için `var _ Storage = (*MemoryStorage)(nil)` yazılır.

## Dikkat edilecekler

- Method'ları pointer receiver'lı bir type'ın **değeri** interface'e atanamaz; pointer'ı atanabilir (method set kuralı).
- Type switch'te case sırası önemlidir; ilk tutan case çalışır.
- `any` her şeyi kabul eder ama type safety'yi kaybettirir; mümkünse belirli interface'ler tercih edilmeli.
- `MemoryStorage` veriyi kaydederken ve okurken `slices.Clone` ile kopyalar; aksi halde çağıranın slice'ı sonradan değişirse depodaki veri de değişir.
- Boş struct'lar (`struct{}`) sadece method taşımak için kullanılabilir ve bellekte yer kaplamaz.

## Çalıştırma

```bash
go test -v ./07-interfaces
```

## Kaynaklar

- [Spec: Interface types](https://go.dev/ref/spec#Interface_types)
- [Spec: Implementing an interface](https://go.dev/ref/spec#Implementing_an_interface)
- [Spec: Method sets](https://go.dev/ref/spec#Method_sets)
- [Spec: Type assertions](https://go.dev/ref/spec#Type_assertions)
- [Spec: Type switches](https://go.dev/ref/spec#Type_switches)
- [Effective Go: Interfaces and other types](https://go.dev/doc/effective_go#interfaces_and_types)
- [Effective Go: Interface conversions and type assertions](https://go.dev/doc/effective_go#interface_conversions)
- [Effective Go: Generality](https://go.dev/doc/effective_go#generality)
- [Effective Go: Interface checks](https://go.dev/doc/effective_go#blank_implements)
- [Go FAQ: Why is my nil error value not equal to nil?](https://go.dev/doc/faq#nil_error)
- [Blog: The Laws of Reflection (interface bölümü)](https://go.dev/blog/laws-of-reflection)
- [pkg.go.dev: fmt.Stringer](https://pkg.go.dev/fmt#Stringer)
- [pkg.go.dev: sort](https://pkg.go.dev/sort)
- [pkg.go.dev: io.Writer](https://pkg.go.dev/io#Writer)

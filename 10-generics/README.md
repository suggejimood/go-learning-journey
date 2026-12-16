# 10 · Generics

Type parameter'lı function'lar ve type'lar, `any`, `comparable`, `cmp.Ordered`, union constraint'ler ve type inference.

## İçerik

| Dosya           | Tanımlar                                                                       | Açıklama                                    |
| --------------- | ------------------------------------------------------------------------------ | ------------------------------------------- |
| `comparable.go` | `Contains`, `Unique`, `CountOccurrences`                                       | `comparable` constraint ve generic map key  |
| `functional.go` | `Map`, `Filter`, `Reduce`                                                      | Birden fazla type parameter (`T`, `U`, `A`) |
| `numbers.go`    | `Number`, `Sum`, `Max`, `Min`, `Clamp`                                         | Union constraint ve `cmp.Ordered`           |
| `stack.go`      | `Stack`, `Push`, `Pop`, `Peek`, `Len`                                          | Generic type ve zero value döndürme         |
| `pair.go`       | `Pair`, `SortedPairs`                                                          | Generic struct ve sıralı map dolaşma        |
| `set.go`        | `Set`, `NewSet`, `Add`, `Has`, `Union`, `Intersect`, `SortedValues`, `GroupBy` | `map[T]struct{}` tabanlı set                |

## Öğrendiklerim

**Generics ne zaman kullanılır?**
Aynı algoritma farklı type'lar için tekrar tekrar yazılıyorsa (`Contains`, `Map`, `Stack`). Davranış type'a göre değişiyorsa interface daha uygundur. Generics'ten önce bunun yolu `any` ve type assertion'dı; generics aynı işi compile-time type safety ile yapar.

**Constraint nedir?**
Type parameter'ın hangi type'larla kullanılabileceğini söyleyen bir interface'tir. `any` her type'ı kabul eder ama `==` veya `<` kullanmaya izin vermez. `comparable` `==` ve map key olmayı, `cmp.Ordered` ayrıca `<` ve `>` kullanmayı sağlar. `Number` gibi union constraint'ler `+` gibi operatörlere izin verir.

**`~` ne işe yarar?**
`int | int64 | float64` sadece bu üç type'ı kabul eder; `type Celsius float64` underlying type'ı `float64` olsa da `Sum`'a verilemez. `~float64` yazılsaydı underlying type'ı `float64` olan her type kabul edilirdi. `cmp.Ordered` bu yüzden `~` ile tanımlıdır.

**Type inference ne zaman çalışmaz?**
Type argument'ı parametrelerden çıkarılabiliyorsa yazılmaz: `Contains(names, "ali")`. Çıkarılamıyorsa elle verilir: argümansız `NewSet[int]()` veya `var s Stack[string]`.

**Method'lar neden kendi type parameter'ına sahip olamaz?**
Go buna izin vermez; method'lar sadece type'ın parametrelerini (`Set[T]`'nin `T`'si) kullanabilir. Bu yüzden `GroupBy` ek bir `K` istediği, `SortedValues` ise `comparable`'dan daha sıkı bir `cmp.Ordered` gerektirdiği için method değil function olarak yazıldı.

**Generic bir type'ta zero value nasıl döndürülür?**
`var zero T` her `T` için o type'ın zero value'sunu verir. `Pop` ve `Peek` boş stack'te `(zero, false)` döndürür; comma ok deseni sayesinde zero value ile gerçek değer karıştırılmaz.

## Dikkat edilecekler

- Map'lerde dolaşma sırası rastgeledir; `SortedPairs` ve `SortedValues` sıralı sonuç için `slices.Sorted(maps.Keys(m))` kullanır.
- `Set` boş değer için `struct{}` tutar; `map[T]bool`'a göre bellekte yer kaplamaz.
- `Stack`'in zero value'su kullanıma hazırdır, ama `Set` `NewSet` ile oluşturulmalı; nil map'e yazmak panic verir.
- `Unique` ilk görülme sırasını korur; `Filter` hiçbir eleman tutmazsa boş slice değil `nil` döner.
- Generics her yerde gerekmez; tek bir type için yazılan function'ı generic yapmak sadece okunabilirliği düşürür.

## Çalıştırma

```bash
go test -v ./10-generics
```

## Kaynaklar

- [Tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics)
- [Blog: An Introduction To Generics](https://go.dev/blog/intro-generics)
- [Blog: When To Use Generics](https://go.dev/blog/when-generics)
- [Blog: Everything You Always Wanted to Know About Type Inference](https://go.dev/blog/type-inference)
- [Spec: Type parameter declarations](https://go.dev/ref/spec#Type_parameter_declarations)
- [Spec: Type constraints](https://go.dev/ref/spec#Type_constraints)
- [Spec: General interfaces](https://go.dev/ref/spec#General_interfaces)
- [pkg.go.dev: cmp](https://pkg.go.dev/cmp)
- [pkg.go.dev: slices](https://pkg.go.dev/slices)
- [pkg.go.dev: maps](https://pkg.go.dev/maps)

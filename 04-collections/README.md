# 04 · Collections & Pointers

Array'in value type olması, slice'ın iç yapısı (pointer, len, cap), `make`, `append`, slice expression'lar, map'ler ve pointer'lar.

## İçerik

| Dosya                | Tanımlar                                       | Açıklama                                        |
| -------------------- | ---------------------------------------------- | ----------------------------------------------- |
| `identity-matrix.go` | `IdentityMatrix`                               | `[3][3]int` array ve zero value                 |
| `modif-array.go`     | `ModifyArray`, `ModifyArrayPtr`                | Array'in kopyalanması ve pointer ile değiştirme |
| `cap-growth.go`      | `CapGrowth`                                    | `append` sırasında capacity'nin büyümesi        |
| `make-info.go`       | `MakeInfo`                                     | `make` ile len ve cap                           |
| `remove-at.go`       | `RemoveAt`                                     | Orijinali bozmadan eleman silme                 |
| `search.go`          | `Reverse`, `Contains`, `IndexOf`               | Slice üzerinde arama ve ters çevirme            |
| `words.go`           | `WordFrequency`, `SortedKeys`, `GroupByLength` | Map ile sayma, sıralı key'ler ve gruplama       |
| `subslice.go`        | `SafeSubSlice`                                 | Full slice expression ile güvenli sub-slice     |
| `pointers.go`        | `Double`, `Swap`                               | Pointer ile değiştirme ve nil kontrolü          |

## Öğrendiklerim

**Array ve slice arasındaki temel fark nedir?**
Array'in boyutu type'ının parçasıdır (`[3]int` ≠ `[4]int`) ve değişmez. Function'a verilince tamamı kopyalanır. Slice'ın boyutu değişebilir; function'a verilince sadece küçük başlığı kopyalanır ve arkadaki veri paylaşılır.

**Bir slice'ın arkasında ne var?**
Üç bilgi: arka plandaki array'e bir pointer, `len` (görebildiği eleman sayısı) ve `cap` (arka array'de büyüyebileceği toplam alan). Slice kendi içinde veri tutmaz; bir array'e bakan bir penceredir.

**`append` ne zaman yeni bir array ayırır?**
`len == cap` olduğunda. Yeni ve daha büyük bir array ayrılır, elemanlar kopyalanır. Küçük slice'larda capacity ikiye katlanır (1, 2, 4, 8, … 512), büyüklerde artış oranı düşer (512 → 848 → 1280). Bu yüzden `append`'in sonucu her zaman tekrar atanmalıdır: `s = append(s, x)`.

**`make([]T, n)` ile `make([]T, 0, n)` farkı nedir?**
İlki n tane zero value'lu eleman oluşturur; index ile yazmak için uygundur. İkincisi boş ama n'lik yer ayrılmış bir slice oluşturur; `append` ile doldurmak için uygundur. Karıştırılırsa `append` elemanları beklenmedik şekilde sona ekler.

**Map'lerde iterasyon sırası neden rastgele?**
Go bunu bilerek rastgeleleştirir, böylece koda sıraya bağımlılık sızmaz. Sıralı sonuç gerekiyorsa key'ler toplanıp sıralanır: `slices.Sorted(maps.Keys(m))`.

**Go'da pointer aritmetiği neden yok?**
Bellek güvenliği için. Pointer sadece bir değerin adresini tutar; `p++` gibi işlemler yapılamaz. Bu da C'deki pek çok bellek hatasını baştan engeller.

## Dikkat edilecekler

- **Sub-slice tuzağı:** `s[1:3]`'e `append` yapmak orijinal slice'taki bir sonraki elemanın üzerine yazabilir. Full slice expression `s[1:3:3]` capacity'yi sınırlayıp bunu önler.
- `append(s[:i], s[i+1:]...)` kısa bir silme yöntemidir ama orijinal slice'ı değiştirir. `RemoveAt` bu yüzden yeni bir slice oluşturuyor.
- nil map'ten okumak güvenlidir, ama nil map'e yazmak panic verir. `make` ile oluşturulan map nil değildir.
- `range` değişkeni bir kopyadır; ona atama yapmak slice'ı değiştirmez. Index ile yazmak gerekir.
- Map'ler kopyalanmadan referans gibi davranır: function içinde map'e eklenen key çağıranda da görünür.
- `len("ışık")` byte sayar (7); harf sayısı için `len([]rune(s))` ya da `utf8.RuneCountInString` kullanılır.

## Çalıştırma

```bash
go test -v ./04-collections
```

## Kaynaklar

- [Spec: Array types](https://go.dev/ref/spec#Array_types)
- [Spec: Slice types](https://go.dev/ref/spec#Slice_types)
- [Spec: Slice expressions](https://go.dev/ref/spec#Slice_expressions)
- [Spec: Map types](https://go.dev/ref/spec#Map_types)
- [Spec: Pointer types](https://go.dev/ref/spec#Pointer_types)
- [Spec: Address operators](https://go.dev/ref/spec#Address_operators)
- [Spec: Appending and copying slices](https://go.dev/ref/spec#Appending_and_copying_slices)
- [Spec: Making slices, maps and channels](https://go.dev/ref/spec#Making_slices_maps_and_channels)
- [Spec: Length and capacity](https://go.dev/ref/spec#Length_and_capacity)
- [Effective Go: Arrays](https://go.dev/doc/effective_go#arrays)
- [Effective Go: Slices](https://go.dev/doc/effective_go#slices)
- [Effective Go: Maps](https://go.dev/doc/effective_go#maps)
- [Effective Go: Append](https://go.dev/doc/effective_go#append)
- [Effective Go: Allocation with make](https://go.dev/doc/effective_go#allocation_make)
- [Blog: Go Slices: usage and internals](https://go.dev/blog/slices-intro)
- [Blog: Arrays, slices (and strings): The mechanics of append](https://go.dev/blog/slices)
- [Blog: Go maps in action](https://go.dev/blog/maps)
- [pkg.go.dev: slices](https://pkg.go.dev/slices)
- [pkg.go.dev: maps](https://pkg.go.dev/maps)

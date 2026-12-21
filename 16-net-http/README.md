# 16 · HTTP (net/http)

HTTP sunucusu ve istemcisi, Go 1.22 routing (method ve path parameter), middleware, JSON API, `httptest` ile test ve graceful shutdown. Konu projesi: kişi yöneticisi REST API.

## İçerik

| Dosya | Tanımlar | Açıklama |
| --- | --- | --- |
| `health.go` | `HealthHandler` | `/health` isteğine `{"status":"ok"}` döner |
| `json.go` | `writeJSON`, `writeError`, `decodeJSON` | JSON cevap, tutarlı error formatı, güvenli gövde decode |
| `middleware.go` | `Middleware`, `Chain`, `Logging`, `Recover` | Loglama ve panic yakalayıp 500 dönen middleware'ler |
| `store.go` | `Contact`, `ContactInput`, `Validate`, `ContactStore`, `MemoryStore`, `ErrNotFound` | Interface arkasında RWMutex ile korunan in-memory depolama |
| `api.go` | `ContactsAPI`, `Routes`, `NewHandler` | CRUD endpoint'leri |
| `client.go` | `NewClient`, `FetchStatus`, `GetJSON` | Timeout ve context ile iptal edilebilen istemci |
| `server.go` | `NewServer`, `Serve`, `Run` | Timeout'ları ayarlı sunucu ve graceful shutdown |
| `cmd/server` | `main` | `signal.NotifyContext` ile Ctrl+C'de düzgün kapanan sunucu |

### Endpoint'ler

| Method | Path | Başarılı | Error |
| --- | --- | --- | --- |
| `GET` | `/health` | 200 | |
| `GET` | `/contacts` | 200, liste | |
| `POST` | `/contacts` | 201, `Location` header | 400 bozuk JSON, 422 doğrulama |
| `GET` | `/contacts/{id}` | 200 | 400 geçersiz id, 404 |
| `PUT` | `/contacts/{id}` | 200 | 400, 404, 422 |
| `DELETE` | `/contacts/{id}` | 204 | 400, 404 |

Error'lar her zaman aynı biçimde döner: `{"error":"kişi bulunamadı"}`.

## Öğrendiklerim

**`http.Handler` interface'i neden bu kadar güçlü?**
Tek bir method'u var: `ServeHTTP(w, r)`. Mux, middleware, tek bir endpoint ve tüm uygulama aynı interface'i uygular, bu yüzden birbirinin içine sarılabilir. `http.HandlerFunc` ise normal bir function'ı `Handler`'a çeviren bir type: `func(w, r)` imzalı her function `http.HandlerFunc(f)` ile handler olur. `mux.HandleFunc` bunu arka planda yapar.

**Go 1.22 routing ne getirdi?**
`ServeMux` artık pattern'de method ve wildcard kabul ediyor: `"GET /contacts/{id}"`. Değer `r.PathValue("id")` ile okunur. Aynı path'e kayıtlı olmayan bir method gelirse mux otomatik olarak 405 döner. Eskiden bunun için gorilla/mux veya chi gibi bir router gerekiyordu.

**Middleware Go'da nasıl kurulur?**
Middleware, bir handler alıp yeni bir handler döndüren function'dır: `func(http.Handler) http.Handler`. `Logging` isteği sonraki handler'a iletir, sonra method, path, status ve süreyi loglar. Status kodunu öğrenmek için `ResponseWriter`'ı `statusRecorder` ile sarar (06'daki embedding). `Recover` `defer` ve `recover` ile handler'daki panic'i yakalayıp 500 döner (08'e bağlı); sunucu çökmez. `Chain(h, Logging, Recover)` dıştan içe sırayla sarar, böylece panic olan istek de 500 olarak loglanır.

**JSON gövde nasıl güvenli decode edilir?**
`http.MaxBytesReader` gövdeyi 1 MB ile sınırlar, böylece biri sunucuya dev bir gövde gönderip belleği dolduramaz. `DisallowUnknownFields` beklenmeyen alanları reddeder. Bozuk JSON 400, geçerli JSON ama geçersiz veri (boş isim) 422 döner; `Validate` tüm hataları `errors.Join` ile tek seferde bildirir.

**Varsayılan `http.Client` neden tehlikeli?**
`http.DefaultClient`'ın timeout'u yok; cevap vermeyen bir sunucu isteği sonsuza kadar bekletir ve goroutine'ler birikir. `NewClient(timeout)` toplam süreyi sınırlar. `http.NewRequestWithContext` ise isteği context'e bağlar; context iptal edilince istek de iptal olur.

**Graceful shutdown neden gerekli?**
Sunucu aniden kapanırsa o an işlenen istekler yarıda kesilir. `signal.NotifyContext` Ctrl+C veya SIGTERM geldiğinde context'i iptal eder. `Serve` bunu görünce `srv.Shutdown` çağırır: yeni bağlantı kabulü durur, süren istekler bitirilir, sonra sunucu kapanır. Testte 100 ms süren bir istek varken shutdown başlatılıyor ve isteğin yine de cevabını aldığı doğrulanıyor.

**HTTP kodu nasıl test edilir?**
`httptest.NewRecorder` gerçek ağ olmadan bir `ResponseWriter` sağlar; handler doğrudan çağrılır ve status, header, gövde kontrol edilir. API testi table-driven: oluşturma, listeleme, güncelleme, silme ve tüm error durumları sırayla aynı handler'a gönderilir. `httptest.NewServer` gerçek bir yerel sunucu açar; istemci, timeout ve iptal testleri onunla yapılır.

## Dikkat edilecekler

- Response body her zaman kapatılmalı (`defer resp.Body.Close()`); kapatılmazsa bağlantı tekrar kullanılamaz ve leak oluşur.
- `w.WriteHeader` `w.Write`'tan önce çağrılmalı; önce gövde yazılırsa status otomatik 200 olur ve sonradan değiştirilemez. Header'lar da `WriteHeader`'dan önce ayarlanmalı.
- `http.Server`'da timeout ayarlanmazsa yavaş istemciler bağlantıları açık tutabilir; `ReadHeaderTimeout` özellikle önemli.
- Handler içinde başlatılan bir goroutine istek bittikten sonra da çalışmaya devam eder; `r.Context()` iptal edilir ama goroutine'i durdurmak kodun işidir.
- `MemoryStore` birden fazla isteğin aynı anda erişmesine karşı RWMutex ile korunuyor; her istek ayrı goroutine'de çalıştığı için bu zorunlu.
- `ListenAndServe` normal kapanışta `http.ErrServerClosed` döner; bu bir error değil, `Serve` onu `nil`'e çevirir.
- Depolama `ContactStore` interface'i arkasında; ileride Postgres'e geçmek için yalnızca yeni bir implementasyon yazmak yeterli.

## Çalıştırma

```bash
go test -v ./16-net-http
go run ./16-net-http/cmd/server            # :8080
go run ./16-net-http/cmd/server -addr :3000
```

Başka bir terminalden:

```bash
curl localhost:8080/health
curl -X POST localhost:8080/contacts -d '{"name":"Mehmet","phone":"555"}'
curl localhost:8080/contacts
curl -X PUT localhost:8080/contacts/1 -d '{"name":"Mehmet Tan","phone":"555"}'
curl -X DELETE localhost:8080/contacts/1
```

## Kaynaklar

- [pkg.go.dev: net/http](https://pkg.go.dev/net/http)
- [pkg.go.dev: net/http/httptest](https://pkg.go.dev/net/http/httptest)
- [pkg.go.dev: http.ServeMux](https://pkg.go.dev/net/http#ServeMux)
- [pkg.go.dev: http.Server.Shutdown](https://pkg.go.dev/net/http#Server.Shutdown)
- [pkg.go.dev: os/signal](https://pkg.go.dev/os/signal)
- [Blog: Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements)
- [Writing Web Applications](https://go.dev/doc/articles/wiki/)

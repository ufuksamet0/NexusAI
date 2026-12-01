# Ürün durumu

Sağlayıcı/model kaydı, gerçek chat ve SSE, yerel embedding, yönlendirme, cache ve kullanım defteri.

## Mimari

Go API, Next.js web, atomik sürümlü state snapshot. PostgreSQL/Redis isteğe bağlı eski profillerdir.

## Kabul senaryosu

Playground üzerinden gerçek yanıt alın; farklı anahtarlarla cache ayrımını ve yeniden başlatmada kullanımı kontrol edin.

## Açık doğrulamalar

Upstream SSE ve fallback için son entegrasyon testleri; MCP uzak araç adaptörlerinin ürün kapsamı doğrulaması.

CI tanımı `.github/workflows/verify.yml` içindedir; tanım eklenmesi başarılı CI çalışması anlamına gelmez.

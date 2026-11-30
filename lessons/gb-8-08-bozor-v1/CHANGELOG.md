# Oʻzgarishlar

Bu faylda bozor'ning har versiyasida nima oʻzgargani. Format: [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/),
versiya raqamlari: [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html) (MAJOR.MINOR.PATCH).

## [Unreleased]

## [1.0.0] - 2026-11-30

Birinchi barqaror versiya: bozor serverda, Caddy ortida HTTPS'da ishlaydi. HTTP API buzilsa (yoʻl,
maydon yoki status kodi oʻchsa yoki maʼnosi oʻzgarsa), bundan keyin har safar MAJOR oshiriladi (keyingisi 2.0.0).

### Qoʻshildi

- Katalog, buyurtma va qoldiq Postgres'da; buyurtma bitta transaction'da, qoldiq manfiy boʻlmaydi (GB-5.07, GB-5.08).
- Foydalanuvchilar: argon2id parollar, bekor qilinadigan session'lar, faqat oʻz buyurtmangiz (GB-6.03–GB-6.06).
- JSON log'lar va har soʻrovga `request_id` (GB-8.02); toʻxtashda ishlayotgan soʻrovlar tugaydi (GB-8.03).
- Docker image, CI, deploy: migratsiya, health check va rollback (GB-8.04–GB-8.06); zaxira va tiklash (GB-8.07).
- Login limiti Caddy ortida ham har mijozga alohida: IP ishonchli proksi (`TRUSTED_PROXY`) yozgan
  `X-Forwarded-For`ning oxirgi qiymatidan (GB-8.08).
- Caddy access log; `/health` versiyani `git describe` boʻyicha koʻrsatadi (`ok v1.0.0`) (GB-8.08).

[Unreleased]: https://github.com/<siz>/bozor/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/<siz>/bozor/releases/tag/v1.0.0

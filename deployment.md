# Deployment ke Vercel (satu project, Services)

Karyaflow dideploy sebagai **satu project Vercel** langsung dari root repo, memakai fitur **Vercel Services** (Beta). `vercel.json` di root mendefinisikan dua service dari monorepo ini:

| Service    | Root Directory | Framework | Catatan                         |
| ---------- | -------------- | --------- | ------------------------------- |
| `frontend` | `frontend/`    | `nuxtjs`  | Nuxt 4 SSR                      |
| `backend`  | `backend/`     | `go`      | Fiber, build `./cmd/api`        |

Routing publik diatur top-level `rewrites`:

- `/api/*` → service `backend` (path asli dipertahankan, jadi `/api/v1/...` tetap valid).
- Semua path lain → service `frontend`.

Karena frontend dan backend berada di **domain yang sama**, frontend cukup memanggil `/api/v1` (same-origin) sehingga tidak ada CORS lintas domain.

## Prasyarat

- Repo sudah di-push ke GitHub (branch `master`).
- Akun Vercel.
- Cluster MongoDB Atlas (wajib untuk produksi).

## Langkah deploy

1. Vercel Dashboard → **Add New… → Project** → import repository.
2. **Root Directory**: biarkan di root repo (jangan diarahkan ke `frontend`/`backend`). `vercel.json` yang menentukan service.
3. Framework Preset: biarkan **Other/auto**. Konfigurasi dibaca dari `vercel.json`.
4. Isi **Environment Variables** (Production + Preview):
   - `NUXT_PUBLIC_API_BASE` = `/api/v1`
   - `JWT_SECRET` = hasil `openssl rand -base64 32`
   - `MONGODB_URI` = `mongodb+srv://user:pass@cluster.mongodb.net/?retryWrites=true&w=majority`
   - `MONGODB_DATABASE` = `karyaflow`
   - `CORS_ORIGIN` = `https://<domain-project>.vercel.app`
5. **Deploy**. Vercel build kedua service secara terpisah.
6. Verifikasi:
   - Backend: `https://<domain>/api/v1/health`
   - Frontend: `https://<domain>/`

## Ringkasan Environment Variables

| Variable               | Nilai contoh                                   |
| ---------------------- | ---------------------------------------------- |
| `NUXT_PUBLIC_API_BASE` | `/api/v1`                                      |
| `JWT_SECRET`           | hasil `openssl rand -base64 32`                |
| `MONGODB_URI`          | `mongodb+srv://...`                            |
| `MONGODB_DATABASE`     | `karyaflow`                                    |
| `CORS_ORIGIN`          | `https://karyaflow.vercel.app`                 |

> Vercel mengisi `PORT` otomatis untuk backend; `app/main.go` sudah membacanya.

## Catatan produksi

- `MONGODB_URI` wajib di-set. Tanpa itu backend memakai in-memory store yang hilang setiap instance baru/cold start.
- `JWT_SECRET` harus persisten, jika tidak semua token jadi invalid setelah restart.
- `NUXT_PUBLIC_API_BASE` bersifat opsional: build production otomatis memakai `/api/v1`. Jika diisi, **jangan** diakhiri `/`; cukup `/api/v1`.
- Services masih **Beta**. Bila ada kendala, alternatifnya memecah jadi dua project Vercel (Root Directory `frontend` dan `backend`) — lihat riwayat perubahan.

## Troubleshooting

- **Build Go: `go.mod requires go 1.26`** — pastikan versi di `backend/go.mod` didukung runtime Vercel; turunkan bila perlu.
- **`No Go entrypoint found`** — preset Go Vercel hanya mengenali `main.go`, `cmd/api/main.go`, atau `cmd/server/main.go`. Entrypoint resmi ada di `backend/cmd/api/main.go` (memanggil `app/bootstrap`), jangan dihapus/dipindah.
- **Service tidak bisa diakses publik** — pastikan `rewrites` top-level ada dan `destination` memakai `{ "service": "..." }`.
- **API 404** — cek `NUXT_PUBLIC_API_BASE=/api/v1` dan akses `https://<domain>/api/v1/health`.
- **Frontend install gagal** — biarkan Install Command default; Vercel memakai `bun.lock` di root workspace.
- **CORS error** — pada deployment satu domain biasanya tidak terjadi; jika muncul, tambahkan origin ke `CORS_ORIGIN` backend lalu redeploy.

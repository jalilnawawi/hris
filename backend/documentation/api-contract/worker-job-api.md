# Worker Job API Documentation

## Ketentuan Umum
- Semua endpoint wajib header `Authorization: Bearer <jwt_token>`.
- Tiap endpoint mencantumkan permission yang dibutuhkan. Middleware cek permission, bukan nama role (RULES #8).
- Nama field pakai camelCase. Kolom `DATE` dikirim sebagai `yyyy-mm-dd`. Waktu pakai format ISO 8601 dengan offset (RULES #9).
- `id` worker job dan worker job log bertipe string UUID.
- `worker_jobs` adalah antrean job background berbasis tabel. Saat ini satu-satunya job adalah `notification.email` (lihat [Job](#job)).
- Tidak ada endpoint create dan delete. Job di-insert oleh service modul pemicu, dalam transaksi yang sama dengan aksi pemicu. Jika transaksi rollback, job ikut batal.
- Endpoint di sini untuk admin: memantau job dan menjalankan ulang job yang gagal.
- Perubahan status oleh worker **tidak** ditulis ke `audit_logs`. Jejak eksekusi worker ada di `worker_job_logs`. Retry lewat API diaudit (RULES #5).

### Error Umum
Berlaku untuk semua endpoint, tidak diulang per endpoint.
```json
{
  "status": 401,
  "message": "Token tidak valid atau sudah kedaluwarsa"
}
```
```json
{
  "status": 403,
  "message": "Tidak punya akses"
}
```
```json
{
  "status": 500,
  "message": "Terjadi kesalahan pada server"
}
```

### Object
WorkerJob:
```json
{
  "id": "uuid",
  "jobName": "string",
  "status": "pending | running | done | failed",
  "payload": "object | null",
  "result": "object | null",
  "logs": [
    {
      "id": "uuid",
      "logMessage": "string",
      "createdAt": "string"
    }
  ],
  "createdAt": "string",
  "updatedAt": "string"
}
```
- `payload` dan `result` dikirim apa adanya dari kolom `JSONB`. Isinya per `jobName`, lihat [Job](#job).
- `logs`: isi `worker_job_logs` milik job ini, diurutkan berdasarkan `createdAt` naik (kronologis). Tanpa paginasi, jumlah log per job kecil.

WorkerJobSummary (item list, tanpa `payload`, `result`, dan `logs` agar payload list tetap kecil):
```json
{
  "id": "uuid",
  "jobName": "string",
  "status": "pending | running | done | failed",
  "createdAt": "string",
  "updatedAt": "string"
}
```

---
## Job
| `job_name` | Pemicu | `payload` | `result` saat `done` | `result` saat `failed` |
|------------|--------|-----------|----------------------|------------------------|
| `notification.email` | Insert notification (lihat [Notification API - Trigger](notification-api.md#trigger)) | `{ "notificationId": "uuid" }` | `{ "messageId": "string" }` (ID pesan Gmail) | `{ "error": "string" }` |

`notification.email`:
- Worker membaca notification berdasarkan `notificationId`, lalu mengirim `message` ke `users.email` milik `notifications.user_id` lewat Gmail.
- Notification tidak ditemukan, atau Gmail mengembalikan error, membuat job `failed`.
- Gagal kirim email tidak memengaruhi notification in-app.

---
## Siklus Worker
Worker berjalan di proses terpisah dari API. Semua query ditulis sebagai raw SQL di repository (RULES #3).

Status:

| Dari | Ke | Oleh |
|------|----|------|
| - | `pending` | Service pemicu (insert) |
| `pending` | `running` | Worker, saat klaim job |
| `running` | `done` | Worker, job sukses |
| `running` | `failed` | Worker, job error atau timeout |
| `failed` | `pending` | Admin, lewat [Retry Worker Job](#retry-worker-job-patch-apiworker-jobsidretry) |

1. **Klaim job.** Worker polling tiap 5 detik. `SKIP LOCKED` membuat beberapa worker aman jalan paralel tanpa mengambil job yang sama. Query memakai index `idx_worker_jobs_status_created_at`.
   ```sql
   UPDATE worker_jobs
   SET status = 'running', updated_at = now()
   WHERE id = (
     SELECT id FROM worker_jobs
     WHERE status = 'pending'
     ORDER BY created_at
     LIMIT 1
     FOR UPDATE SKIP LOCKED
   )
   RETURNING id, job_name, payload
   ```
2. **Eksekusi.** Worker insert `worker_job_logs` di tiap langkah penting, mis. `Mengirim email ke user@mail.com`.
3. **Selesai.** Update status dan `result` dalam transaksi yang sama dengan insert log terakhir.
   ```sql
   UPDATE worker_jobs
   SET status = $2, result = $3, updated_at = now()
   WHERE id = $1 AND status = 'running'
   ```
4. **Timeout.** Job yang `running` lebih dari 15 menit dianggap macet (worker mati di tengah eksekusi). Tiap siklus polling, worker mengubahnya ke `failed` dengan `result = { "error": "timeout" }` dan log `Timeout: job running lebih dari 15 menit`.
   ```sql
   UPDATE worker_jobs
   SET status = 'failed', result = '{"error":"timeout"}', updated_at = now()
   WHERE status = 'running' AND updated_at < now() - interval '15 minutes'
   RETURNING id
   ```
   Catatan: job timeout bisa saja sudah sempat mengirim email. Retry job tersebut berisiko mengirim email dobel.

Tidak ada retry otomatis. Job `failed` tetap `failed` sampai admin melakukan retry.

---
## Worker Jobs

### List Worker Jobs: `GET /api/worker-jobs`
Permission: `workerJob.read`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `status`: opsional, salah satu dari `pending`, `running`, `done`, `failed`.
- `jobName`: opsional, exact match.
- `dateFrom`: opsional, format `yyyy-mm-dd`, inklusif, dibandingkan dengan `createdAt`.
- `dateTo`: opsional, format `yyyy-mm-dd`, inklusif, tidak boleh kurang dari `dateFrom`.

Diurutkan berdasarkan `createdAt` turun (terbaru dulu).

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data worker job",
  "data": [
    {
      "id": "uuid",
      "jobName": "notification.email",
      "status": "failed",
      "createdAt": "2026-11-19T10:00:00+07:00",
      "updatedAt": "2026-11-19T10:00:07+07:00"
    }
  ],
  "page": 1,
  "perPage": 10,
  "lastPage": 20,
  "totalData": 195
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "status": "nilai tidak valid",
    "dateFrom": "format harus yyyy-mm-dd",
    "dateTo": "format harus yyyy-mm-dd | tidak boleh kurang dari dateFrom"
  }
}
```

### Get Worker Job: `GET /api/worker-jobs/{id}`
Permission: `workerJob.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data worker job",
  "data": {
    "id": "uuid",
    "jobName": "notification.email",
    "status": "failed",
    "payload": {
      "notificationId": "uuid"
    },
    "result": {
      "error": "gmail: 535 authentication failed"
    },
    "logs": [
      {
        "id": "uuid",
        "logMessage": "Mengirim email ke user@mail.com",
        "createdAt": "2026-11-19T10:00:05+07:00"
      },
      {
        "id": "uuid",
        "logMessage": "Gagal: gmail: 535 authentication failed",
        "createdAt": "2026-11-19T10:00:07+07:00"
      }
    ],
    "createdAt": "2026-11-19T10:00:00+07:00",
    "updatedAt": "2026-11-19T10:00:07+07:00"
  }
}
```
```json
{
  "status": 404,
  "message": "Worker job tidak ditemukan"
}
```

### Retry Worker Job: `PATCH /api/worker-jobs/{id}/retry`
Permission: `workerJob.update`

Tanpa request body. Mengembalikan job `failed` ke `pending` agar diambil ulang worker. `payload` tetap, `result` dikosongkan. Log lama tidak dihapus.

Dalam satu transaksi:
```sql
UPDATE worker_jobs
SET status = 'pending', result = NULL, updated_at = now()
WHERE id = $1 AND status = 'failed'
```
- Jika 0 baris ter-update: 404 bila job tidak ada, 409 bila status bukan `failed`.
- Insert `worker_job_logs`: `Retry manual oleh <username>`.
- Insert `audit_logs`: `action = update`, `table_name = worker_jobs`, `old_data` dan `new_data` berisi snapshot baris.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data worker job",
  "data": {
    "id": "uuid",
    "jobName": "notification.email",
    "status": "pending",
    "payload": {
      "notificationId": "uuid"
    },
    "result": null,
    "logs": [
      {
        "id": "uuid",
        "logMessage": "Mengirim email ke user@mail.com",
        "createdAt": "2026-11-19T10:00:05+07:00"
      },
      {
        "id": "uuid",
        "logMessage": "Gagal: gmail: 535 authentication failed",
        "createdAt": "2026-11-19T10:00:07+07:00"
      },
      {
        "id": "uuid",
        "logMessage": "Retry manual oleh admin",
        "createdAt": "2026-11-19T11:00:00+07:00"
      }
    ],
    "createdAt": "2026-11-19T10:00:00+07:00",
    "updatedAt": "2026-11-19T11:00:00+07:00"
  }
}
```
```json
{
  "status": 404,
  "message": "Worker job tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Hanya worker job berstatus failed yang bisa di-retry"
}
```

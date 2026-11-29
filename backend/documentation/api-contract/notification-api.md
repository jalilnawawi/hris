# Notification API Documentation

## Ketentuan Umum
- Semua endpoint wajib header `Authorization: Bearer <jwt_token>`.
- Tiap endpoint mencantumkan permission yang dibutuhkan. Middleware cek permission, bukan nama role (RULES #8).
- Nama field pakai camelCase. Waktu pakai format ISO 8601 dengan offset (RULES #9).
- `id` notification bertipe string UUID. `id` notification type bertipe number (`SERIAL`).
- Notification terikat ke user (`notifications.user_id`), bukan employee. Semua endpoint `/me` memakai user di JWT, jadi user tanpa `employee_id` tetap bisa akses.
- Tidak ada endpoint create notification. Notification dibuat sistem sebagai efek samping aksi lain (lihat [Trigger](#trigger)).
- Tidak ada endpoint delete notification dan tidak ada CRUD notification type. Notification type di-seed lewat migrasi karena dipakai langsung oleh kode trigger.
- Mark as read ditulis ke `audit_logs` dalam transaksi yang sama (RULES #5). Insert notification tidak diaudit terpisah, karena aksi pemicunya sudah diaudit di transaksi yang sama.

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
Notification:
```json
{
  "id": "uuid",
  "notificationType": { "id": 1, "name": "string" },
  "message": "string",
  "isRead": false,
  "createdAt": "string",
  "updatedAt": "string"
}
```
- `notificationType`: hasil JOIN ke `notification_types`. `null` jika `notification_type_id` kosong.
- `message`: teks final yang dibuat server saat trigger, siap ditampilkan.
- `user_id` tidak dikirim karena selalu milik user di JWT.

NotificationType:
```json
{
  "id": 1,
  "name": "string",
  "description": "string | null",
  "createdAt": "string",
  "updatedAt": "string"
}
```

---
## Trigger
Notification di-insert di service modul pemicu, dalam transaksi yang sama dengan aksi pemicu. Jika transaksi rollback, notification ikut batal.

Penerima ditentukan dari user yang terhubung ke employee (`users.employee_id`). Jika employee penerima tidak punya user, atau user `is_active = false`, notification tidak dibuat.

| `notification_types.name` | Pemicu | Penerima |
|---------------------------|--------|----------|
| `leave_request_submitted` | `POST /api/leave-requests`, `POST /api/leave-requests/me` | Reporting manager employee pemilik request |
| `leave_request_approved` | `PATCH /api/leave-requests/{id}/approval` dengan `status = approved` | Employee pemilik request |
| `leave_request_rejected` | `PATCH /api/leave-requests/{id}/approval` dengan `status = rejected` | Employee pemilik request |
| `kpi_evaluation_submitted` | `POST /api/kpi-evaluations` | Reporting manager employee yang dievaluasi |
| `kpi_evaluation_approved` | `PATCH /api/kpi-evaluations/{id}/approval` dengan `status = approved` | Employee yang dievaluasi |
| `kpi_evaluation_rejected` | `PATCH /api/kpi-evaluations/{id}/approval` dengan `status = rejected` | Employee yang dievaluasi |
| `payroll_paid` | `PATCH /api/payrolls/{id}/status` dengan `status = paid` | Employee pemilik payroll |

Email (Gmail):
- Selain insert ke `notifications`, service yang sama insert job `notification.email` ke `worker_jobs` dalam transaksi yang sama.
- Payload job: `{ "notificationId": "uuid" }`. Worker membaca notification dan mengirim email ke `users.email` milik penerima.
- Gagal kirim email tidak memengaruhi notification in-app. Status gagal dicatat di `worker_jobs` dan `worker_job_logs`.

---
## Notification Types

### List Notification Types: `GET /api/notification-types`
Permission: `notification.self`

Dipakai frontend untuk opsi filter. Tanpa paginasi, jumlah type kecil. Diurutkan berdasarkan `name` naik.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data notification type",
  "data": [
    {
      "id": 1,
      "name": "leave_request_approved",
      "description": "Pengajuan cuti disetujui",
      "createdAt": "2026-11-19T10:00:00+07:00",
      "updatedAt": "2026-11-19T10:00:00+07:00"
    }
  ]
}
```

---
## My Notifications

### My Notifications: `GET /api/notifications/me`
Permission: `notification.self`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `isRead`: opsional, `true` atau `false`. Kosong = semua.
- `notificationTypeId`: opsional.

Diurutkan berdasarkan `createdAt` turun (terbaru dulu).

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data notification",
  "data": [
    {
      "id": "uuid",
      "notificationType": { "id": 1, "name": "leave_request_approved" },
      "message": "Pengajuan cuti 2026-12-01 s.d. 2026-12-03 disetujui",
      "isRead": false,
      "createdAt": "2026-11-19T10:00:00+07:00",
      "updatedAt": "2026-11-19T10:00:00+07:00"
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
    "isRead": "harus true atau false",
    "notificationTypeId": "harus integer"
  }
}
```

### My Unread Count: `GET /api/notifications/me/unread-count`
Permission: `notification.self`

Dipakai badge lonceng. Query memakai index `idx_notifications_user_id_is_read`.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data notification",
  "data": {
    "unreadCount": 3
  }
}
```

### Mark as Read: `PATCH /api/notifications/me/{id}/read`
Permission: `notification.self`

Tanpa request body.
- Notification milik user lain diperlakukan sebagai tidak ada (404), agar keberadaan data tidak bocor.
- Idempoten. Notification yang sudah `isRead = true` tetap dibalas 200 tanpa `UPDATE` dan tanpa audit.

```sql
UPDATE notifications
SET is_read = TRUE, updated_at = now()
WHERE id = $1 AND user_id = $2 AND is_read = FALSE
```

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data notification",
  "data": {
    "id": "uuid",
    "notificationType": { "id": 1, "name": "leave_request_approved" },
    "message": "string",
    "isRead": true,
    "createdAt": "2026-11-19T10:00:00+07:00",
    "updatedAt": "2026-11-19T10:05:00+07:00"
  }
}
```
```json
{
  "status": 404,
  "message": "Notification tidak ditemukan"
}
```

### Mark All as Read: `PATCH /api/notifications/me/read-all`
Permission: `notification.self`

Tanpa request body. Menandai semua notification belum dibaca milik user di JWT.

```sql
UPDATE notifications
SET is_read = TRUE, updated_at = now()
WHERE user_id = $1 AND is_read = FALSE
```

Audit: satu baris `audit_logs` per request, `record_id = null`, `new_data = { "updatedCount": n }`. Jika `updatedCount = 0`, tidak ada audit.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data notification",
  "data": {
    "updatedCount": 3
  }
}
```

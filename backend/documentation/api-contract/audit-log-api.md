# Audit Log API Documentation

## Ketentuan Umum
- Semua endpoint wajib header `Authorization: Bearer <jwt_token>`.
- Tiap endpoint mencantumkan permission yang dibutuhkan. Middleware cek permission, bukan nama role (RULES #8).
- Nama field pakai camelCase. Kolom `DATE` dikirim sebagai `yyyy-mm-dd`. Waktu pakai format ISO 8601 dengan offset (RULES #9).
- `id` audit log bertipe string UUID. `recordId` bertipe string agar muat ID UUID maupun SERIAL (RULES #5).
- Audit log bersifat **read-only** dan append-only. Tidak ada endpoint create, update, atau delete. Baris ditulis oleh `pkg/audit` di service modul lain, dalam transaksi yang sama dengan aksinya (RULES #5).
- Membaca audit log (GET) tidak diaudit (RULES #5).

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
AuditLog:
```json
{
  "id": "uuid",
  "user": {
    "id": "uuid",
    "username": "string"
  },
  "action": "string",
  "tableName": "string",
  "recordId": "string | null",
  "oldData": "object | null",
  "newData": "object | null",
  "createdAt": "string"
}
```
- `user`: hasil JOIN ke `users`. `null` jika `user_id` kosong (aksi sistem/worker, atau login gagal tanpa user yang cocok).
- `oldData`: kondisi baris sebelum aksi. `null` untuk create, login, dan logout.
- `newData`: kondisi baris setelah aksi. `null` untuk delete.
- `oldData` dan `newData` dikirim apa adanya dari kolom `JSONB`, key mengikuti nama kolom DB (snake_case).

AuditLogSummary (item list, tanpa `oldData` dan `newData` agar payload list tetap kecil):
```json
{
  "id": "uuid",
  "user": {
    "id": "uuid",
    "username": "string"
  },
  "action": "string",
  "tableName": "string",
  "recordId": "string | null",
  "createdAt": "string"
}
```

---
## Penulisan Audit
Aturan untuk `pkg/audit`, agar data yang dibaca endpoint di bawah konsisten.

| Kolom | Isi |
|-------|-----|
| `user_id` | User di JWT. `NULL` untuk aksi tanpa user (worker, login gagal). |
| `action` | Salah satu nilai di tabel action di bawah. |
| `table_name` | Nama tabel yang berubah, mis. `holidays`, `leave_requests`. Untuk login/logout/password: `users`. |
| `record_id` | Primary key baris yang berubah, sebagai string. `NULL` untuk aksi massal (mis. mark all notification as read). |
| `old_data` | Snapshot baris sebelum aksi. |
| `new_data` | Snapshot baris setelah aksi, atau ringkasan aksi massal (mis. `{ "updatedCount": 3 }`). |

Nilai `action`:

| `action` | Dipakai untuk |
|----------|---------------|
| `create` | Insert data |
| `update` | Ubah data, termasuk approval dan ubah status |
| `delete` | Hapus data |
| `login` | Login sukses |
| `login_failed` | Login gagal |
| `logout` | Logout |
| `activate` | Aktivasi akun |
| `reset_password` | Reset password lewat token |
| `change_password` | Ganti password oleh user sendiri |

Data sensitif:
- `old_data` dan `new_data` **tidak boleh** berisi `users.password` atau `user_tokens.token_hash`. Key tersebut dibuang sebelum insert.
- Untuk `reset_password` dan `change_password`, `old_data` dan `new_data` bernilai `NULL`.

---
## Audit Logs

### List Audit Logs: `GET /api/audit-logs`
Permission: `auditLog.read`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `userId`: opsional, UUID.
- `action`: opsional, salah satu nilai di tabel action.
- `tableName`: opsional, nama tabel, exact match.
- `recordId`: opsional, exact match. Dipakai bersama `tableName` untuk melihat riwayat satu baris.
- `dateFrom`: opsional, format `yyyy-mm-dd`, inklusif, dibandingkan dengan `createdAt`.
- `dateTo`: opsional, format `yyyy-mm-dd`, inklusif, tidak boleh kurang dari `dateFrom`.

Diurutkan berdasarkan `createdAt` turun (terbaru dulu). Query memakai index `idx_audit_logs_created_at`, `idx_audit_logs_table_name_record_id`, dan `idx_audit_logs_user_id`.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data audit log",
  "data": [
    {
      "id": "uuid",
      "user": {
        "id": "uuid",
        "username": "admin"
      },
      "action": "update",
      "tableName": "holidays",
      "recordId": "12",
      "createdAt": "2026-11-19T10:00:00+07:00"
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
    "userId": "format UUID tidak valid",
    "action": "nilai tidak valid",
    "dateFrom": "format harus yyyy-mm-dd",
    "dateTo": "format harus yyyy-mm-dd | tidak boleh kurang dari dateFrom"
  }
}
```

### Get Audit Log: `GET /api/audit-logs/{id}`
Permission: `auditLog.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data audit log",
  "data": {
    "id": "uuid",
    "user": {
      "id": "uuid",
      "username": "admin"
    },
    "action": "update",
    "tableName": "holidays",
    "recordId": "12",
    "oldData": {
      "id": 12,
      "name": "Tahun Baru",
      "date": "2027-01-01"
    },
    "newData": {
      "id": 12,
      "name": "Tahun Baru Masehi",
      "date": "2027-01-01"
    },
    "createdAt": "2026-11-19T10:00:00+07:00"
  }
}
```
```json
{
  "status": 404,
  "message": "Audit log tidak ditemukan"
}
```

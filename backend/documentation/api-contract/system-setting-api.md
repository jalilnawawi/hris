# System Setting API Documentation

## Ketentuan Umum
- Semua endpoint wajib header `Authorization: Bearer <jwt_token>`.
- Tiap endpoint mencantumkan permission yang dibutuhkan. Middleware cek permission, bukan nama role (RULES #8).
- Nama field pakai camelCase. Waktu pakai format ISO 8601 dengan offset (RULES #9).
- `id` system setting bertipe number (`SERIAL`). Endpoint memakai `key` sebagai identitas, bukan `id`, karena kode membaca setting berdasarkan `key`.
- `system_settings` adalah penyimpanan key-value untuk nilai yang boleh diubah admin tanpa deploy ulang. Rahasia (API key, password, kredensial) tetap di `.env`, **tidak** di tabel ini.
- Tidak ada endpoint create dan delete. Key dibaca oleh kode, jadi key ditambah dan dihapus lewat migrasi (RULES #2) bersama kode yang memakainya. Admin hanya mengubah `value`.
- Update ditulis ke `audit_logs` dalam transaksi yang sama (RULES #5). `record_id` berisi `id` setting sebagai string.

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
SystemSetting:
```json
{
  "id": 1,
  "key": "string",
  "value": "string | null",
  "description": "string | null",
  "createdAt": "string",
  "updatedAt": "string"
}
```
- `value` selalu dikirim sebagai string (kolom `TEXT`). Service yang membaca setting bertanggung jawab parsing ke tipe aslinya (angka, boolean, dll).

---
## Key
Format `key`: `<modul>.<nama>` dalam snake_case, mis. `attendance.late_tolerance_minutes`.

| `key` | Tipe `value` | Validasi | Dipakai oleh |
|-------|--------------|----------|--------------|

Belum ada key. Tambah baris di tabel ini, beserta migrasi seed-nya, saat fitur pertama membaca setting. Validasi `value` di endpoint Update mengikuti kolom "Validasi" di tabel ini.

---
## System Settings

### List System Settings: `GET /api/system-settings`
Permission: `systemSetting.read`

Tanpa paginasi, jumlah setting kecil. Diurutkan berdasarkan `key` naik.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data system setting",
  "data": [
    {
      "id": 1,
      "key": "attendance.late_tolerance_minutes",
      "value": "15",
      "description": "Toleransi keterlambatan check-in dalam menit",
      "createdAt": "2026-11-19T10:00:00+07:00",
      "updatedAt": "2026-11-19T10:00:00+07:00"
    }
  ]
}
```

### Get System Setting: `GET /api/system-settings/{key}`
Permission: `systemSetting.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data system setting",
  "data": {
    "id": 1,
    "key": "attendance.late_tolerance_minutes",
    "value": "15",
    "description": "Toleransi keterlambatan check-in dalam menit",
    "createdAt": "2026-11-19T10:00:00+07:00",
    "updatedAt": "2026-11-19T10:00:00+07:00"
  }
}
```
```json
{
  "status": 404,
  "message": "System setting tidak ditemukan"
}
```

### Update System Setting: `PUT /api/system-settings/{key}`
Permission: `systemSetting.update`

Request Body:
```json
{
  "value": "string | null"
}
```
- `value`: wajib ada di body, boleh `null`. Harus string atau `null`. Validasi lanjutan per key mengikuti tabel [Key](#key).
- `key` dan `description` tidak bisa diubah lewat API. Keduanya milik migrasi.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data system setting",
  "data": {
    "id": 1,
    "key": "attendance.late_tolerance_minutes",
    "value": "10",
    "description": "Toleransi keterlambatan check-in dalam menit",
    "createdAt": "2026-11-19T10:00:00+07:00",
    "updatedAt": "2026-11-30T09:00:00+07:00"
  }
}
```
```json
{
  "status": 404,
  "message": "System setting tidak ditemukan"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "value": "wajib ada | harus string atau null | tidak sesuai aturan key"
  }
}
```

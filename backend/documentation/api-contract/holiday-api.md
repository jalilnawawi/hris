# Holiday API Documentation

## Ketentuan Umum
- Semua endpoint wajib header `Authorization: Bearer <jwt_token>`.
- Tiap endpoint mencantumkan permission yang dibutuhkan. Middleware cek permission, bukan nama role (RULES #8).
- Nama field pakai camelCase. Kolom `DATE` dikirim sebagai `yyyy-mm-dd`. Waktu pakai format ISO 8601 dengan offset (RULES #9).
- `id` holiday bertipe number (`SERIAL`).
- Semua aksi create, update, dan delete ditulis ke `audit_logs` dalam transaksi yang sama (RULES #5).
- Perubahan holiday tidak menghitung ulang leave request yang sudah `approved`. Jumlah hari cuti dan potongan saldo dihitung sekali saat approve.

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
Holiday:
```json
{
  "id": 1,
  "name": "string",
  "date": "2000-01-31",
  "createdAt": "string",
  "updatedAt": "string",
  "createdBy": "uuid | null",
  "updatedBy": "uuid | null"
}
```

---
## Holidays

### Create Holiday: `POST /api/holidays`
Permission: `holiday.create`

Request Body:
```json
{
  "name": "string",
  "date": "2000-01-31"
}
```
- `name`: wajib, maks 100 karakter. Boleh sama antar tanggal (mis. "Tahun Baru Masehi" tiap tahun, "Cuti Bersama Idul Fitri" beberapa hari).
- `date`: wajib, format `yyyy-mm-dd`, tanggal valid (mis. `2026-02-30` ditolak), unik.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data holiday",
  "data": {
    "id": 1,
    "name": "string",
    "date": "2000-01-31",
    "createdAt": "2026-11-19T10:00:00+07:00",
    "updatedAt": "2026-11-19T10:00:00+07:00",
    "createdBy": "uuid | null",
    "updatedBy": "uuid | null"
  }
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "name": "wajib diisi | maksimal 100 karakter",
    "date": "wajib diisi | format yyyy-mm-dd | tanggal tidak valid | sudah dipakai"
  }
}
```

### List Holidays: `GET /api/holidays`
Permission: `holiday.read`

Query Params:
- `year`: opsional, angka 4 digit, default tahun berjalan.

Tanpa paginasi, jumlah holiday per tahun kecil. Diurutkan berdasarkan `date` naik.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data holiday",
  "data": [
    {
      "id": 1,
      "name": "string",
      "date": "2000-01-31",
      "createdAt": "2026-11-19T10:00:00+07:00",
      "updatedAt": "2026-11-19T10:00:00+07:00",
      "createdBy": "uuid | null",
      "updatedBy": "uuid | null"
    }
  ]
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "year": "format yyyy"
  }
}
```

### Get Holiday: `GET /api/holidays/{id}`
Permission: `holiday.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data holiday",
  "data": {
    "id": 1,
    "name": "string",
    "date": "2000-01-31",
    "createdAt": "2026-11-19T10:00:00+07:00",
    "updatedAt": "2026-11-19T10:00:00+07:00",
    "createdBy": "uuid | null",
    "updatedBy": "uuid | null"
  }
}
```
```json
{
  "status": 404,
  "message": "Holiday tidak ditemukan"
}
```

### Update Holiday: `PUT /api/holidays/{id}`
Permission: `holiday.update`

Request Body:
```json
{
  "name": "string",
  "date": "2000-01-31"
}
```
Aturan validasi sama dengan Create. Cek unik `date` mengecualikan `id` sendiri.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data holiday",
  "data": {
    "id": 1,
    "name": "string",
    "date": "2000-01-31",
    "createdAt": "2026-11-19T10:00:00+07:00",
    "updatedAt": "2026-11-19T10:00:00+07:00",
    "createdBy": "uuid | null",
    "updatedBy": "uuid | null"
  }
}
```
```json
{
  "status": 404,
  "message": "Holiday tidak ditemukan"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "name": "wajib diisi | maksimal 100 karakter",
    "date": "wajib diisi | format yyyy-mm-dd | tanggal tidak valid | sudah dipakai"
  }
}
```

### Delete Holiday: `DELETE /api/holidays/{id}`
Permission: `holiday.delete`

Response:
```json
{
  "status": 200,
  "message": "Sukses menghapus data holiday"
}
```
```json
{
  "status": 404,
  "message": "Holiday tidak ditemukan"
}
```

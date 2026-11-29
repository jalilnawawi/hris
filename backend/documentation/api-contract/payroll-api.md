# Payroll API Documentation

## Ketentuan Umum
- Semua endpoint wajib header `Authorization: Bearer <jwt_token>`.
- Tiap endpoint mencantumkan permission yang dibutuhkan. Middleware cek permission, bukan nama role (RULES #8).
- Nama field pakai camelCase. Kolom `DATE` dikirim sebagai `yyyy-mm-dd`. Waktu pakai format ISO 8601 dengan offset (RULES #9).
- `id` payroll component bertipe number (`SERIAL`). `id` payroll dan payroll item bertipe string UUID. `employeeId` bertipe string UUID.
- Request hanya mengirim id relasi (`employeeId`, `payrollId`, `componentId`). Response mengirim relasi sebagai object hasil JOIN.
- Nilai uang (`NUMERIC(15, 2)`) dikirim sebagai string desimal, mis. `"5000000.00"`, agar presisi tidak hilang di float. Validasi: angka >= 0, maks 13 digit sebelum titik, maks 2 digit desimal.
- Semua aksi create, update, dan delete ditulis ke `audit_logs` dalam transaksi yang sama (RULES #5). Perubahan status payroll ikut diaudit.

### Status Payroll
- `draft`: status awal. Payroll dan payroll item boleh diubah dan dihapus.
- `approved`: terkunci. Payroll dan payroll item tidak boleh diubah atau dihapus.
- `paid`: final. Tidak bisa berubah lagi.
- Transisi hanya lewat `PATCH /api/payrolls/{id}/status`: `draft` ke `approved`, `approved` ke `draft` (batal approve), `approved` ke `paid`.

### Total Payroll
`allowances`, `deductions`, dan `takeHomePay` dihitung server, tidak dikirim client.
- `allowances` = jumlah `amount` payroll item dengan component `type = allowance`.
- `deductions` = jumlah `amount` payroll item dengan component `type = deduction`.
- `takeHomePay` = `basicSalary` + `allowances` - `deductions`.
- Total dihitung ulang dalam transaksi yang sama setiap kali `basicSalary` berubah atau payroll item dibuat, diubah, atau dihapus. Baris payroll dikunci (`SELECT ... FOR UPDATE`) selama transaksi itu.
- Perubahan yang membuat `takeHomePay` negatif ditolak dengan 422.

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
PayrollComponent:
```json
{
  "id": 1,
  "name": "string",
  "type": "allowance | deduction",
  "description": "string | null",
  "createdAt": "string",
  "updatedAt": "string",
  "createdBy": "string | null",
  "updatedBy": "string | null"
}
```

Payroll:
```json
{
  "id": "uuid",
  "employee": {
    "id": "uuid",
    "fullName": "string"
  },
  "salaryDate": "2026-11-30",
  "basicSalary": "5000000.00",
  "allowances": "0.00",
  "deductions": "0.00",
  "takeHomePay": "5000000.00",
  "status": "draft | approved | paid",
  "approver": {
    "id": "uuid",
    "username": "string"
  },
  "createdAt": "string",
  "updatedAt": "string",
  "createdBy": "string | null",
  "updatedBy": "string | null"
}
```
- `approver` bernilai `null` selama `draft`. Diisi user yang approve (`approved_by` mengacu ke `users.id`).

PayrollItem:
```json
{
  "id": "uuid",
  "payrollId": "uuid",
  "component": {
    "id": 1,
    "name": "string",
    "type": "allowance | deduction"
  },
  "amount": "500000.00",
  "createdAt": "string",
  "updatedAt": "string"
}
```

---
## Payroll Components

### Create Payroll Component: `POST /api/payroll-components`
Permission: `payrollComponent.create`

Request Body:
```json
{
  "name": "string",
  "type": "allowance | deduction",
  "description": "string"
}
```
- `name`: wajib, maks 100 karakter, unik.
- `type`: wajib, salah satu dari `allowance`, `deduction`.
- `description`: opsional, maks 255 karakter.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data payroll component",
  "data": { "...": "PayrollComponent" }
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "name": "wajib diisi | maksimal 100 karakter | sudah digunakan",
    "type": "wajib diisi | harus salah satu dari allowance, deduction",
    "description": "maksimal 255 karakter"
  }
}
```

### List Payroll Component: `GET /api/payroll-components`
Permission: `payrollComponent.read`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `type`: opsional, `allowance` atau `deduction`.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data payroll component",
  "data": [{ "...": "PayrollComponent" }],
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
    "page": "harus integer positif",
    "perPage": "harus integer positif | maksimal 100",
    "type": "harus salah satu dari allowance, deduction"
  }
}
```

### Get Payroll Component by ID: `GET /api/payroll-components/{id}`
Permission: `payrollComponent.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data payroll component",
  "data": { "...": "PayrollComponent" }
}
```
```json
{
  "status": 404,
  "message": "Data payroll component tidak ditemukan"
}
```

### Update Payroll Component: `PATCH /api/payroll-components/{id}`
Permission: `payrollComponent.update`

Request Body (semua opsional, field yang tidak dikirim tidak berubah):
```json
{
  "name": "string",
  "type": "allowance | deduction",
  "description": "string"
}
```
- `name`: maks 100 karakter, unik (tidak termasuk dirinya sendiri).
- `type`: salah satu dari `allowance`, `deduction`. Tidak boleh diubah jika component sudah dipakai di `payroll_items`, karena total payroll lama akan tidak cocok.
- `description`: maks 255 karakter.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data payroll component",
  "data": { "...": "PayrollComponent" }
}
```
```json
{
  "status": 404,
  "message": "Data payroll component tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Type payroll component tidak bisa diubah karena sudah dipakai di payroll item"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "name": "maksimal 100 karakter | sudah digunakan",
    "type": "harus salah satu dari allowance, deduction",
    "description": "maksimal 255 karakter"
  }
}
```

### Delete Payroll Component: `DELETE /api/payroll-components/{id}`
Permission: `payrollComponent.delete`

Ditolak jika component masih dirujuk `payroll_items`.

Response:
```json
{
  "status": 200,
  "message": "Sukses menghapus data payroll component"
}
```
```json
{
  "status": 404,
  "message": "Data payroll component tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Payroll component masih dipakai di payroll item"
}
```

---
## Payrolls

### Create Payroll: `POST /api/payrolls`
Permission: `payroll.create`

Request Body:
```json
{
  "employeeId": "uuid",
  "salaryDate": "2026-11-30",
  "basicSalary": "5000000.00"
}
```
- `employeeId`: wajib, UUID, harus ada di tabel `employees`.
- `salaryDate`: wajib, format `yyyy-mm-dd`. Kombinasi `employeeId` + `salaryDate` unik.
- `basicSalary`: wajib, string desimal uang (lihat Ketentuan Umum).
- Payroll baru selalu berstatus `draft`. `allowances` dan `deductions` bernilai `0.00`, `takeHomePay` sama dengan `basicSalary`.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data payroll",
  "data": { "...": "Payroll" }
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "employeeId": "wajib diisi | harus UUID | tidak ditemukan",
    "salaryDate": "wajib diisi | format harus yyyy-mm-dd | sudah ada payroll employee ini di tanggal tersebut",
    "basicSalary": "wajib diisi | harus angka desimal >= 0 | maksimal 13 digit dan 2 desimal"
  }
}
```

### List Payroll: `GET /api/payrolls`
Permission: `payroll.read`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `employeeId`: opsional. Id yang tidak ada menghasilkan list kosong.
- `status`: opsional, salah satu dari `draft`, `approved`, `paid`.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data payroll",
  "data": [{ "...": "Payroll" }],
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
    "page": "harus integer positif",
    "perPage": "harus integer positif | maksimal 100",
    "employeeId": "harus UUID",
    "status": "harus salah satu dari draft, approved, paid"
  }
}
```

### Get Payroll by ID: `GET /api/payrolls/{id}`
Permission: `payroll.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data payroll",
  "data": { "...": "Payroll" }
}
```
```json
{
  "status": 404,
  "message": "Data payroll tidak ditemukan"
}
```

### My Payroll: `GET /api/payrolls/me`
Permission: `payroll.self`

Payroll milik employee user di JWT (`users.employee_id`). Hanya payroll berstatus `approved` atau `paid`. Payroll `draft` belum final, jadi tidak ditampilkan. Diurutkan berdasarkan `salaryDate` turun.

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `status`: opsional, salah satu dari `approved`, `paid`.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data payroll",
  "data": [{ "...": "Payroll" }],
  "page": 1,
  "perPage": 10,
  "lastPage": 20,
  "totalData": 195
}
```
```json
{
  "status": 403,
  "message": "Akun tidak terhubung ke data employee"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "page": "harus integer positif",
    "perPage": "harus integer positif | maksimal 100",
    "status": "harus salah satu dari approved, paid"
  }
}
```

### My Payroll by ID: `GET /api/payrolls/me/{id}`
Permission: `payroll.self`

Detail satu payroll milik employee user di JWT, beserta seluruh payroll item-nya (tanpa paginasi). Item diurutkan berdasarkan `component.type` (`allowance` dulu), lalu `component.name` naik.

Payroll yang tidak ada, milik employee lain, atau masih `draft` dianggap tidak ditemukan (404), supaya keberadaannya tidak bocor.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data payroll",
  "data": {
    "...": "Payroll",
    "items": [{ "...": "PayrollItem" }]
  }
}
```
```json
{
  "status": 403,
  "message": "Akun tidak terhubung ke data employee"
}
```
```json
{
  "status": 404,
  "message": "Data payroll tidak ditemukan"
}
```

### Update Payroll: `PATCH /api/payrolls/{id}`
Permission: `payroll.update`

Request Body (semua opsional, field yang tidak dikirim tidak berubah):
```json
{
  "salaryDate": "2026-11-30",
  "basicSalary": "5000000.00"
}
```
- Hanya payroll berstatus `draft`.
- `employeeId` dan `status` tidak bisa diubah lewat endpoint ini. Status diubah lewat `PATCH /api/payrolls/{id}/status`.
- `salaryDate`: format `yyyy-mm-dd`. Kombinasi `employeeId` + `salaryDate` unik (tidak termasuk dirinya sendiri).
- `basicSalary`: string desimal uang. Total dihitung ulang (lihat Total Payroll).

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data payroll",
  "data": { "...": "Payroll" }
}
```
```json
{
  "status": 404,
  "message": "Data payroll tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Payroll bukan berstatus draft"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "salaryDate": "format harus yyyy-mm-dd | sudah ada payroll employee ini di tanggal tersebut",
    "basicSalary": "harus angka desimal >= 0 | maksimal 13 digit dan 2 desimal | membuat takeHomePay negatif"
  }
}
```

### Delete Payroll: `DELETE /api/payrolls/{id}`
Permission: `payroll.delete`

Hanya payroll berstatus `draft`. Payroll item ikut terhapus (`ON DELETE CASCADE`).

Response:
```json
{
  "status": 200,
  "message": "Sukses menghapus data payroll"
}
```
```json
{
  "status": 404,
  "message": "Data payroll tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Payroll bukan berstatus draft"
}
```

### Update Status Payroll: `PATCH /api/payrolls/{id}/status`
Permission: `payroll.approve`

Request Body:
```json
{
  "status": "draft | approved | paid"
}
```
- `status`: wajib, salah satu dari `draft`, `approved`, `paid`.
- Transisi yang valid: `draft` ke `approved`, `approved` ke `draft`, `approved` ke `paid`. Transisi lain ditolak dengan 409.
- Ke `approved`: `approved_by` diisi user di JWT, bukan dari request body.
- Ke `draft`: `approved_by` dikosongkan (`null`).
- Ke `paid`: `approved_by` tetap.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data payroll",
  "data": { "...": "Payroll" }
}
```
```json
{
  "status": 404,
  "message": "Data payroll tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Transisi status payroll tidak valid"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "status": "wajib diisi | harus salah satu dari draft, approved, paid"
  }
}
```

---
## Payroll Items
Semua aksi create, update, dan delete payroll item hanya boleh jika payroll induk berstatus `draft`. Setiap aksi menghitung ulang total payroll induk (lihat Total Payroll).

### Create Payroll Item: `POST /api/payroll-items`
Permission: `payrollItem.create`

Request Body:
```json
{
  "payrollId": "uuid",
  "componentId": 1,
  "amount": "500000.00"
}
```
- `payrollId`: wajib, UUID, harus ada di tabel `payroll`.
- `componentId`: wajib, integer positif, harus ada di tabel `payroll_components`. Kombinasi `payrollId` + `componentId` unik.
- `amount`: wajib, string desimal uang.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data payroll item",
  "data": { "...": "PayrollItem" }
}
```
```json
{
  "status": 409,
  "message": "Payroll bukan berstatus draft"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "payrollId": "wajib diisi | harus UUID | tidak ditemukan",
    "componentId": "wajib diisi | harus integer positif | tidak ditemukan | sudah ada di payroll ini",
    "amount": "wajib diisi | harus angka desimal >= 0 | maksimal 13 digit dan 2 desimal | membuat takeHomePay negatif"
  }
}
```

### List Payroll Item: `GET /api/payroll-items`
Permission: `payrollItem.read`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `payrollId`: opsional. Id yang tidak ada menghasilkan list kosong.
- `componentId`: opsional. Id yang tidak ada menghasilkan list kosong.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data payroll item",
  "data": [{ "...": "PayrollItem" }],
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
    "page": "harus integer positif",
    "perPage": "harus integer positif | maksimal 100",
    "payrollId": "harus UUID",
    "componentId": "harus integer positif"
  }
}
```

### Get Payroll Item by ID: `GET /api/payroll-items/{id}`
Permission: `payrollItem.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data payroll item",
  "data": { "...": "PayrollItem" }
}
```
```json
{
  "status": 404,
  "message": "Data payroll item tidak ditemukan"
}
```

### Update Payroll Item: `PATCH /api/payroll-items/{id}`
Permission: `payrollItem.update`

Request Body:
```json
{
  "amount": "500000.00"
}
```
- `amount`: wajib, string desimal uang.
- `payrollId` dan `componentId` tidak bisa diubah. Untuk ganti component, hapus item lalu buat baru.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data payroll item",
  "data": { "...": "PayrollItem" }
}
```
```json
{
  "status": 404,
  "message": "Data payroll item tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Payroll bukan berstatus draft"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "amount": "wajib diisi | harus angka desimal >= 0 | maksimal 13 digit dan 2 desimal | membuat takeHomePay negatif"
  }
}
```

### Delete Payroll Item: `DELETE /api/payroll-items/{id}`
Permission: `payrollItem.delete`

Response:
```json
{
  "status": 200,
  "message": "Sukses menghapus data payroll item"
}
```
```json
{
  "status": 404,
  "message": "Data payroll item tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Payroll bukan berstatus draft"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "id": "menghapus item ini membuat takeHomePay negatif"
  }
}
```

# Leave API Documentation

## Ketentuan Umum
- Semua endpoint wajib header `Authorization: Bearer <jwt_token>`.
- Tiap endpoint mencantumkan permission yang dibutuhkan. Middleware cek permission, bukan nama role (RULES #8).
- Nama field pakai camelCase. Kolom `DATE` dikirim sebagai `yyyy-mm-dd`. Waktu pakai format ISO 8601 dengan offset (RULES #9).
- `id` master leave dan leave balance bertipe number (`SERIAL`). `id` leave request bertipe string UUID. `employeeId` bertipe string UUID. `masterLeaveId` bertipe number dan disimpan di kolom `leave_id`.
- Request hanya mengirim id relasi (`employeeId`, `masterLeaveId`). Response mengirim relasi sebagai object `{ id, fullName }` / `{ id, name }` hasil JOIN.
- Leave balance dan leave request **tidak punya endpoint delete**. Leave request yang batal diubah statusnya ke `cancelled`. Data tetap disimpan karena dirujuk attendance, payroll, dan KPI.
- Semua aksi create, update, dan delete ditulis ke `audit_logs` dalam transaksi yang sama (RULES #5). Perubahan saldo saat approve / cancel ikut diaudit di transaksi yang sama.
- Endpoint `/me` mengambil employee dari `users.employee_id` milik user di JWT. User tanpa `employee_id` ditolak 403 `Akun tidak terhubung ke data employee`.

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
MasterLeave:
```json
{
  "id": 1,
  "name": "string",
  "description": "string | null",
  "isDeductBalance": true,
  "isPaid": true,
  "maxBackdateDays": 0,
  "isAttachmentRequired": false,
  "createdAt": "string",
  "updatedAt": "string",
  "createdBy": "string | null",
  "updatedBy": "string | null"
}
```

- `isDeductBalance`: `true` = request wajib punya `leave_balance` dan saldo dipotong saat approve. `false` = tanpa saldo, tidak ada batas jumlah hari (tetap butuh approval).
- `isPaid`: `false` = hari cuti dipotong dari gaji. Payroll membaca leave request `approved` dengan master leave `isPaid = false`.
- `maxBackdateDays`: berapa hari ke belakang `startDate` boleh diajukan. `0` = tidak boleh sebelum hari ini.
- `isAttachmentRequired`: `true` = request wajib menyertakan `attachment` (mis. surat dokter).

Contoh konfigurasi:

| name | isDeductBalance | isPaid | maxBackdateDays | isAttachmentRequired |
|------|-----------------|--------|-----------------|----------------------|
| Cuti Tahunan | `true` | `true` | `0` | `false` |
| Cuti Sakit | `false` | `true` | `3` | `true` |
| Cuti Tanpa Gaji | `false` | `false` | `0` | `false` |

LeaveBalance:
```json
{
  "id": 1,
  "employee": {
    "id": "uuid",
    "fullName": "string"
  },
  "masterLeave": {
    "id": 1,
    "name": "string"
  },
  "year": 2026,
  "balance": 12,
  "createdAt": "string",
  "updatedAt": "string",
  "createdBy": "string | null",
  "updatedBy": "string | null"
}
```
- `balance` = **sisa** hari cuti. Berkurang saat request di-approve, bertambah kembali saat request `approved` di-cancel.

LeaveRequest:
```json
{
  "id": "uuid",
  "employee": {
    "id": "uuid",
    "fullName": "string"
  },
  "masterLeave": {
    "id": 1,
    "name": "string"
  },
  "startDate": "2026-11-19",
  "endDate": "2026-11-19",
  "totalDays": 1,
  "reason": "string | null",
  "attachment": "/api/leave-requests/{id}/attachment | null",
  "approver": {
    "id": "uuid",
    "fullName": "string"
  },
  "status": "pending | approved | rejected | cancelled",
  "createdAt": "string",
  "updatedAt": "string",
  "createdBy": "string | null",
  "updatedBy": "string | null"
}
```
- `approver` bernilai `null` selama `pending`. Diisi employee yang approve / reject.
- `attachment` berisi path endpoint file (lihat Get Leave Request Attachment), bukan URL SeaweedFS. Bernilai `null` jika tidak ada lampiran.

---
## Master Leave

### Create Master Leave: `POST /api/master-leaves`
Permission: `masterLeave.create`

Request Body:
```json
{
  "name": "string",
  "description": "string | null",
  "isDeductBalance": true,
  "isPaid": true,
  "maxBackdateDays": 0,
  "isAttachmentRequired": false
}
```
- `name`: wajib, maks 50 karakter, unik.
- `description`: opsional, maks 255 karakter.
- `isDeductBalance`: opsional, boolean, default `true`.
- `isPaid`: opsional, boolean, default `true`.
- `maxBackdateDays`: opsional, integer, minimal 0, maksimal 30, default `0`.
- `isAttachmentRequired`: opsional, boolean, default `false`.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data master leave",
  "data": { "...": "MasterLeave" }
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "name": "wajib diisi | maksimal 50 karakter | sudah dipakai",
    "description": "maksimal 255 karakter",
    "isDeductBalance": "harus boolean",
    "isPaid": "harus boolean",
    "maxBackdateDays": "harus integer | minimal 0 | maksimal 30",
    "isAttachmentRequired": "harus boolean"
  }
}
```

### List Master Leave: `GET /api/master-leaves`
Permission: `masterLeave.read`

Tanpa paginasi (data master sedikit). Diurutkan berdasarkan `name` naik.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data master leave",
  "data": [{ "...": "MasterLeave" }]
}
```

### Get Master Leave by ID: `GET /api/master-leaves/{id}`
Permission: `masterLeave.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data master leave",
  "data": { "...": "MasterLeave" }
}
```
```json
{
  "status": 404,
  "message": "Data master leave tidak ditemukan"
}
```

### Update Master Leave: `PATCH /api/master-leaves/{id}`
Permission: `masterLeave.update`

Request Body:
```json
{
  "name": "string",
  "description": "string | null",
  "isDeductBalance": true,
  "isPaid": true,
  "maxBackdateDays": 0,
  "isAttachmentRequired": false
}
```
- `name`: opsional, maks 50 karakter, unik (tidak termasuk dirinya sendiri). Tidak boleh `null`.
- `description`: opsional, maks 255 karakter. Kirim `null` untuk mengosongkan.
- `isDeductBalance`, `isPaid`: opsional, boolean, tidak boleh `null`. Tidak bisa diubah jika master leave sudah dirujuk `leave_balance` atau `leave_requests` (409), karena mengubahnya akan merusak hitungan saldo dan gaji request lama.
- `maxBackdateDays`: opsional, integer, minimal 0, maksimal 30, tidak boleh `null`.
- `isAttachmentRequired`: opsional, boolean, tidak boleh `null`. Hanya berlaku untuk create / update request berikutnya, request lama tidak dicek ulang.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data master leave",
  "data": { "...": "MasterLeave" }
}
```
```json
{
  "status": 404,
  "message": "Data master leave tidak ditemukan"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "name": "tidak boleh kosong | maksimal 50 karakter | sudah dipakai",
    "description": "maksimal 255 karakter",
    "isDeductBalance": "tidak boleh kosong | harus boolean",
    "isPaid": "tidak boleh kosong | harus boolean",
    "maxBackdateDays": "tidak boleh kosong | harus integer | minimal 0 | maksimal 30",
    "isAttachmentRequired": "tidak boleh kosong | harus boolean"
  }
}
```
```json
{
  "status": 409,
  "message": "isDeductBalance dan isPaid tidak bisa diubah karena master leave sudah dipakai"
}
```

### Delete Master Leave: `DELETE /api/master-leaves/{id}`
Permission: `masterLeave.delete`

Ditolak jika master leave masih dirujuk `leave_balance` atau `leave_requests`.

Response:
```json
{
  "status": 200,
  "message": "Sukses menghapus data master leave"
}
```
```json
{
  "status": 404,
  "message": "Data master leave tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Master leave masih dipakai di leave balance atau leave request"
}
```

---
## Leave Balance

### Create Leave Balance: `POST /api/leave-balances`
Permission: `leaveBalance.create`

Request Body:
```json
{
  "employeeId": "uuid",
  "masterLeaveId": 1,
  "year": 2026,
  "balance": 12
}
```
- `employeeId`: wajib, harus employee berstatus `active`.
- `masterLeaveId`: wajib, harus ada di tabel `master_leave` dengan `is_deduct_balance = true`.
- `year`: wajib, integer 4 digit, maksimal tahun berjalan + 1 (saldo tahun depan boleh disiapkan lebih awal).
- `balance`: wajib, integer, minimal 0.
- Kombinasi `employeeId` + `masterLeaveId` + `year` unik.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data leave balance",
  "data": { "...": "LeaveBalance" }
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "employeeId": "wajib diisi | tidak ditemukan | employee tidak aktif",
    "masterLeaveId": "wajib diisi | tidak ditemukan | master leave tidak memakai saldo",
    "year": "wajib diisi | harus 4 digit | maksimal tahun depan | sudah ada untuk employee dan master leave ini",
    "balance": "wajib diisi | harus integer | minimal 0"
  }
}
```

### List Leave Balance: `GET /api/leave-balances`
Permission: `leaveBalance.read`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `employeeId`: opsional.
- `masterLeaveId`: opsional.
- `year`: opsional.

Diurutkan berdasarkan `year` turun, lalu `employee.fullName` naik.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data leave balance",
  "data": [{ "...": "LeaveBalance" }],
  "page": 1,
  "perPage": 10,
  "lastPage": 20,
  "totalData": 195
}
```

### Get Leave Balance by ID: `GET /api/leave-balances/{id}`
Permission: `leaveBalance.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data leave balance",
  "data": { "...": "LeaveBalance" }
}
```
```json
{
  "status": 404,
  "message": "Data leave balance tidak ditemukan"
}
```

### Update Leave Balance: `PATCH /api/leave-balances/{id}`
Permission: `leaveBalance.update`

Koreksi manual sisa saldo oleh HR. `employeeId`, `masterLeaveId`, dan `year` tidak bisa diubah.

Request Body:
```json
{
  "balance": 12
}
```
- `balance`: wajib, integer, minimal 0.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data leave balance",
  "data": { "...": "LeaveBalance" }
}
```
```json
{
  "status": 404,
  "message": "Data leave balance tidak ditemukan"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "balance": "wajib diisi | harus integer | minimal 0"
  }
}
```

### My Leave Balance: `GET /api/leave-balances/me`
Permission: `leaveRequest.self`

Query Params:
- `year`: opsional, default tahun berjalan.

Tanpa paginasi. Diurutkan berdasarkan `masterLeave.name` naik.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data leave balance",
  "data": [{ "...": "LeaveBalance" }]
}
```
```json
{
  "status": 403,
  "message": "Akun tidak terhubung ke data employee"
}
```

---
## Leave Request

### Aturan Validasi
Berlaku untuk Create Leave Request, My Create Leave Request, dan Update Leave Request. Ketiganya memakai `Content-Type: multipart/form-data` karena bisa membawa file `attachment`.

Validasi bentuk (422):
- `masterLeaveId`: harus ada di tabel `master_leave`.
- `startDate`: format `yyyy-mm-dd`, tidak boleh sebelum hari ini (tanggal server) dikurangi `maxBackdateDays` master leave, tidak boleh sebelum `employees.date_of_joining` (dilewati jika `date_of_joining` null).
- `endDate`: format `yyyy-mm-dd`, tidak boleh sebelum `startDate`. Untuk master leave `isDeductBalance = true`, tahun harus sama dengan `startDate` karena saldo per tahun. Cuti lintas tahun diajukan sebagai dua request.
- `reason`: opsional, maks 255 karakter.
- `attachment`: file `application/pdf`, `image/jpeg`, atau `image/png`, maks 5 MB. Wajib jika master leave `isAttachmentRequired = true` (Update: wajib hanya jika belum ada lampiran tersimpan). Opsional untuk master leave lain. Tipe file dicek dari isi file (`http.DetectContentType`), bukan dari nama file.

`totalDays` dihitung service, tidak dikirim di request:
- Jumlah hari kerja Senin–Jumat dari `startDate` sampai `endDate` (inklusif).
- Tanggal yang ada di tabel `holidays` (libur nasional dan cuti bersama) tidak dihitung. Cuti bersama tidak memotong saldo cuti tahunan.
- Hasil 0 ditolak 422 pada `endDate`: `tidak ada hari kerja di rentang tanggal`.

Pengecekan state (409), setelah validasi bentuk lolos:
1. Employee harus punya `reporting_manager_id`. Approver adalah reporting manager.
2. Tidak boleh overlap dengan request lain milik employee yang sama berstatus `pending` atau `approved` (Update: tidak termasuk dirinya sendiri).
3. Hanya untuk master leave `isDeductBalance = true`: harus ada `leave_balance` untuk `employeeId` + `masterLeaveId` + tahun `startDate`, dengan `balance` >= `totalDays`. Saldo baru dipotong saat approve.

Penyimpanan `attachment` (setelah validasi bentuk dan pengecekan state lolos, sebelum transaksi DB):
- Upload ke SeaweedFS **tanpa TTL**. Lampiran disimpan selama leave request ada.
- Yang disimpan di `leave_requests.attachment` adalah `fid` SeaweedFS, bukan URL penuh.
- Jika transaksi DB gagal, file yang baru di-upload dihapus (best-effort).
- Update dengan `attachment` baru mengganti lampiran lama. File lama dihapus setelah transaksi commit (best-effort).
- Surat dokter termasuk data kesehatan (data pribadi spesifik, UU PDP No. 27/2022). File tidak pernah diakses langsung oleh frontend, hanya lewat Get Leave Request Attachment.

Error state:
```json
{
  "status": 409,
  "message": "Employee belum punya reporting manager"
}
```
```json
{
  "status": 409,
  "message": "Tanggal bentrok dengan leave request lain"
}
```
```json
{
  "status": 409,
  "message": "Leave balance tidak ditemukan untuk tahun ini"
}
```
```json
{
  "status": 409,
  "message": "Sisa leave balance tidak cukup"
}
```

### Create Leave Request: `POST /api/leave-requests`
Permission: `leaveRequest.create`

Dipakai HR untuk mengajukan atas nama employee. Request tetap `pending` dan tetap butuh approval reporting manager.

Content-Type: `multipart/form-data`.

Form Fields:
- `employeeId`: wajib, harus employee berstatus `active`.
- `masterLeaveId`: wajib.
- `startDate`: wajib, `yyyy-mm-dd`.
- `endDate`: wajib, `yyyy-mm-dd`.
- `reason`: opsional.
- `attachment`: file, wajib / opsional sesuai master leave.

Aturan lain lihat Aturan Validasi.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data leave request",
  "data": { "...": "LeaveRequest" }
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "employeeId": "wajib diisi | tidak ditemukan | employee tidak aktif",
    "masterLeaveId": "wajib diisi | tidak ditemukan",
    "startDate": "wajib diisi | format harus yyyy-mm-dd | melewati batas tanggal mundur | tidak boleh sebelum tanggal bergabung",
    "endDate": "wajib diisi | format harus yyyy-mm-dd | tidak boleh sebelum startDate | tahun harus sama dengan startDate | tidak ada hari kerja di rentang tanggal",
    "reason": "maksimal 255 karakter",
    "attachment": "wajib diisi | format harus pdf, jpeg, atau png | maksimal 5 MB"
  }
}
```
Error 409 lihat Aturan Validasi.

### List Leave Request: `GET /api/leave-requests`
Permission: `leaveRequest.read`

Semua leave request. Dipakai HR.

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `employeeId`: opsional.
- `masterLeaveId`: opsional.
- `status`: opsional, salah satu dari `pending`, `approved`, `rejected`, `cancelled`.
- `dateFrom`: opsional, format `yyyy-mm-dd`. Ambil request dengan `endDate` >= `dateFrom`.
- `dateTo`: opsional, format `yyyy-mm-dd`, tidak boleh kurang dari `dateFrom`. Ambil request dengan `startDate` <= `dateTo`.

Diurutkan berdasarkan `startDate` turun.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data leave request",
  "data": [{ "...": "LeaveRequest" }],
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
    "status": "harus salah satu dari pending, approved, rejected, cancelled",
    "dateFrom": "format harus yyyy-mm-dd",
    "dateTo": "format harus yyyy-mm-dd | tidak boleh kurang dari dateFrom"
  }
}
```

### Get Leave Request by ID: `GET /api/leave-requests/{id}`
Permission: `leaveRequest.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data leave request",
  "data": { "...": "LeaveRequest" }
}
```
```json
{
  "status": 404,
  "message": "Data leave request tidak ditemukan"
}
```

### Get Leave Request Attachment: `GET /api/leave-requests/{id}/attachment`
Permission: salah satu dari `leaveRequest.read`, `leaveRequest.approve`, `leaveRequest.self`.

Middleware cukup memastikan user punya salah satu permission di atas. Service lalu mengecek akses ke request ini:
- `leaveRequest.read`: semua request.
- `leaveRequest.approve`: request milik employee yang `reporting_manager_id` = employee user di JWT.
- `leaveRequest.self`: request milik employee user di JWT.

Tidak ada akses dianggap tidak ditemukan (404), supaya keberadaan request tidak bocor. Backend mengambil file dari SeaweedFS lalu meneruskannya ke client.

Response: binary file dengan `Content-Type` sesuai file (`application/pdf`, `image/jpeg`, atau `image/png`) dan `Content-Disposition: inline`.
```json
{
  "status": 404,
  "message": "Lampiran leave request tidak ditemukan"
}
```
Berlaku jika request tidak ada, tidak ada akses, atau request tidak punya lampiran.

### Update Leave Request: `PATCH /api/leave-requests/{id}`
Permission: `leaveRequest.update`

Hanya untuk request berstatus `pending`. `employeeId` tidak bisa diubah. Field yang tidak dikirim memakai nilai tersimpan, lalu seluruh Aturan Validasi dicek ulang dan `totalDays` dihitung ulang.

Content-Type: `multipart/form-data`.

Form Fields (semua opsional):
- `masterLeaveId`, `startDate`, `endDate`: jika dikirim, tidak boleh kosong.
- `reason`: kirim string kosong untuk mengosongkan.
- `attachment`: file pengganti lampiran lama.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data leave request",
  "data": { "...": "LeaveRequest" }
}
```
```json
{
  "status": 404,
  "message": "Data leave request tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Leave request bukan berstatus pending"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "masterLeaveId": "tidak boleh kosong | tidak ditemukan",
    "startDate": "tidak boleh kosong | format harus yyyy-mm-dd | melewati batas tanggal mundur | tidak boleh sebelum tanggal bergabung",
    "endDate": "tidak boleh kosong | format harus yyyy-mm-dd | tidak boleh sebelum startDate | tahun harus sama dengan startDate | tidak ada hari kerja di rentang tanggal",
    "reason": "maksimal 255 karakter",
    "attachment": "wajib diisi | format harus pdf, jpeg, atau png | maksimal 5 MB"
  }
}
```
Error 409 lain lihat Aturan Validasi.

---
## My Leave Request
Dipakai karyawan untuk cuti sendiri. Employee diambil dari JWT (lihat Ketentuan Umum).

### My Create Leave Request: `POST /api/leave-requests/me`
Permission: `leaveRequest.self`

Content-Type: `multipart/form-data`.

Form Fields:
- `masterLeaveId`: wajib.
- `startDate`: wajib, `yyyy-mm-dd`.
- `endDate`: wajib, `yyyy-mm-dd`.
- `reason`: opsional.
- `attachment`: file, wajib / opsional sesuai master leave.

Aturan lain lihat Aturan Validasi.
- Employee yang tidak berstatus `active` ditolak 403 `Tidak punya akses`.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data leave request",
  "data": { "...": "LeaveRequest" }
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
    "masterLeaveId": "wajib diisi | tidak ditemukan",
    "startDate": "wajib diisi | format harus yyyy-mm-dd | melewati batas tanggal mundur | tidak boleh sebelum tanggal bergabung",
    "endDate": "wajib diisi | format harus yyyy-mm-dd | tidak boleh sebelum startDate | tahun harus sama dengan startDate | tidak ada hari kerja di rentang tanggal",
    "reason": "maksimal 255 karakter",
    "attachment": "wajib diisi | format harus pdf, jpeg, atau png | maksimal 5 MB"
  }
}
```
Error 409 lihat Aturan Validasi.

### My Leave Requests: `GET /api/leave-requests/me`
Permission: `leaveRequest.self`

Query Params sama dengan List Leave Request, tanpa `employeeId`. Diurutkan berdasarkan `startDate` turun.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data leave request",
  "data": [{ "...": "LeaveRequest" }],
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

### My Cancel Leave Request: `PATCH /api/leave-requests/me/{id}/cancel`
Permission: `leaveRequest.self`

Tanpa request body. Request milik employee lain dianggap tidak ditemukan (404).
- `pending` diubah ke `cancelled`. Saldo tidak berubah.
- `approved` dengan `startDate` setelah hari ini diubah ke `cancelled`. Jika master leave `isDeductBalance = true`, `balance += totalDays` dalam transaksi yang sama.
- Selain itu ditolak 409.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data leave request",
  "data": { "...": "LeaveRequest" }
}
```
```json
{
  "status": 404,
  "message": "Data leave request tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Leave request tidak bisa dibatalkan"
}
```

---
## Approval
Approver adalah reporting manager employee (`employees.reporting_manager_id`), dicek saat approve / reject, bukan saat request dibuat.

### List Approval: `GET /api/leave-requests/approvals`
Permission: `leaveRequest.approve`

Leave request milik employee yang `reporting_manager_id` = employee user di JWT.

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `status`: opsional, default `pending`, salah satu dari `pending`, `approved`, `rejected`, `cancelled`.

Diurutkan berdasarkan `startDate` naik.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data leave request",
  "data": [{ "...": "LeaveRequest" }],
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

### Approve / Reject Leave Request: `PATCH /api/leave-requests/{id}/approval`
Permission: `leaveRequest.approve`

Request Body:
```json
{
  "status": "approved | rejected"
}
```
- `status`: wajib, salah satu dari `approved`, `rejected`.
- Hanya request berstatus `pending`.
- User di JWT harus reporting manager employee pemilik request, selain itu 403.
- `approver_id` diisi employee user di JWT.
- `approved` dengan master leave `isDeductBalance = true`: saldo dipotong dalam transaksi yang sama dengan query atomik berikut. Jika 0 baris terubah, transaksi di-rollback dan ditolak 409.
  ```sql
  UPDATE leave_balance
  SET balance = balance - $1, updated_at = now(), updated_by = $2
  WHERE employee_id = $3 AND leave_id = $4 AND year = $5 AND balance >= $1
  ```

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data leave request",
  "data": { "...": "LeaveRequest" }
}
```
```json
{
  "status": 403,
  "message": "Bukan reporting manager employee ini"
}
```
```json
{
  "status": 404,
  "message": "Data leave request tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "Leave request bukan berstatus pending"
}
```
```json
{
  "status": 409,
  "message": "Sisa leave balance tidak cukup"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "status": "wajib diisi | harus salah satu dari approved, rejected"
  }
}
```

---
## Leave Calendar

### Get Leave Calendar: `GET /api/leave-calendar`
Permission: `leaveCalendar.read`

Gabungan leave request `approved` dan `holidays` dalam satu rentang tanggal. Dipakai tampilan kalender.

Query Params:
- `startDate`: wajib, format `yyyy-mm-dd`.
- `endDate`: wajib, format `yyyy-mm-dd`, tidak boleh sebelum `startDate`, rentang maks 62 hari (cukup untuk grid 6 minggu).
- `departmentId`: opsional. Hanya dipakai jika user punya permission `leaveRequest.read`. Tanpa permission itu, selalu memakai department employee user di JWT (user tanpa `employee_id` ditolak 403).

Isi data:
- `leaves`: leave request `approved` yang overlap dengan rentang (`startDate` <= `endDate` query dan `endDate` >= `startDate` query). Diurutkan berdasarkan `startDate` naik.
- `holidays`: baris `holidays` dengan `date` di dalam rentang. Diurutkan berdasarkan `date` naik.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data leave calendar",
  "data": {
    "leaves": [
      {
        "id": "uuid",
        "employee": { "id": "uuid", "fullName": "string" },
        "masterLeave": { "id": 1, "name": "string" },
        "startDate": "2026-12-24",
        "endDate": "2026-12-26",
        "totalDays": 2
      }
    ],
    "holidays": [
      { "id": 1, "date": "2026-12-25", "name": "string" }
    ]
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
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "startDate": "wajib diisi | format harus yyyy-mm-dd",
    "endDate": "wajib diisi | format harus yyyy-mm-dd | tidak boleh sebelum startDate | rentang maksimal 62 hari"
  }
}
```

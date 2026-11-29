# KPI API Documentation

## Ketentuan Umum
- Semua endpoint wajib header `Authorization: Bearer <jwt_token>`.
- Tiap endpoint mencantumkan permission yang dibutuhkan. Middleware cek permission, bukan nama role (RULES #8).
- Nama field pakai camelCase. Kolom `DATE` dikirim sebagai `yyyy-mm-dd`. Waktu pakai format ISO 8601 dengan offset (RULES #9).
- `id` master KPI bertipe number (`SERIAL`). `id` KPI evaluation bertipe string UUID. `employeeId` dan `approverId` bertipe string UUID. `departmentId` dan `kpiId` bertipe number.
- Request hanya mengirim id relasi (`departmentId`, `employeeId`, `kpiId`). Response mengirim relasi sebagai object `{ id, name }` / `{ id, fullName }` hasil JOIN.
- Semua aksi create, update, dan delete ditulis ke `audit_logs` dalam transaksi yang sama (RULES #5). Approve / reject ikut diaudit.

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
MasterKpi:
```json
{
  "id": 1,
  "department": {
    "id": 1,
    "name": "string"
  },
  "name": "string",
  "description": "string | null",
  "target": 100,
  "isAchieveBelowTarget": false,
  "createdAt": "string",
  "updatedAt": "string",
  "createdBy": "string | null",
  "updatedBy": "string | null"
}
```
- `isAchieveBelowTarget`: `true` = pencapaian di bawah target dianggap berhasil.

KpiEvaluation:
```json
{
  "id": "uuid",
  "employee": {
    "id": "uuid",
    "fullName": "string"
  },
  "kpi": {
    "id": 1,
    "name": "string"
  },
  "score": 100,
  "period": "2026-11-01",
  "evaluationDate": "2026-11-30",
  "status": "pending | approved | rejected",
  "approver": {
    "id": "uuid",
    "fullName": "string"
  },
  "createdAt": "string",
  "updatedAt": "string",
  "createdBy": "string | null",
  "updatedBy": "string | null"
}
```
- `approver` bernilai `null` selama `pending`. Diisi employee yang approve / reject.

---
## Master KPI

### Create Master KPI: `POST /api/kpi`
Permission: `kpi.create`

Request Body:
```json
{
  "departmentId": 1,
  "name": "string",
  "description": "string",
  "target": 100,
  "isAchieveBelowTarget": false
}
```
- `departmentId`: wajib, harus ada di tabel `departments`.
- `name`: wajib, maks 100 karakter. Kombinasi `departmentId` + `name` unik.
- `description`: opsional, maks 255 karakter.
- `target`: wajib, integer positif.
- `isAchieveBelowTarget`: opsional, default `false`.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data KPI",
  "data": { "...": "MasterKpi" }
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "departmentId": "wajib diisi | tidak ditemukan",
    "name": "wajib diisi | maksimal 100 karakter | sudah ada di department ini",
    "description": "maksimal 255 karakter",
    "target": "wajib diisi | harus integer positif",
    "isAchieveBelowTarget": "harus boolean"
  }
}
```

### List Master KPI: `GET /api/kpi`
Permission: `kpi.read`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `departmentId`: opsional. Id yang tidak ada menghasilkan list kosong.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data KPI",
  "data": [{ "...": "MasterKpi" }],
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
    "departmentId": "harus integer positif"
  }
}
```

### Get Master KPI by ID: `GET /api/kpi/{id}`
Permission: `kpi.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data KPI",
  "data": { "...": "MasterKpi" }
}
```
```json
{
  "status": 404,
  "message": "Data KPI tidak ditemukan"
}
```

### Update Master KPI: `PATCH /api/kpi/{id}`
Permission: `kpi.update`

Request Body (semua opsional, field yang tidak dikirim tidak berubah):
```json
{
  "departmentId": 1,
  "name": "string",
  "description": "string",
  "target": 100,
  "isAchieveBelowTarget": false
}
```
- `departmentId`: harus ada di tabel `departments`.
- `name`: maks 100 karakter. Kombinasi `departmentId` + `name` hasil update unik (tidak termasuk dirinya sendiri).
- `description`: maks 255 karakter.
- `target`: integer positif.
- `isAchieveBelowTarget`: boolean.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data KPI",
  "data": { "...": "MasterKpi" }
}
```
```json
{
  "status": 404,
  "message": "Data KPI tidak ditemukan"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "departmentId": "tidak ditemukan",
    "name": "maksimal 100 karakter | sudah ada di department ini",
    "description": "maksimal 255 karakter",
    "target": "harus integer positif",
    "isAchieveBelowTarget": "harus boolean"
  }
}
```

### Delete Master KPI: `DELETE /api/kpi/{id}`
Permission: `kpi.delete`

Ditolak jika master KPI masih dirujuk `kpi_evaluations`.

Response:
```json
{
  "status": 200,
  "message": "Sukses menghapus data KPI"
}
```
```json
{
  "status": 404,
  "message": "Data KPI tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "KPI masih dipakai di KPI evaluation"
}
```

---
## KPI Evaluation

### Create KPI Evaluation: `POST /api/kpi-evaluations`
Permission: `kpiEvaluation.create`

Evaluasi baru selalu berstatus `pending`. Status hanya diubah lewat endpoint Approve / Reject.

Request Body:
```json
{
  "employeeId": "uuid",
  "kpiId": 1,
  "score": 100,
  "period": "2026-11-01",
  "evaluationDate": "2026-11-30"
}
```
- `employeeId`: wajib, harus ada di tabel `employees`.
- `kpiId`: wajib, harus ada di tabel `master_kpi`.
- `score`: wajib, integer antara 0-100.
- `period`: wajib, format `yyyy-mm-dd`, harus tanggal pertama bulan.
- `evaluationDate`: wajib, format `yyyy-mm-dd`, harus tanggal terakhir bulan.
- Kombinasi `employeeId` + `kpiId` + `period` unik.

Response:
```json
{
  "status": 201,
  "message": "Sukses menambahkan data KPI evaluation",
  "data": { "...": "KpiEvaluation" }
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "employeeId": "wajib diisi | tidak ditemukan",
    "kpiId": "wajib diisi | tidak ditemukan",
    "score": "wajib diisi | harus integer antara 0-100",
    "period": "wajib diisi | format yyyy-mm-dd | harus tanggal pertama bulan | sudah ada untuk employee dan KPI ini",
    "evaluationDate": "wajib diisi | format yyyy-mm-dd | harus tanggal terakhir bulan"
  }
}
```

### List KPI Evaluation: `GET /api/kpi-evaluations`
Permission: `kpiEvaluation.read`

Query Params:
- `page`: opsional, default `1`.
- `perPage`: opsional, default `10`, maks `100`.
- `employeeId`: opsional.
- `kpiId`: opsional.
- `status`: opsional, salah satu dari `pending`, `approved`, `rejected`.
- `period`: opsional, format `yyyy-mm`.
- `approverId`: opsional.

Id filter yang tidak ada menghasilkan list kosong.

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data KPI evaluation",
  "data": [{ "...": "KpiEvaluation" }],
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
    "kpiId": "harus integer positif",
    "status": "harus salah satu dari pending, approved, rejected",
    "period": "format yyyy-mm",
    "approverId": "harus UUID"
  }
}
```

### Get KPI Evaluation by ID: `GET /api/kpi-evaluations/{id}`
Permission: `kpiEvaluation.read`

Response:
```json
{
  "status": 200,
  "message": "Sukses mendapatkan data KPI evaluation",
  "data": { "...": "KpiEvaluation" }
}
```
```json
{
  "status": 404,
  "message": "Data KPI evaluation tidak ditemukan"
}
```

### Update KPI Evaluation: `PATCH /api/kpi-evaluations/{id}`
Permission: `kpiEvaluation.update`

Hanya evaluasi berstatus `pending`.

Request Body (semua opsional, field yang tidak dikirim tidak berubah):
```json
{
  "employeeId": "uuid",
  "kpiId": 1,
  "score": 100,
  "period": "2026-11-01",
  "evaluationDate": "2026-11-30"
}
```
- `employeeId`: harus ada di tabel `employees`.
- `kpiId`: harus ada di tabel `master_kpi`.
- `score`: integer antara 0-100.
- `period`: format `yyyy-mm-dd`, harus tanggal pertama bulan.
- `evaluationDate`: format `yyyy-mm-dd`, harus tanggal terakhir bulan.
- Kombinasi `employeeId` + `kpiId` + `period` hasil update unik (tidak termasuk dirinya sendiri).

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data KPI evaluation",
  "data": { "...": "KpiEvaluation" }
}
```
```json
{
  "status": 404,
  "message": "Data KPI evaluation tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "KPI evaluation bukan berstatus pending"
}
```
```json
{
  "status": 422,
  "message": "Validasi gagal",
  "errors": {
    "employeeId": "tidak ditemukan",
    "kpiId": "tidak ditemukan",
    "score": "harus integer antara 0-100",
    "period": "format yyyy-mm-dd | harus tanggal pertama bulan | sudah ada untuk employee dan KPI ini",
    "evaluationDate": "format yyyy-mm-dd | harus tanggal terakhir bulan"
  }
}
```

### Delete KPI Evaluation: `DELETE /api/kpi-evaluations/{id}`
Permission: `kpiEvaluation.delete`

Hanya evaluasi berstatus `pending`.

Response:
```json
{
  "status": 200,
  "message": "Sukses menghapus data KPI evaluation"
}
```
```json
{
  "status": 404,
  "message": "Data KPI evaluation tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "KPI evaluation bukan berstatus pending"
}
```

---
## Approval
Approver adalah reporting manager employee (`employees.reporting_manager_id`), dicek saat approve / reject.

### Approve / Reject KPI Evaluation: `PATCH /api/kpi-evaluations/{id}/approval`
Permission: `kpiEvaluation.approve`

Request Body:
```json
{
  "status": "approved | rejected"
}
```
- `status`: wajib, salah satu dari `approved`, `rejected`.
- Hanya evaluasi berstatus `pending`.
- User di JWT harus reporting manager employee pemilik evaluasi, selain itu 403.
- `approver_id` diisi employee user di JWT, bukan dari request body.

Response:
```json
{
  "status": 200,
  "message": "Sukses mengubah data KPI evaluation",
  "data": { "...": "KpiEvaluation" }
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
  "status": 403,
  "message": "Bukan reporting manager employee ini"
}
```
```json
{
  "status": 404,
  "message": "Data KPI evaluation tidak ditemukan"
}
```
```json
{
  "status": 409,
  "message": "KPI evaluation bukan berstatus pending"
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

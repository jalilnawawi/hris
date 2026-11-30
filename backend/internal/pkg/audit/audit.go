package audit

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

// Nilai kolom action (audit-log-api.md).
const (
	Create         = "create"
	Update         = "update"
	Delete         = "delete"
	Login          = "login"
	LoginFailed    = "login_failed"
	Logout         = "logout"
	Activate       = "activate"
	ResetPassword  = "reset_password"
	ChangePassword = "change_password"
)

type Entry struct {
	UserID   *string // nil untuk aksi tanpa user (worker, login gagal)
	Action   string
	Table    string
	RecordID *string // nil untuk aksi massal
	Old, New any     // snapshot baris; nil = NULL
}

// sensitiveKeys dibuang dari snapshot sebelum disimpan.
var sensitiveKeys = []string{"password", "token_hash", "tokenHash"}

// Write insert audit_logs di dalam tx yang sama dengan aksinya (RULES #5).
func Write(ctx context.Context, tx pgx.Tx, e Entry) error {
	oldData, err := sanitize(e.Old)
	if err != nil {
		return err
	}
	newData, err := sanitize(e.New)
	if err != nil {
		return err
	}
	// JSON dikirim sebagai text lalu di-cast: []byte di simple protocol terkirim sebagai bytea.
	_, err = tx.Exec(ctx,
		`INSERT INTO audit_logs (user_id, action, table_name, record_id, old_data, new_data)
		 VALUES ($1, $2, $3, $4, $5::text::jsonb, $6::text::jsonb)`,
		e.UserID, e.Action, e.Table, e.RecordID, textOrNil(oldData), textOrNil(newData))
	return err
}

func textOrNil(b []byte) *string {
	if b == nil {
		return nil
	}
	s := string(b)
	return &s
}

// sanitize ubah snapshot ke JSON dan buang key sensitif di level atas object.
func sanitize(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return raw, nil // bukan object (mis. array), simpan apa adanya
	}
	for _, k := range sensitiveKeys {
		delete(m, k)
	}
	return json.Marshal(m)
}

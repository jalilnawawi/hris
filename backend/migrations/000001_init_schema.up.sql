-- Skema awal, sesuai documentation/DDL.md.
-- FK yang membentuk siklus (roles <-> users <-> employees) ditambah di akhir lewat ALTER TABLE.

CREATE TABLE roles (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(50) UNIQUE NOT NULL,
    description VARCHAR(255) NULL,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by  UUID,
    updated_by  UUID
);

CREATE TABLE permissions (
    id          SERIAL PRIMARY KEY,
    code        VARCHAR(100) UNIQUE NOT NULL,
    description VARCHAR(255) NULL,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE role_permissions (
    role_id       INT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id INT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE users (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username         VARCHAR(50) UNIQUE NOT NULL,
    password         VARCHAR(255) NULL,
    email            VARCHAR(100) NOT NULL,
    is_active        BOOLEAN DEFAULT TRUE,
    role_id          INT REFERENCES roles(id),
    last_login_at    TIMESTAMPTZ NULL,
    employee_id      UUID,
    telegram_chat_id BIGINT NULL,
    created_at       TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_users_employee_id UNIQUE (employee_id)
);
CREATE UNIQUE INDEX uq_users_email_lower ON users (lower(email));

CREATE TABLE user_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id),
    type       VARCHAR(20) NOT NULL CHECK (type IN ('refresh', 'activation', 'reset')),
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_user_tokens_user_id ON user_tokens (user_id);

CREATE TABLE departments (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) UNIQUE NOT NULL,
    description VARCHAR(255) NULL,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by  UUID REFERENCES users(id),
    updated_by  UUID REFERENCES users(id)
);

CREATE TABLE employees (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_number      VARCHAR(20) UNIQUE NOT NULL,
    full_name            VARCHAR(100) NOT NULL,
    gender               VARCHAR(10) NULL CHECK (gender IN ('male', 'female')),
    phone_number         VARCHAR(15) NULL,
    address              VARCHAR(255) NULL,
    position             VARCHAR(50) NULL,
    department_id        INT REFERENCES departments(id),
    reporting_manager_id UUID REFERENCES employees(id),
    date_of_birth        DATE NULL,
    date_of_joining      DATE NULL,
    marital_status       VARCHAR(20) NULL CHECK (marital_status IN ('single', 'married', 'divorced', 'widowed')),
    photo_url            VARCHAR(255) NULL,
    parent_name          VARCHAR(100) NULL,
    parent_phone_number  VARCHAR(15) NULL,
    major                VARCHAR(100) NULL,
    employment_status    VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (employment_status IN ('active', 'resigned', 'terminated')),
    resign_date          DATE NULL,
    created_at           TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at           TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_employees_department_id ON employees (department_id);
CREATE INDEX idx_employees_reporting_manager_id ON employees (reporting_manager_id);

ALTER TABLE users ADD CONSTRAINT fk_users_employee_id FOREIGN KEY (employee_id) REFERENCES employees(id);
ALTER TABLE roles ADD CONSTRAINT fk_roles_created_by FOREIGN KEY (created_by) REFERENCES users(id);
ALTER TABLE roles ADD CONSTRAINT fk_roles_updated_by FOREIGN KEY (updated_by) REFERENCES users(id);

CREATE TABLE master_shift (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(50) UNIQUE NOT NULL,
    start_time TIME NOT NULL,
    end_time   TIME NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE work_location (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(100) UNIQUE NOT NULL,
    latitude      DOUBLE PRECISION NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude     DOUBLE PRECISION NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    radius_meters INT NOT NULL CHECK (radius_meters > 0),
    created_at    TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE attendance (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id      UUID REFERENCES employees(id),
    shift_id         INT REFERENCES master_shift(id),
    work_location_id INT NULL REFERENCES work_location(id),
    date             DATE NOT NULL,
    check_in         TIMESTAMPTZ NULL,
    check_out        TIMESTAMPTZ NULL,
    check_in_lat     DOUBLE PRECISION NULL,
    check_in_lng     DOUBLE PRECISION NULL,
    check_out_lat    DOUBLE PRECISION NULL,
    check_out_lng    DOUBLE PRECISION NULL,
    check_in_photo   VARCHAR(255) NULL,
    check_out_photo  VARCHAR(255) NULL,
    status           VARCHAR(20) NOT NULL DEFAULT 'present' CHECK (status IN ('present', 'late', 'absent', 'leave')),
    created_at       TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_attendance_employee_date UNIQUE (employee_id, date)
);
CREATE INDEX idx_attendance_date ON attendance (date);
CREATE INDEX idx_attendance_shift_id ON attendance (shift_id);
CREATE INDEX idx_attendance_work_location_id ON attendance (work_location_id);

CREATE TABLE master_leave (
    id                     SERIAL PRIMARY KEY,
    name                   VARCHAR(50) UNIQUE NOT NULL,
    description            VARCHAR(255) NULL,
    is_deduct_balance      BOOLEAN NOT NULL DEFAULT TRUE,
    is_paid                BOOLEAN NOT NULL DEFAULT TRUE,
    max_backdate_days      INT NOT NULL DEFAULT 0 CHECK (max_backdate_days BETWEEN 0 AND 30),
    is_attachment_required BOOLEAN NOT NULL DEFAULT FALSE,
    created_at             TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at             TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by             UUID REFERENCES users(id),
    updated_by             UUID REFERENCES users(id)
);

CREATE TABLE leave_balance (
    id          SERIAL PRIMARY KEY,
    employee_id UUID NOT NULL REFERENCES employees(id),
    leave_id    INT NOT NULL REFERENCES master_leave(id),
    year        INT NOT NULL,
    balance     INT NOT NULL CHECK (balance >= 0),
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by  UUID REFERENCES users(id),
    updated_by  UUID REFERENCES users(id),
    CONSTRAINT uq_leave_balance_employee_leave_year UNIQUE (employee_id, leave_id, year)
);
CREATE INDEX idx_leave_balance_leave_id ON leave_balance (leave_id);

CREATE TABLE leave_requests (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id UUID NOT NULL REFERENCES employees(id),
    leave_id    INT NOT NULL REFERENCES master_leave(id),
    start_date  DATE NOT NULL,
    end_date    DATE NOT NULL,
    total_days  INT NOT NULL,
    reason      VARCHAR(255) NULL,
    attachment  VARCHAR(255) NULL,
    approver_id UUID NULL REFERENCES employees(id),
    status      VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled')),
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by  UUID REFERENCES users(id),
    updated_by  UUID REFERENCES users(id)
);
CREATE INDEX idx_leave_requests_employee_id ON leave_requests (employee_id);
CREATE INDEX idx_leave_requests_leave_id ON leave_requests (leave_id);
CREATE INDEX idx_leave_requests_status ON leave_requests (status);

CREATE TABLE holidays (
    id         SERIAL PRIMARY KEY,
    date       DATE UNIQUE NOT NULL,
    name       VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id)
);

CREATE TABLE master_kpi (
    id                      SERIAL PRIMARY KEY,
    department_id           INT NOT NULL REFERENCES departments(id),
    name                    VARCHAR(100) NOT NULL,
    description             VARCHAR(255) NULL,
    target                  INT NOT NULL,
    is_achieve_below_target BOOLEAN NOT NULL DEFAULT FALSE,
    created_at              TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at              TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by              UUID REFERENCES users(id),
    updated_by              UUID REFERENCES users(id),
    CONSTRAINT uq_master_kpi_department_name UNIQUE (department_id, name)
);

CREATE TABLE kpi_evaluations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id     UUID NOT NULL REFERENCES employees(id),
    kpi_id          INT NOT NULL REFERENCES master_kpi(id),
    score           INT NOT NULL,
    period          DATE NOT NULL,
    evaluation_date DATE NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    approver_id     UUID REFERENCES employees(id),
    created_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by      UUID REFERENCES users(id),
    updated_by      UUID REFERENCES users(id),
    CONSTRAINT uq_kpi_evaluations_employee_kpi_period UNIQUE (employee_id, kpi_id, period)
);
CREATE INDEX idx_kpi_evaluations_kpi_id ON kpi_evaluations (kpi_id);

CREATE TABLE payroll_components (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) UNIQUE NOT NULL,
    type        VARCHAR(20) NOT NULL CHECK (type IN ('allowance', 'deduction')),
    description VARCHAR(255) NULL,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by  UUID REFERENCES users(id),
    updated_by  UUID REFERENCES users(id)
);

CREATE TABLE payroll (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id   UUID REFERENCES employees(id),
    salary_date   DATE NOT NULL,
    basic_salary  NUMERIC(15, 2) NOT NULL,
    allowances    NUMERIC(15, 2) NOT NULL,
    deductions    NUMERIC(15, 2) NOT NULL,
    take_home_pay NUMERIC(15, 2) NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'paid')),
    approved_by   UUID NULL REFERENCES users(id),
    created_at    TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by    UUID REFERENCES users(id),
    updated_by    UUID REFERENCES users(id),
    CONSTRAINT uq_payroll_employee_salary_date UNIQUE (employee_id, salary_date)
);
CREATE INDEX idx_payroll_salary_date ON payroll (salary_date);

CREATE TABLE payroll_items (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payroll_id   UUID NOT NULL REFERENCES payroll(id) ON DELETE CASCADE,
    component_id INT NOT NULL REFERENCES payroll_components(id),
    amount       NUMERIC(15, 2) NOT NULL,
    created_at   TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_payroll_items_payroll_component UNIQUE (payroll_id, component_id)
);

CREATE TABLE notification_types (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(50) UNIQUE NOT NULL,
    description VARCHAR(255) NULL,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE notifications (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              UUID REFERENCES users(id),
    notification_type_id INT REFERENCES notification_types(id),
    message              TEXT NOT NULL,
    is_read              BOOLEAN DEFAULT FALSE,
    created_at           TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at           TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_notifications_user_id_is_read ON notifications (user_id, is_read);

CREATE TABLE audit_logs (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID REFERENCES users(id),
    action     VARCHAR(255) NOT NULL,
    table_name VARCHAR(100) NOT NULL,
    record_id  VARCHAR(50) NULL,
    old_data   JSONB NULL,
    new_data   JSONB NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_audit_logs_created_at ON audit_logs (created_at);
CREATE INDEX idx_audit_logs_table_name_record_id ON audit_logs (table_name, record_id);
CREATE INDEX idx_audit_logs_user_id ON audit_logs (user_id);

CREATE TABLE worker_jobs (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_name   VARCHAR(100) NOT NULL,
    status     VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'done', 'failed')),
    payload    JSONB NULL,
    result     JSONB NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_worker_jobs_status_created_at ON worker_jobs (status, created_at);

CREATE TABLE worker_job_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id      UUID REFERENCES worker_jobs(id),
    log_message TEXT NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE system_settings (
    id          SERIAL PRIMARY KEY,
    key         VARCHAR(100) UNIQUE NOT NULL,
    value       TEXT NULL,
    description VARCHAR(255) NULL,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

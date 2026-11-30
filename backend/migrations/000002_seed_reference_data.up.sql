-- Permission dipakai langsung oleh middleware RBAC (roles-permission-api.md).
INSERT INTO permissions (code) VALUES
    ('attendance.checkInOut'), ('attendance.create'), ('attendance.delete'), ('attendance.read'), ('attendance.update'),
    ('auditLog.read'),
    ('department.create'), ('department.delete'), ('department.read'), ('department.update'),
    ('employee.create'), ('employee.read'), ('employee.update'),
    ('holiday.create'), ('holiday.delete'), ('holiday.read'), ('holiday.update'),
    ('kpi.create'), ('kpi.delete'), ('kpi.read'), ('kpi.update'),
    ('kpiEvaluation.approve'), ('kpiEvaluation.create'), ('kpiEvaluation.delete'), ('kpiEvaluation.read'), ('kpiEvaluation.update'),
    ('leaveBalance.create'), ('leaveBalance.read'), ('leaveBalance.update'),
    ('leaveCalendar.read'),
    ('leaveRequest.approve'), ('leaveRequest.create'), ('leaveRequest.read'), ('leaveRequest.self'), ('leaveRequest.update'),
    ('masterLeave.create'), ('masterLeave.delete'), ('masterLeave.read'), ('masterLeave.update'),
    ('masterShift.create'), ('masterShift.delete'), ('masterShift.read'), ('masterShift.update'),
    ('notification.self'),
    ('payroll.approve'), ('payroll.create'), ('payroll.delete'), ('payroll.read'), ('payroll.self'), ('payroll.update'),
    ('payrollComponent.create'), ('payrollComponent.delete'), ('payrollComponent.read'), ('payrollComponent.update'),
    ('payrollItem.create'), ('payrollItem.delete'), ('payrollItem.read'), ('payrollItem.update'),
    ('permission.read'),
    ('role.create'), ('role.delete'), ('role.read'), ('role.update'),
    ('systemSetting.read'), ('systemSetting.update'),
    ('user.update'),
    ('workerJob.read'), ('workerJob.update'),
    ('workLocation.create'), ('workLocation.delete'), ('workLocation.read'), ('workLocation.update');

-- Notification type dipakai langsung oleh kode trigger (notification-api.md).
INSERT INTO notification_types (name) VALUES
    ('leave_request_submitted'), ('leave_request_approved'), ('leave_request_rejected'),
    ('kpi_evaluation_submitted'), ('kpi_evaluation_approved'), ('kpi_evaluation_rejected'),
    ('payroll_paid');

-- Role admin awal dengan semua permission.
INSERT INTO roles (name, description) VALUES ('admin', 'Administrator sistem');
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.name = 'admin';

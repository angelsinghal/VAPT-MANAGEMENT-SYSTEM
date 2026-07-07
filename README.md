# VAPT Management System Backend

This repository contains a production-grade Go backend for a VAPT management system built with Gin, GORM, PostgreSQL, JWT, RBAC, local file storage, and a background notification worker.

## What is implemented

### Core modules
- Authentication and authorization
- User management
- Audit task workflow
- Checklist management
- Evidence upload and download
- Report creation and report file generation
- Review workflow
- Dashboard summary
- Audit logging
- Notification queue and mailer integration

### Supported roles
- ADMIN
- AUDITOR
- REVIEWER

## Project structure

- cmd/server/main.go: application entrypoint
- config/: configuration loading and environment handling
- internal/controller/: HTTP controllers
- internal/dto/: request and response DTOs
- internal/middleware/: JWT auth, RBAC, request logging
- internal/model/: GORM models
- internal/repository/: persistence layer
- internal/routes/: route registration
- internal/service/: business logic
- pkg/jwt/: JWT handling
- pkg/logger/: logging
- pkg/storage/: local file storage
- pkg/mailer/: SMTP mailer abstraction
- docs/swagger.yaml: OpenAPI stub

## Database models

### User
- id
- name
- email
- password_hash
- role
- created_at
- updated_at

### AuditTask
- id
- title
- description
- target_application
- assigned_auditor_id
- assigned_reviewer_id
- status
- due_date
- created_by
- created_at
- updated_at

### Checklist
- id
- task_id
- title
- description
- status
- remarks

### Evidence
- id
- task_id
- filename
- file_path
- uploaded_by
- created_at

### Report
- id
- task_id
- summary
- findings
- recommendations
- generated_by
- created_at
- updated_at

### Review
- id
- report_id
- reviewer_id
- status
- comments
- reviewed_at
- created_at

### Notification
- id
- user_id
- event
- payload
- status
- retry_count
- created_at
- updated_at

### AuditLog
- id
- user_id
- action
- entity_type
- entity_id
- timestamp

## API endpoints

### Authentication
- POST /api/auth/login
- POST /api/auth/register

### Users (ADMIN only)
- GET /api/users
- POST /api/users
- PUT /api/users/:id
- DELETE /api/users/:id

### Tasks
- POST /api/tasks
- GET /api/tasks
- GET /api/tasks/:id
- POST /api/tasks/:id/assign-auditor
- POST /api/tasks/:id/assign-reviewer
- PUT /api/tasks/:id/status

### Checklists
- POST /api/tasks/:id/checklists
- GET /api/tasks/:id/checklists
- PUT /checklists/:id

### Evidence
- POST /api/tasks/:id/evidence
- GET /api/tasks/:id/evidence
- GET /api/evidence/:id/download
- DELETE /api/evidence/:id

### Reports
- POST /api/tasks/:id/reports
- GET /api/tasks/:id/reports
- PUT /api/reports/:id
- GET /api/reports/:id/download
- POST /api/reports/:id/submit

### Reviews
- POST /api/reports/:id/reviews
- GET /api/reports/:id/reviews
- POST /api/reviews/:id/approve
- POST /api/reviews/:id/reject
- POST /api/reviews/:id/request-changes

### Dashboard
- GET /api/dashboard/admin

### Audit logs
- GET /api/audit-logs

## Main flow

1. Admin creates a user and assigns an appropriate role.
2. Admin creates an audit task.
3. Admin assigns an auditor and a reviewer to the task.
4. The auditor works on the assigned task and uploads evidence.
5. The auditor or report generator creates a report for the task.
6. The report is stored and a fixed-format report file is generated.
7. The reviewer reviews the report and adds comments or requests changes.
8. Audit logs and notifications are written for important actions.

## Notification flow
- Important events enqueue notifications into the database.
- A background worker processes queued notifications.
- Emails are sent through SMTP using the configured mailer.
- Notifications retry up to 3 times before being marked failed.

## Report generation flow
- A report is created from task data and report content.
- A fixed-format report document is generated and stored under uploads/reports.
- The generated report can later be downloaded through the report download endpoint.

## Running locally
1. Start PostgreSQL and Redis.
2. Update configuration in config/config.yaml or environment variables.
3. Install Go and run:
   ```bash
   go run ./cmd/server
   ```

## Docker
```bash
docker compose up --build
```

## Default admin
- Email: admin@example.com
- Password: Admin@123

## Notes
- The mailer is currently SMTP-based and can be configured through environment variables or config/config.yaml.
- The report generator currently uses a fixed template structure and is ready to be extended with richer formatting later.

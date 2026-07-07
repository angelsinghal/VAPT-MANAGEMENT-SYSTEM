# API Documentation

## Overview
The VAPT Management System exposes a RESTful JSON API under the `/api` prefix. The server uses **Gin** for routing and **JWT** for authentication. All endpoints require a valid JWT token (except `/auth/login`).

---
### Authentication
| Method | Endpoint | Request Body | Response |
|--------|----------|--------------|----------|
| `POST` | `/api/auth/login` | `{ "email": "admin@example.com", "password": "Admin@123" }` | `{ "access_token": "<jwt>", "refresh_token": "<refresh>" }` |

The `access_token` must be sent as `Authorization: Bearer <jwt>` for protected routes.

---
### Users (Admin only)
| Method | Endpoint | Description | Sample Request | Sample Response |
|--------|----------|-------------|----------------|-----------------|
| `GET` | `/api/users` | List all users | _none_ | `[{"id":1,"name":"John","email":"john@example.com","role":"AUDITOR",...}]` |
| `POST` | `/api/users` | Create a new user (admin) | `{ "name": "Alice", "email": "alice@example.com", "role": "AUDITOR" }` | `{ "id": 2, "name": "Alice", "email": "alice@example.com", "role": "AUDITOR" }` |
| `PUT` | `/api/users/:id` | Update user fields | `{ "status": "INACTIVE" }` | Updated user object |
| `DELETE` | `/api/users/:id` | Delete a user | _none_ | `{ "message": "user deleted" }` |

---
### Tasks
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/tasks` | Create a new assessment task (admin) |
| `GET` | `/api/tasks` | List tasks (any authenticated user) |
| `GET` | `/api/tasks/:id` | Get task details |
| `PUT` | `/api/tasks/:id/status` | Update task status (auditor/reviewer) |
| `POST` | `/api/tasks/:id/assign-auditor` | Assign an auditor (admin) |
| `POST` | `/api/tasks/:id/assign-reviewer` | Assign a reviewer (admin) |

**Sample payload for creating a task**:
```json
{
  "title": "Web App Pen Test",
  "description": "Perform penetration testing on the new web application.",
  "priority": "HIGH",
  "due_date": "2026-08-01"
}
```
---
### Evidence (Auditor)
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/tasks/:id/evidence` | Upload a proof file (PDF/DOCX/PNG/JPG) |
| `GET` | `/api/tasks/:id/evidence` | List evidence items |
| `GET` | `/evidence/:id/download` | Download a specific proof |
| `DELETE` | `/evidence/:id` | Delete proof |

---
### Reports
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/tasks/:id/reports` | Create or update a textual report |
| `POST` | `/api/tasks/:id/reports` (multipart) | Upload a report file (PDF/DOCX) |
| `GET` | `/api/tasks/:id/reports` | List reports for a task |
| `PUT` | `/api/reports/:id` | Update report text |
| `GET` | `/api/reports/:id/download` | Download report file |
| `POST` | `/api/reports/:id/submit` | Submit report for reviewer approval |

---
### Reviews (Reviewer)
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/reports/:id/reviews` | Create a review record |
| `GET` | `/api/reports/:id/reviews` | List reviews for a report |
| `POST` | `/api/reviews/:id/approve` | Approve the report |
| `POST` | `/api/reviews/:id/reject` | Reject the report |
| `POST` | `/api/reviews/:id/request-changes` | Request changes with comments |

---
### Dashboard (Admin)
| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/dashboard/admin` | Overview statistics (tasks per status, user counts, etc.) |

---
### Audit Logs (Admin)
| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/audit-logs` | Retrieve chronological audit trail |

---
## Error Format
All error responses follow the structure:
```json
{ "error": "description of the problem" }
```

---
## Swagger / OpenAPI
An OpenAPI definition (`openapi.yaml`) is placed in the repository root and served at `/openapi.yaml`. You can view it with Swagger UI (`http://localhost:8081` if the optional UI container is started).

---
## How to Use
1. **Start the stack**:
   ```bash
   cp .env.example .env   # edit secrets if needed
   docker compose up --build -d
   ```
2. **Health check**: `curl http://localhost:8080/health`
3. **Login** to obtain JWT, then include it in the `Authorization` header for subsequent calls.
4. **Explore** the endpoints using the examples above or via Swagger UI.

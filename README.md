# School App — Sessions 12 & 13 (Go)

A Go + MySQL student-management application implementing the Session 12 relational CRUD/user-management work and Session 13 secure JSON API/security hardening.

## Features

- Relational `students` and `majors` tables with a foreign key and JOIN.
- Student create, read, update and admin-only delete.
- Login with bcrypt password hashes and server-side sessions.
- Admin/staff roles and admin-only user management.
- JSON API with strict decoding and meaningful HTTP status codes.
- CSRF tokens for state-changing web and API requests.
- Login rate limiting (5 failed attempts per minute per IP).
- 30-minute idle session expiry.
- Security headers, 1 MB request-body limit and HTTP server timeouts.
- Optional secure session cookies with `SECURE_COOKIES=1` behind HTTPS.

## Requirements

- Go 1.22+
- XAMPP with MySQL/MariaDB enabled
- VS Code or another editor
- Git

## 1. Database setup

1. Start **MySQL** in XAMPP.
2. Open `http://localhost/phpmyadmin`.
3. Select the **SQL** tab.
4. Open `schema.sql`, copy its contents and execute them.

The script creates `db_school`, `majors`, `students`, and `users` for a clean setup. It uses `CREATE TABLE IF NOT EXISTS` and sample inserts that avoid duplicating the sample NIM values.

**If you already have the earlier Session 11 `students` table with a text column named `major`, do not use `schema.sql` as a migration.** Back up the database first, then run `migrate_session12.sql` instead. That file follows the class migration and intentionally truncates student rows before replacing the old `major` text column with `major_id`.

Default local DSN:
`root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4&parseTime=true`

If your MySQL username/password/port differs, set `DB_DSN` before running the app.

## 2. Install dependencies

Open Command Prompt in this folder:

```bat
go mod tidy
```

## 3. Create the first admin

The first admin password is stored as a bcrypt hash. Do not put a plain-text password in the database.

The one-time utility is included at `cmd/seedadmin/main.go`. Run:

```bat
go run ./cmd/seedadmin
```

It creates `admin` / `admin123` with a bcrypt hash. After it succeeds, delete the temporary `cmd\\seedadmin` folder as the classroom module instructs. If the admin already exists, use that account or create another admin through the user-management page.

## 4. Run the app

From the project root:

```bat
go run .
```

Open `http://localhost:8080`.

Login for a newly seeded database:

- Username: `admin`
- Password: `admin123`

Change this demonstration password after first login by creating a new admin account and removing/retiring the default account if your instructor permits.

## 5. Main pages

- `/` — student dashboard
- `/create` — add student
- `/edit?id=1` — edit a student
- `/users` — admin-only user management
- `/api-demo` — browser-based JSON API demo

## 6. JSON API endpoints

| Method | Endpoint | Access | Success |
|---|---|---|---|
| POST | `/api/login` | Public | 200 |
| GET | `/api/me` | Logged in | 200 |
| POST | `/api/logout` | Logged in + CSRF | 204 |
| GET | `/api/majors` | Logged in | 200 |
| GET | `/api/students` | Logged in | 200 |
| GET | `/api/students/{id}` | Logged in | 200 |
| POST | `/api/students` | Logged in + CSRF | 201 |
| PUT | `/api/students/{id}` | Logged in + CSRF | 200 |
| DELETE | `/api/students/{id}` | Admin + CSRF | 204 |

The API login response includes `csrf_token`. Send it in the `X-CSRF-Token` header for every state-changing API request. The browser API demo page does this automatically.

### Example API login (Command Prompt)

```bat
curl -i -c cookies.txt -H "Content-Type: application/json" -d "{\"username\":\"admin\",\"password\":\"admin123\"}" http://localhost:8080/api/login
```

Copy `csrf_token` from the JSON response. Use it for a write request:

```bat
curl -i -b cookies.txt -H "Content-Type: application/json" -H "X-CSRF-Token: PASTE_TOKEN_HERE" -d "{\"nim\":\"5551\",\"name\":\"Example Student\",\"major_id\":1}" http://localhost:8080/api/students
```

## 7. GitHub submission

Create a **public** GitHub repository named `school-app-go` (or another suitable name). From this folder run:

```bat
git init
git add .
git commit -m "Complete Session 12 and 13 school app"
git branch -M main
git remote add origin https://github.com/YOUR-USERNAME/school-app-go.git
git push -u origin main
```

Replace `YOUR-USERNAME` with your GitHub username. Confirm the repository is public and that `go.mod`, Go source files, `schema.sql`, `README.md`, and `templates/` are visible online. Submit the repository's main URL on myITS Classroom.

## Testing checklist

- [ ] Visiting `/` while logged out redirects to `/login`.
- [ ] `admin` can log in and sees Users and Delete controls.
- [ ] Admin can add a staff account; its password is stored as a bcrypt hash.
- [ ] Duplicate usernames are rejected.
- [ ] Staff can view, add and edit students but cannot delete students or manage users.
- [ ] Student forms reject non-numeric NIM and missing name/major.
- [ ] `/api-demo` lists students and can add a student through the JSON API.
- [ ] Unauthenticated API requests return 401.
- [ ] Staff API delete requests return 403.
- [ ] Invalid JSON returns 400; invalid student data returns 422; missing IDs return 404.
- [ ] A write request without a CSRF token is rejected.
- [ ] Six failed login attempts trigger HTTP 429.
- [ ] Session expires after 30 minutes idle.
- [ ] `curl -I http://localhost:8080/login` shows security headers.

## Important notes

- Sessions and rate-limit counters are in memory and reset when the server restarts, matching the teaching module.
- The CSP retains `'unsafe-inline'` because the teaching templates use inline JavaScript; moving scripts to separate files is a suitable extension.
- For a real deployment, use HTTPS and set `SECURE_COOKIES=1`. Do not deploy the classroom default password.
- Never use string concatenation with user input in SQL. This project uses parameter placeholders.

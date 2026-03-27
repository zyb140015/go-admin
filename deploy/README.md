# Deploy Guide

## Backend

1. Copy project to `/opt/go-admin`
2. Create env file from `.env.example`
3. Build backend:

```bash
go build -o go-admin
```

4. Initialize admin data:

```bash
go run ./cmd/init_admin
```

5. Install systemd service:

```bash
sudo cp deploy/go-admin.service /etc/systemd/system/go-admin.service
sudo systemctl daemon-reload
sudo systemctl enable --now go-admin
```

### JWT auth

- `POST /login/password`: login with username and password, returns `token` and `refreshToken`
- `POST /login/refresh`: exchange a valid `refreshToken` for a new token pair
- Protected APIs must send `Authorization: Bearer <token>`
- `refreshToken` is only used for `/login/refresh`; it cannot access business APIs directly

Example refresh request:

```bash
curl -X POST http://127.0.0.1:8081/login/refresh \
  -H 'Content-Type: application/json' \
  -d '{"refreshToken":"your-refresh-token"}'
```

### Permission model

- Authentication is handled by JWT middleware
- Authorization is handled by route-group permission middleware
- Admin roles (`is_admin = 1`) bypass menu permission checks
- Non-admin users must have the matching menu permission for the API group they access

Current API group to menu mapping:

- `/user/*` -> `/system/user`
- `/user/profile*` -> `/system/profile`
- `/role/*` -> `/system/role`
- `/menu/list`, `/menu/add`, `/menu/detail/:id`, `/menu/edit`, `/menu/delete/:id` -> `/system/menu`
- `/log/*` -> `/system/log`
- `/menu/current` only requires login and returns the current user's authorized menu tree

### SMTP setup

Set these variables in `/opt/go-admin/.env` if you want profile email verification to work in production:

```bash
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=notice@example.com
SMTP_PASSWORD=your-smtp-password
SMTP_FROM=notice@example.com
SMTP_FROM_NAME=go-admin
```

Notes:
- Use a real SMTP account or provider-issued app password
- Port `587` is the default in this project
- If SMTP is not configured, profile email verification will fail with a clear error

## Frontend

1. Copy frontend to `/opt/go-admin-web`
2. Create `.env.production` from `.env.production.example`
3. Build frontend:

```bash
npm install
npm run build
```

## Docker Compose

This repo also provides a Docker Compose deployment entry at `deploy/docker-compose.yml`.

Expected directory layout on the server:

```text
/opt/go-admin
/opt/go-admin-web
```

Quick start:

1. Copy `deploy/docker-config.example` to `deploy/.env`
2. Update `JWT_SECRET` and MySQL passwords
3. Start services:

```bash
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
```

4. Initialize admin data once:

```bash
docker compose -f deploy/docker-compose.yml --env-file deploy/.env run --rm backend /app/init-admin
```

Or use the one-click script:

```bash
chmod +x deploy/docker-deploy.sh
./deploy/docker-deploy.sh deploy
```

Useful script commands:

```bash
./deploy/docker-deploy.sh up
./deploy/docker-deploy.sh init
./deploy/docker-deploy.sh logs
./deploy/docker-deploy.sh ps
./deploy/docker-deploy.sh down
```

One-click update publish from local machine:

```bash
chmod +x deploy/docker-update.sh
DEPLOY_HOST=xnyb.online DEPLOY_USER=ubuntu ./deploy/docker-update.sh
```

Notes:

- The script expects local sibling directories `go-admin` and `go-admin-web`
- It preserves `/opt/go-admin/deploy/.env` on the server
- It uploads both projects and runs `./deploy/docker-deploy.sh up` remotely

Current production layout:

- Docker frontend listens on `127.0.0.1:18080`
- Host Nginx terminates HTTPS for `xnyb.online`
- Host Nginx proxies traffic to the Docker frontend

Services started by Compose:

- `mysql`: MySQL 8.4 with a named data volume
- `backend`: go-admin API service
- `frontend`: Nginx serving the built frontend and proxying `/api` and `/uploads`

## Nginx

```bash
sudo cp deploy/nginx.conf /etc/nginx/conf.d/go-admin.conf
sudo nginx -t
sudo systemctl reload nginx
```

## Production checklist

- Change `JWT_SECRET` to a strong random value
- Configure MySQL credentials in `.env`
- Configure SMTP variables for email verification
- Run `go run ./cmd/init_admin` once after first deployment
- Make sure `/opt/go-admin/uploads` is writable by the service user
- Enable HTTPS in Nginx before public exposure
- Back up MySQL regularly
- Confirm `admin` password has been changed after first login

## MySQL backup

Run a manual backup:

```bash
chmod +x deploy/mysql-backup.sh
sudo ./deploy/mysql-backup.sh
```

Default backup location:

```text
/opt/backups/go-admin/mysql
```

Default retention:

- 7 days

Optional env overrides in `deploy/.env`:

```bash
BACKUP_DIR=/opt/backups/go-admin/mysql
BACKUP_RETENTION_DAYS=7
```

Systemd timer install:

```bash
sudo cp deploy/go-admin-backup.service /etc/systemd/system/
sudo cp deploy/go-admin-backup.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now go-admin-backup.timer
```

Check backup timer:

```bash
systemctl status go-admin-backup.timer
systemctl list-timers --all | grep go-admin-backup
```

## HTTPS

Current live domain:

- `https://xnyb.online`

Checks:

```bash
curl -I http://xnyb.online
curl -I https://xnyb.online
sudo systemctl status certbot.timer
sudo certbot renew --dry-run
```

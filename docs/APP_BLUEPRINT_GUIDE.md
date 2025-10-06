# Application Blueprint Guide

This guide shows you how to use the Flask app as a blueprint for deploying new Docker applications on your Proxmox homelab.

## Overview

Your Flask app follows a **standard pattern** that can be replicated for any Docker-based application:

```
Application Repository (GitHub)
├── Dockerfile                 # How to build the app
├── docker-compose.yml        # Services configuration
├── requirements.txt          # Dependencies (Python/Node/etc)
├── .env.example             # Environment template
└── app code/                # Your application
```

This pattern works for:
- ✅ Flask apps (Python)
- ✅ Django apps (Python)
- ✅ Express apps (Node.js)
- ✅ Spring Boot apps (Java)
- ✅ Any containerized application

## Flask App as Blueprint

Your current Flask app structure:

```
flaskApp/
├── Dockerfile               ← Build instructions
├── docker-compose.yml       ← Services (Flask + MySQL)
├── requirements.txt         ← Python dependencies
├── .env.example            ← Environment template
├── flaskw/                 ← Application code
│   ├── __init__.py
│   └── constants.py
└── .github/workflows/
    └── deploy.yml          ← GitHub Actions
```

**Key components that make it work:**

1. **Dockerfile** - Defines how to build the container
2. **docker-compose.yml** - Defines services and their configuration
3. **.env** - Environment variables (created by Ansible/GitHub Actions)
4. **Health endpoint** - `/health` for deployment verification

## Creating a New App from Blueprint

### Option 1: Clone Flask App (Fastest)

```bash
# Create new app based on Flask structure
cd ~/workspace
cp -r flaskApp myNewApp
cd myNewApp

# Clean up
rm -rf .git instance/ flaskw/__pycache__

# Initialize new repo
git init
git add .
git commit -m "Initial commit from Flask blueprint"

# Create GitHub repo and push
gh repo create myNewApp --private
git remote add origin git@github.com:yourusername/myNewApp.git
git push -u origin main
```

### Option 2: Start from Scratch with Same Pattern

**1. Create basic structure:**

```bash
mkdir -p ~/workspace/nodeApp
cd ~/workspace/nodeApp
```

**2. Create Dockerfile:**

```dockerfile
FROM node:18-alpine

WORKDIR /app

# Install dependencies
COPY package*.json ./
RUN npm install

# Copy app
COPY . .

EXPOSE 3000

CMD ["npm", "start"]
```

**3. Create docker-compose.yml:**

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "3000:3000"
    environment:
      - NODE_ENV=${NODE_ENV:-production}
      - DB_HOST=${DB_HOST:-db}
      - DB_USER=${DB_USER:-admin}
      - DB_PASSWORD=${DB_PASSWORD}
    depends_on:
      - db
    restart: unless-stopped

  db:
    image: postgres:15
    environment:
      POSTGRES_USER: ${DB_USER:-admin}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: ${DB_NAME:-app_db}
    volumes:
      - db_data:/var/lib/postgresql/data
    restart: unless-stopped

volumes:
  db_data:
```

**4. Create .env.example:**

```bash
NODE_ENV=production
DB_HOST=db
DB_USER=admin
DB_PASSWORD=your_password
DB_NAME=app_db
```

**5. Add health endpoint:**

```javascript
// app.js or server.js
app.get('/health', (req, res) => {
  res.json({ status: 'healthy' });
});
```

## Deploying New Apps with Ansible

### Method 1: Add to Existing Inventory

Edit `ansible/inventory/hosts.yml`:

```yaml
# Add new app group
node_apps:
  hosts:
    docker-host-1:    # Can use same or different host
  vars:
    github_repo: "yourusername/nodeApp"
    app_name: nodeApp
    app_port: 3000
    app_directory: /home/ubuntu/apps/nodeApp
    health_endpoint: /health
    env_template_file: node_app.env.j2  # Optional custom template

# Another app
django_apps:
  hosts:
    docker-host-2:    # Different host
  vars:
    github_repo: "yourusername/djangoApp"
    app_name: djangoApp
    app_port: 8000
    app_directory: /home/ubuntu/apps/djangoApp
```

### Method 2: Use Generic Deployment Playbook

```bash
cd ~/workspace/proxmox/ansible

# Deploy with generic playbook
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=node_apps"
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=django_apps"

# Override variables
ansible-playbook playbooks/deploy-docker-app.yml \
  -e "app_group=node_apps" \
  -e "deploy_branch=develop" \
  -e "force_rebuild=true" \
  -e "show_logs=true"
```

## Multiple Apps on Same VM

You can run multiple apps on the same VM by using different ports:

```yaml
docker_hosts:
  hosts:
    docker-host-1:
      ansible_host: 10.0.0.100

# Multiple apps on docker-host-1
flask_apps:
  hosts:
    docker-host-1:
  vars:
    app_port: 5001
    app_directory: /home/ubuntu/apps/flaskApp

node_apps:
  hosts:
    docker-host-1:
  vars:
    app_port: 3000
    app_directory: /home/ubuntu/apps/nodeApp

django_apps:
  hosts:
    docker-host-1:
  vars:
    app_port: 8000
    app_directory: /home/ubuntu/apps/djangoApp
```

**Update firewall:**

```yaml
# group_vars/all.yml
firewall_allowed_ports:
  - "22/tcp"    # SSH
  - "80/tcp"    # HTTP
  - "443/tcp"   # HTTPS
  - "3000/tcp"  # Node app
  - "5001/tcp"  # Flask app
  - "8000/tcp"  # Django app
```

## Multiple Apps on Different VMs

Create more VMs with Terraform:

```hcl
# terraform/terraform.tfvars
vm_count = 3  # Creates 3 VMs
```

Assign apps to different VMs:

```yaml
docker_hosts:
  hosts:
    docker-host-1:
      ansible_host: 10.0.0.100
    docker-host-2:
      ansible_host: 10.0.0.101
    docker-host-3:
      ansible_host: 10.0.0.102

flask_apps:
  hosts:
    docker-host-1:

node_apps:
  hosts:
    docker-host-2:

django_apps:
  hosts:
    docker-host-3:
```

## GitHub Actions for New Apps

### Copy Flask App Workflow

```bash
# In your new app repository
mkdir -p .github/workflows
cp ~/workspace/flaskApp/.github/workflows/deploy.yml .github/workflows/
```

Edit the workflow:

```yaml
name: Deploy Node App

on:
  push:
    branches:
      - main

jobs:
  deploy:
    runs-on: self-hosted  # Same runner or setup new one

    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Create .env file
        run: |
          cat > .env << EOF
          NODE_ENV=production
          DB_HOST=${{ secrets.DB_HOST }}
          DB_USER=${{ secrets.DB_USER }}
          DB_PASSWORD=${{ secrets.DB_PASSWORD }}
          DB_NAME=${{ secrets.DB_NAME }}
          EOF

      - name: Stop existing containers
        run: docker-compose down || true

      - name: Build and start containers
        run: docker-compose up -d --build

      - name: Check deployment status
        run: |
          sleep 5
          curl -f http://localhost:3000/health || exit 1

      - name: Show logs
        if: failure()
        run: docker-compose logs
```

## Environment Variables Pattern

All apps should follow this pattern:

1. **`.env.example`** - Committed to repo, shows required variables
2. **`.env`** - Created during deployment, contains actual secrets
3. **`.gitignore`** - Ensures `.env` is never committed

**Example .env.example:**

```bash
# Flask App
MYSQL_HOST=mysql
MYSQL_USER=admin
MYSQL_PASSWORD=changeme
MYSQL_DB=flask_db

# Node App
NODE_ENV=production
DB_HOST=postgres
DB_USER=admin
DB_PASSWORD=changeme

# Django App
DEBUG=False
SECRET_KEY=changeme
DATABASE_URL=postgresql://user:pass@db/dbname
```

## App Requirements Checklist

For an app to work with this blueprint:

- [ ] Has a `Dockerfile`
- [ ] Has a `docker-compose.yml`
- [ ] Has a health endpoint (e.g., `/health`)
- [ ] Uses `.env` for configuration
- [ ] Exposes a single port
- [ ] Can run with `docker compose up -d`
- [ ] Logs to stdout/stderr
- [ ] Gracefully handles `docker compose down`

## Common App Patterns

### Python Flask/Django

```dockerfile
FROM python:3.9-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt
COPY . .
CMD ["python", "app.py"]
```

### Node.js/Express

```dockerfile
FROM node:18-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
CMD ["npm", "start"]
```

### Go

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN go build -o app

FROM alpine:latest
COPY --from=builder /app/app /app
CMD ["/app"]
```

### Rust

```dockerfile
FROM rust:1.70 AS builder
WORKDIR /app
COPY Cargo.* ./
COPY src ./src
RUN cargo build --release

FROM debian:bullseye-slim
COPY --from=builder /app/target/release/app /app
CMD ["/app"]
```

## Database Options

### MySQL (like Flask app)

```yaml
services:
  db:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: ${MYSQL_ROOT_PASSWORD}
      MYSQL_DATABASE: ${MYSQL_DB}
      MYSQL_USER: ${MYSQL_USER}
      MYSQL_PASSWORD: ${MYSQL_PASSWORD}
    volumes:
      - db_data:/var/lib/mysql
```

### PostgreSQL

```yaml
services:
  db:
    image: postgres:15
    environment:
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: ${DB_NAME}
    volumes:
      - db_data:/var/lib/postgresql/data
```

### MongoDB

```yaml
services:
  db:
    image: mongo:7
    environment:
      MONGO_INITDB_ROOT_USERNAME: ${MONGO_USER}
      MONGO_INITDB_ROOT_PASSWORD: ${MONGO_PASSWORD}
    volumes:
      - db_data:/data/db
```

### Redis

```yaml
services:
  redis:
    image: redis:7-alpine
    command: redis-server --requirepass ${REDIS_PASSWORD}
    volumes:
      - redis_data:/data
```

## Full Stack Example

```yaml
version: '3.8'

services:
  # Frontend (React/Vue/Angular)
  frontend:
    build: ./frontend
    ports:
      - "3000:3000"
    environment:
      - API_URL=http://backend:5000
    depends_on:
      - backend

  # Backend (Flask/Django/Express)
  backend:
    build: ./backend
    ports:
      - "5000:5000"
    environment:
      - DB_HOST=postgres
      - REDIS_HOST=redis
    depends_on:
      - postgres
      - redis

  # Database
  postgres:
    image: postgres:15
    environment:
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - db_data:/var/lib/postgresql/data

  # Cache
  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data

volumes:
  db_data:
  redis_data:
```

## Testing New Apps Locally

Before deploying to Proxmox:

```bash
# Test locally
cd ~/workspace/myNewApp
cp .env.example .env
# Edit .env with test values

docker compose up -d
curl http://localhost:PORT/health
docker compose logs -f

# Clean up
docker compose down
```

## Deployment Workflow Summary

1. **Create app** following blueprint pattern
2. **Add to Ansible inventory** with unique name, port, directory
3. **Deploy** with `ansible-playbook playbooks/deploy-docker-app.yml`
4. **Setup GitHub Actions** workflow (copy from Flask app)
5. **Push to GitHub** - auto-deploys!

## Quick Reference

### Deploy existing app
```bash
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=YOUR_APP_GROUP"
```

### Force rebuild
```bash
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=YOUR_APP_GROUP force_rebuild=true"
```

### Deploy to specific branch
```bash
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=YOUR_APP_GROUP deploy_branch=develop"
```

### Show logs during deployment
```bash
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=YOUR_APP_GROUP show_logs=true"
```

## Next Steps

1. Use Flask app as reference
2. Create new app following same pattern
3. Add to Ansible inventory
4. Deploy with playbook
5. Setup GitHub Actions for auto-deploy

Your Flask app is now the **blueprint** for all future apps! 🎯

# Deployment Overview - GitHub Actions First!

## Quick Answer

✅ **YES! GitHub Actions is maintained as the primary deployment method.**

Your current Flask app workflow is **the blueprint** for all future apps.

---

## What Each Tool Does

### Terraform = Create VMs
```bash
terraform apply
# Creates: VM with Ubuntu
# Runs: Once per VM
```

### Ansible = Setup VMs
```bash
ansible-playbook playbooks/01-initial-setup.yml  # Security, firewall
ansible-playbook playbooks/02-install-docker.yml  # Docker install
ansible-playbook playbooks/03-setup-github-runner.yml  # Runner install
# Runs: Once per VM (or when updating infrastructure)
```

### GitHub Actions = Deploy Apps
```bash
git push origin main
# Triggers: Automatic deployment
# Runs: Every push to main
# Where: On self-hosted runner (Proxmox VM)
```

---

## Complete Flow Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                     INITIAL SETUP (Once)                        │
└─────────────────────────────────────────────────────────────────┘

Step 1: Create VM
┌──────────────┐
│  Terraform   │ → terraform apply
└──────────────┘
       ↓
   Proxmox VM Created (10.0.0.100)


Step 2: Configure VM
┌──────────────┐
│   Ansible    │ → ansible-playbook playbooks/01-initial-setup.yml
└──────────────┘ → ansible-playbook playbooks/02-install-docker.yml
       ↓
   VM Ready (Docker installed, firewall configured)


Step 3: Install GitHub Runner
┌──────────────┐
│   Ansible    │ → ansible-playbook playbooks/03-setup-github-runner.yml
└──────────────┘
       ↓
   GitHub Runner Installed & Running


┌─────────────────────────────────────────────────────────────────┐
│               CONTINUOUS DEPLOYMENT (Every Push)                │
└─────────────────────────────────────────────────────────────────┘

Developer writes code
       ↓
┌──────────────┐
│  git push    │ → push to GitHub
└──────────────┘
       ↓
┌──────────────┐
│   GitHub     │ → Detects push to main
│  Repository  │
└──────────────┘
       ↓
┌──────────────┐
│   GitHub     │ → Triggers workflow
│   Actions    │ → .github/workflows/deploy.yml
└──────────────┘
       ↓
┌──────────────┐
│ Self-Hosted  │ → Executes on Proxmox VM
│   Runner     │ → docker-compose up -d --build
└──────────────┘
       ↓
   Application Deployed! ✅
```

---

## Your Flask App - The Blueprint

### Current Structure
```
flaskApp/
├── Dockerfile
├── docker-compose.yml
├── requirements.txt
├── .env.example
├── flaskw/
│   ├── __init__.py
│   └── constants.py
└── .github/workflows/
    └── deploy.yml  ← THIS IS YOUR DEPLOYMENT METHOD
```

### How It Deploys

```yaml
# .github/workflows/deploy.yml
name: Deploy to Personal Computer

on:
  push:
    branches:
      - main  # ← Triggers on push to main

jobs:
  deploy:
    runs-on: self-hosted  # ← Runs on Proxmox VM

    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Create .env file
        run: |
          cat > .env << EOF
          MYSQL_HOST=${{ secrets.MYSQL_HOST }}
          MYSQL_USER=${{ secrets.MYSQL_USER }}
          MYSQL_PASSWORD=${{ secrets.MYSQL_PASSWORD }}
          MYSQL_DB=${{ secrets.MYSQL_DB }}
          EOF

      - name: Stop existing containers
        run: docker-compose down || true

      - name: Build and start containers
        run: docker-compose up -d --build

      - name: Check deployment status
        run: curl -f http://localhost:5001/health
```

**This is perfect! Keep using this for all apps!**

---

## Adding a New App (e.g., Node.js)

### Step 1: Create App with Same Pattern

```
nodeApp/
├── Dockerfile
├── docker-compose.yml
├── package.json
├── .env.example
├── server.js
└── .github/workflows/
    └── deploy.yml  ← Copy from Flask app!
```

### Step 2: Copy Workflow File

```bash
# In your new app repo
mkdir -p .github/workflows
cp ~/workspace/flaskApp/.github/workflows/deploy.yml .github/workflows/
```

### Step 3: Modify for Your App

```yaml
# .github/workflows/deploy.yml (modify these lines)
- name: Create .env file
  run: |
    cat > .env << EOF
    NODE_ENV=production
    DB_HOST=${{ secrets.DB_HOST }}
    DB_PASSWORD=${{ secrets.DB_PASSWORD }}
    EOF

- name: Check deployment status
  run: curl -f http://localhost:3000/health  # ← Change port
```

### Step 4: Configure GitHub Secrets

Add secrets in: `https://github.com/yourusername/nodeApp/settings/secrets/actions`

### Step 5: Push to GitHub

```bash
git add .
git commit -m "Initial commit"
git push origin main
```

**Done! Auto-deploys on every push!** ✅

---

## Multiple Apps on Same VM

### One Runner, Multiple Apps

```
Proxmox VM (10.0.0.100)
├── GitHub Runner (shared)
├── /home/ubuntu/apps/flaskApp  (port 5001)
├── /home/ubuntu/apps/nodeApp   (port 3000)
└── /home/ubuntu/apps/djangoApp (port 8000)
```

**How it works:**

1. **Setup runner once:**
```bash
ansible-playbook playbooks/03-setup-github-runner.yml
```

2. **Each app has its own workflow:**
```
flaskApp/.github/workflows/deploy.yml  → runs on: self-hosted
nodeApp/.github/workflows/deploy.yml   → runs on: self-hosted
djangoApp/.github/workflows/deploy.yml → runs on: self-hosted
```

3. **They all share the runner but deploy to different directories:**
```yaml
# Flask app
- name: Deploy
  run: |
    cd /home/ubuntu/apps/flaskApp  # ← Different directory
    docker-compose up -d

# Node app
- name: Deploy
  run: |
    cd /home/ubuntu/apps/nodeApp  # ← Different directory
    docker-compose up -d
```

4. **Different ports, no conflicts:**
- Flask: http://10.0.0.100:5001
- Node: http://10.0.0.100:3000
- Django: http://10.0.0.100:8000

---

## Multiple Apps on Different VMs

### Multiple Runners, One Per VM

```
Proxmox VM 1 (10.0.0.100)
├── GitHub Runner 1
└── flaskApp (port 5001)

Proxmox VM 2 (10.0.0.101)
├── GitHub Runner 2
└── nodeApp (port 3000)

Proxmox VM 3 (10.0.0.102)
├── GitHub Runner 3
└── djangoApp (port 8000)
```

**How it works:**

1. **Setup runner on each VM:**
```bash
ansible-playbook playbooks/03-setup-github-runner.yml -l docker-host-1
ansible-playbook playbooks/03-setup-github-runner.yml -l docker-host-2
ansible-playbook playbooks/03-setup-github-runner.yml -l docker-host-3
```

2. **Use labels to route deployments:**
```yaml
# Inventory: ansible/inventory/hosts.yml
docker_hosts:
  hosts:
    docker-host-1:
      runner_labels: "self-hosted,linux,flask"
    docker-host-2:
      runner_labels: "self-hosted,linux,node"
    docker-host-3:
      runner_labels: "self-hosted,linux,django"
```

3. **Workflows specify labels:**
```yaml
# Flask app workflow
runs-on: [self-hosted, flask]  # ← Only runs on docker-host-1

# Node app workflow
runs-on: [self-hosted, node]   # ← Only runs on docker-host-2

# Django app workflow
runs-on: [self-hosted, django] # ← Only runs on docker-host-3
```

---

## When to Use Ansible Playbooks

### Ansible is for Setup, Not Deployment

**DO use Ansible for:**

✅ **Initial VM setup**
```bash
ansible-playbook playbooks/01-initial-setup.yml
```

✅ **Installing Docker**
```bash
ansible-playbook playbooks/02-install-docker.yml
```

✅ **Installing GitHub runner**
```bash
ansible-playbook playbooks/03-setup-github-runner.yml
```

✅ **System maintenance**
```bash
ansible-playbook playbooks/99-maintenance.yml
```

✅ **Emergency deployments** (if GitHub is down)
```bash
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=flask_apps"
```

**DON'T use Ansible for:**

❌ Regular app deployments (use GitHub Actions)
❌ Per-commit deployments (use GitHub Actions)
❌ Developer workflow (use GitHub Actions)

---

## Comparison Table

| Task | Method | When | How Often |
|------|--------|------|-----------|
| Create VM | Terraform | Initial setup | Once per VM |
| Install Docker | Ansible | Initial setup | Once per VM |
| Setup Runner | Ansible | Initial setup | Once per VM |
| **Deploy App** | **GitHub Actions** | **Development** | **Every push** |
| System Updates | Ansible | Maintenance | Weekly/Monthly |
| Infrastructure Changes | Ansible | As needed | Rare |

---

## Summary

### What You Have Now

✅ **GitHub Actions** - Your deployment method (unchanged)
✅ **Terraform** - Creates VMs
✅ **Ansible** - Setups VMs and installs runners
✅ **Flask app** - Blueprint for future apps

### How to Add New Apps

1. Create app following Flask pattern
2. Copy `.github/workflows/deploy.yml` from Flask
3. Modify for your app (port, env vars)
4. Push to GitHub
5. Auto-deploys! ✅

### Key Points

- ✅ **GitHub Actions is maintained as the primary deployment**
- ✅ **Ansible is for infrastructure setup only**
- ✅ **Your current Flask workflow is perfect - don't change it**
- ✅ **Copy Flask workflow to all new apps**
- ✅ **Push to deploy - fully automated**

**Your paradigm is correct and enhanced!** 🚀

---

## Quick Reference

### Deploy Flask App
```bash
git push origin main  # Auto-deploys via GitHub Actions
```

### Setup New VM for New App
```bash
# One-time setup
terraform apply
ansible-playbook playbooks/01-initial-setup.yml
ansible-playbook playbooks/02-install-docker.yml
ansible-playbook playbooks/03-setup-github-runner.yml

# Then just push code
git push origin main  # Auto-deploys!
```

### Manual Deployment (Emergency Only)
```bash
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=flask_apps"
```

### System Maintenance
```bash
ansible-playbook playbooks/99-maintenance.yml
```

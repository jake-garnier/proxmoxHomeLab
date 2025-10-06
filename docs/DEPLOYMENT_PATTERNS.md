# Deployment Patterns - GitHub Actions vs Ansible

## TL;DR

✅ **GitHub Actions is the primary deployment method** (recommended)
✅ **Ansible is for initial setup and infrastructure management**
✅ **Both can coexist - use what makes sense for your workflow**

---

## Pattern 1: GitHub Actions Deployment (Recommended)

**This is your current Flask app pattern and should be used for all apps.**

### How It Works

```
Developer
  ↓ git push
GitHub Repository
  ↓ triggers
Self-Hosted Runner (on Proxmox VM)
  ↓ executes
docker compose up -d --build
  ↓
Application Deployed
```

### Workflow File

```yaml
# .github/workflows/deploy.yml (in your app repo)
name: Deploy to Proxmox

on:
  push:
    branches:
      - main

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
        run: |
          sleep 5
          curl -f http://localhost:5001/health || exit 1

      - name: Show logs
        if: failure()
        run: docker-compose logs
```

### Pros

✅ **Automatic** - Deploys on every push
✅ **Fast** - No SSH overhead, runs locally on VM
✅ **Simple** - Standard GitHub Actions workflow
✅ **Integrated** - CI/CD in one place
✅ **Per-app control** - Each app has its own workflow
✅ **GitHub UI** - View deployments in GitHub interface
✅ **Secrets management** - GitHub handles secrets
✅ **Rollback** - Easy to revert commits

### Cons

❌ Requires self-hosted runner per app/VM
❌ Runner management overhead
❌ Each app needs its own workflow file

### When to Use

- ✅ Single app deployments
- ✅ Per-app deployment control
- ✅ Development workflow integration
- ✅ Team collaboration via GitHub
- ✅ **Your Flask app pattern** ← Use this!

---

## Pattern 2: Ansible Deployment (Alternative/Advanced)

**Use for manual deployments, multi-app orchestration, or infrastructure updates.**

### How It Works

```
Developer/Operator
  ↓ ansible-playbook
Ansible Control Machine (your computer)
  ↓ SSH
Proxmox VM
  ↓ executes
docker compose up -d --build
  ↓
Application Deployed
```

### Playbook Execution

```bash
# Deploy specific app
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=flask_apps"

# Deploy all apps
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=all"

# Deploy with overrides
ansible-playbook playbooks/deploy-docker-app.yml \
  -e "app_group=flask_apps" \
  -e "deploy_branch=develop" \
  -e "force_rebuild=true"
```

### Pros

✅ **Centralized** - One place to manage all deployments
✅ **No runners needed** - Uses SSH
✅ **Orchestration** - Deploy multiple apps at once
✅ **Infrastructure updates** - Update system + apps together
✅ **Manual control** - Deploy when you choose

### Cons

❌ Not automatic - Must run manually
❌ Requires SSH access
❌ Slower for single deployments
❌ Not integrated with git workflow

### When to Use

- ✅ Initial app deployment
- ✅ Manual deployments
- ✅ Multi-app orchestration
- ✅ Infrastructure changes + app deployment
- ✅ Disaster recovery
- ✅ Deploying to multiple environments at once

---

## Pattern 3: Hybrid (Best of Both Worlds)

**Combine GitHub Actions for development + Ansible for infrastructure.**

### Setup Phase (Ansible)

```bash
# One-time VM setup
ansible-playbook playbooks/01-initial-setup.yml
ansible-playbook playbooks/02-install-docker.yml
ansible-playbook playbooks/03-setup-github-runner.yml

# Infrastructure updates (periodic)
ansible-playbook playbooks/99-maintenance.yml
```

### Development Phase (GitHub Actions)

```bash
# Developers just push code
git push origin main

# GitHub Actions deploys automatically
# (No Ansible needed)
```

### Benefits

✅ **Ansible** = Infrastructure management
✅ **GitHub Actions** = Application deployment
✅ **Clear separation** of concerns
✅ **Automatic** deployments for developers
✅ **Manual** infrastructure updates when needed

---

## Recommendation for Your Setup

### Flask App (Current) ✅

**Keep using GitHub Actions!**

```yaml
# flaskApp/.github/workflows/deploy.yml
on:
  push:
    branches:
      - main
jobs:
  deploy:
    runs-on: self-hosted
```

### Future Apps (Node, Django, etc.)

**Use the same GitHub Actions pattern:**

1. **Setup runner** (once per VM):
```bash
ansible-playbook playbooks/03-setup-github-runner.yml
```

2. **Copy workflow** to new app:
```bash
# In your new app repo
mkdir -p .github/workflows
cp ~/workspace/flaskApp/.github/workflows/deploy.yml .github/workflows/
```

3. **Modify for your app**:
```yaml
# Update port, health endpoint, etc.
- name: Check deployment status
  run: curl -f http://localhost:3000/health  # Node app port
```

4. **Push to GitHub** - auto deploys!

---

## Multiple Apps with GitHub Actions

### Option A: One Runner, Multiple Apps

```yaml
# Setup ONE runner on VM
ansible-playbook playbooks/03-setup-github-runner.yml

# Each app has its own workflow
flaskApp/.github/workflows/deploy.yml   → runs on same runner
nodeApp/.github/workflows/deploy.yml    → runs on same runner
djangoApp/.github/workflows/deploy.yml  → runs on same runner
```

**How it works:**
- Apps deploy to different directories
- Use different ports
- Share same VM and runner

### Option B: Multiple Runners (Different VMs)

```yaml
# Setup runners on different VMs
ansible-playbook playbooks/03-setup-github-runner.yml -l docker-host-1
ansible-playbook playbooks/03-setup-github-runner.yml -l docker-host-2

# Apps use different runners
flaskApp workflow  → runs on docker-host-1 runner
nodeApp workflow   → runs on docker-host-2 runner
```

### Option C: Labels for Routing

```yaml
# Setup runner with labels
runner_labels: "self-hosted,linux,x64,docker,flask"

# In workflow, specify labels
jobs:
  deploy:
    runs-on: [self-hosted, flask]  # Only runs on flask-labeled runner
```

---

## When to Use Ansible Playbooks

### Use Ansible for:

**Infrastructure Setup:**
```bash
ansible-playbook playbooks/01-initial-setup.yml
ansible-playbook playbooks/02-install-docker.yml
ansible-playbook playbooks/03-setup-github-runner.yml
```

**System Maintenance:**
```bash
ansible-playbook playbooks/99-maintenance.yml
```

**Emergency Deployments:**
```bash
# If GitHub is down or runner is broken
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=flask_apps"
```

**Multi-Environment Deploys:**
```bash
# Deploy to all environments at once
ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=all"
```

### Don't Use Ansible for:

❌ Regular application deployments (use GitHub Actions)
❌ Per-commit deployments (use GitHub Actions)
❌ Developer workflow (use GitHub Actions)

---

## Complete Workflow Example

### Initial Setup (Do Once)

```bash
# 1. Create VM
cd terraform
terraform apply

# 2. Configure VM
cd ../ansible
ansible-playbook playbooks/01-initial-setup.yml
ansible-playbook playbooks/02-install-docker.yml

# 3. Setup GitHub runner
ansible-playbook playbooks/03-setup-github-runner.yml
# (Enter runner token when prompted)
```

### Daily Development (Developers)

```bash
# 1. Write code
vim app.py

# 2. Commit and push
git add .
git commit -m "New feature"
git push origin main

# 3. Done! GitHub Actions deploys automatically
```

### Maintenance (Operators)

```bash
# Weekly/monthly system updates
ansible-playbook playbooks/99-maintenance.yml

# Infrastructure changes
ansible-playbook playbooks/01-initial-setup.yml
```

---

## Summary

| Task | Method | Frequency |
|------|--------|-----------|
| Create VM | Terraform | Once |
| Setup VM | Ansible | Once |
| Install Docker | Ansible | Once |
| Install Runner | Ansible | Once per VM |
| Deploy App | **GitHub Actions** | **Every push** |
| System Updates | Ansible | Weekly/Monthly |
| Emergency Deploy | Ansible | As needed |

**Bottom line:**
- ✅ **GitHub Actions = Your deployment method**
- ✅ **Ansible = Infrastructure setup & maintenance**
- ✅ **Keep your current Flask app workflow**
- ✅ **Replicate it for new apps**

---

## Blueprint Pattern + GitHub Actions

### Flask App Template

Every new app follows this pattern:

```
myApp/
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── app code/
└── .github/workflows/
    └── deploy.yml  ← GitHub Actions (copy from Flask)
```

### Deployment Flow

```
1. Create app with blueprint structure
2. Setup runner on VM (Ansible, once)
3. Add workflow file (copy from Flask)
4. Push to GitHub
5. Auto-deploys! ✅
```

---

## Examples

### Example 1: Flask App (Current)

**Setup:**
```bash
ansible-playbook playbooks/03-setup-github-runner.yml
```

**Workflow:**
```yaml
runs-on: self-hosted
```

**Deploy:**
```bash
git push  # Auto-deploys via GitHub Actions
```

### Example 2: Add Node App

**Setup:** (Uses existing runner from Flask)
```bash
# No setup needed if using same VM
```

**Workflow:**
```yaml
# nodeApp/.github/workflows/deploy.yml
runs-on: self-hosted  # Same runner
# Update port to 3000
```

**Deploy:**
```bash
git push  # Auto-deploys via GitHub Actions
```

### Example 3: Add Django App on New VM

**Setup:**
```bash
# Create new VM
terraform apply

# Setup new VM + runner
ansible-playbook playbooks/01-initial-setup.yml -l docker-host-2
ansible-playbook playbooks/02-install-docker.yml -l docker-host-2
ansible-playbook playbooks/03-setup-github-runner.yml -l docker-host-2
```

**Workflow:**
```yaml
# djangoApp/.github/workflows/deploy.yml
runs-on: self-hosted  # New runner on docker-host-2
```

**Deploy:**
```bash
git push  # Auto-deploys via GitHub Actions
```

---

## Key Takeaways

1. ✅ **GitHub Actions is your primary deployment method**
2. ✅ **Ansible is for VM setup and infrastructure**
3. ✅ **Flask app workflow is the blueprint**
4. ✅ **Copy workflow to new apps**
5. ✅ **Push to deploy - no manual intervention**

**Your current paradigm is perfect - don't change it!** 🚀

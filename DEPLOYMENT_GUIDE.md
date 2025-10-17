# Complete Deployment Guide

This guide walks through deploying a new application to your homelab infrastructure.

## Prerequisites

- Proxmox VE server running (see .secrets for PROXMOX_HOST)
- Proxmox API token configured
- SSH public key: `~/.ssh/id_rsa.pub`
- GitHub account

## Important Notes

**Automated VM Setup:** The Proxmox template (VM 9000) is configured with cloud-init to automatically:
- Install and enable qemu-guest-agent
- Enable SSH password authentication
- Configure the VM user account with the password from terraform.tfvars

This means VMs are ready for Ansible immediately after creation - no manual console access required!

## Quick Reference

**Existing VMs:**
- `docker-host-1` (VM 101): See .secrets (FLASKAPP_VM_IP) - flaskApp
- `portfolio-host` (VM 100): See .secrets (PORTFOLIO_VM_IP) - portfolioWebsite

**Credentials:** (See [SECRETS.md](SECRETS.md))
- VM username: `ubuntu`
- VM password: See `.secrets` file
- Proxmox root password: See `.secrets` file

---

## Step 1: Create Application Code

### 1.1 Create Application Directory

```bash
cd /home/you/workspace
mkdir myapp
cd myapp
git init
```

### 1.2 Create Flask Application

**myapp/app/__init__.py:**
```python
from flask import Flask
import os

app = Flask(__name__)

@app.route('/')
def index():
    return 'Hello from MyApp!'

@app.route('/health')
def health():
    return {'status': 'healthy'}, 200

if __name__ == '__main__':
    port = int(os.getenv('PORT', 5000))
    app.run(host='0.0.0.0', port=port)
```

**myapp/requirements.txt:**
```
Flask==3.0.0
```

**myapp/Dockerfile:**
```dockerfile
FROM python:3.9-slim

WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY . .

ENV FLASK_APP=app
ENV PORT=5000

CMD ["python", "-m", "flask", "run", "--host=0.0.0.0", "--port=5000"]
```

**myapp/docker-compose.yml:**
```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "5000:5000"
    environment:
      - PORT=5000
    restart: unless-stopped
```

### 1.3 Create GitHub Actions Workflow

**myapp/.github/workflows/deploy.yml:**
```yaml
name: Deploy to Homelab

on:
  push:
    branches: [ main ]

jobs:
  deploy:
    runs-on: self-hosted

    steps:
      - uses: actions/checkout@v3

      - name: Deploy application
        run: |
          docker-compose down || true
          docker-compose up -d --build

      - name: Check deployment
        run: |
          sleep 5
          curl -f http://localhost:5000/health || exit 1
```

### 1.4 Create .gitignore

```
__pycache__/
*.pyc
.env
*.swp
.DS_Store
```

---

## Step 2: Create Terraform Configuration

### 2.1 Create Terraform Directory

```bash
cd /home/you/workspace/proxmox
cp -r terraform-portfolio terraform-myapp
cd terraform-myapp
```

### 2.2 Update terraform.tfvars

**File: terraform-myapp/terraform.tfvars**

Update these values:
```hcl
# VM Configuration
vm_cores              = 2
vm_memory             = 16384  # 16GB
disk_size             = "40G"

# Cloud-init Configuration
vm_user               = "ubuntu"
vm_password           = "YOUR_PASSWORD_HERE"  # See .secrets file
```

Change the resource name in `main.tf`:
```hcl
resource "proxmox_virtual_environment_vm" "myapp_host" {
  name = "myapp-host"
  # ... rest of config
}
```

### 2.3 Initialize and Apply Terraform

```bash
cd /home/you/workspace/proxmox/terraform-myapp
terraform init
terraform apply
```

**Note the VM IP address from the output.**

---

## Step 3: Configure Ansible Inventory

### 3.1 Update Ansible Inventory

**File: /home/you/workspace/proxmox/ansible/inventory/hosts.yml**

Add your application group:
```yaml
myapp_hosts:
  hosts:
    myapp-host:
      ansible_host: <VM_IP_FROM_TERRAFORM>  # Use IP from terraform output
  vars:
    docker_compose_version: "2.23.0"
    docker_users:
      - ubuntu
    github_repo: "YOUR_USERNAME/myapp"
    runner_name: "myapp-runner-1"
    runner_labels: "self-hosted,linux,x64,docker"
    runner_work_dir: "/home/ubuntu/actions-runner/_work"
    app_name: myapp
    app_port: 5000
    app_directory: /home/ubuntu/apps/myapp
```

### 3.2 Update Ansible Playbooks to Include New VM Group

**IMPORTANT:** After adding your new VM group to `hosts.yml`, you need to update the Ansible playbooks to target your new group.

**File: /home/you/workspace/proxmox/ansible/playbooks/vm-01-initial-setup.yml**

Update the `hosts:` line to include your new group:
```yaml
- name: Initial Server Setup
  hosts: docker_hosts,portfolio_hosts,reverse_proxy_hosts,myapp_hosts  # Add myapp_hosts
  become: true
```

**File: /home/you/workspace/proxmox/ansible/playbooks/vm-02-install-docker.yml**

Update the `hosts:` line to include your new group:
```yaml
- name: Install Docker
  hosts: docker_hosts,portfolio_hosts,reverse_proxy_hosts,myapp_hosts  # Add myapp_hosts
  become: true
```

**File: /home/you/workspace/proxmox/ansible/playbooks/vm-03-setup-github-runner.yml**

Update the `hosts:` line to include your new group:
```yaml
- name: Setup GitHub Actions Self-Hosted Runner
  hosts: docker_hosts,portfolio_hosts,reverse_proxy_hosts,myapp_hosts  # Add myapp_hosts
  become: true
  gather_facts: true
```

Without these updates, running the playbooks with `--limit myapp-host` will fail with "skipping: no hosts matched".

### 3.3 Wait for VM to Boot

**Note:** SSH password authentication and qemu-guest-agent are now automatically configured via cloud-init! No manual setup required.

Wait ~60 seconds for the VM to fully boot and cloud-init to complete. Cloud-init will automatically:
- Enable SSH password authentication
- Install and start qemu-guest-agent
- Configure the VM user account

You can verify the VM is ready by checking SSH access:
```bash
ssh ubuntu@<VM_IP>  # Use password from .secrets file
```

---

## Step 4: Run Ansible Playbooks

```bash
cd /home/you/workspace/proxmox/ansible

# 1. Initial setup (packages, firewall, fail2ban)
ansible-playbook playbooks/vm-01-initial-setup.yml -i inventory/hosts.yml --limit myapp-host --ask-pass
# Password: See .secrets file (VM_PASSWORD)

# 2. Install Docker
ansible-playbook playbooks/vm-02-install-docker.yml -i inventory/hosts.yml --limit myapp-host --ask-pass
# Password: See .secrets file (VM_PASSWORD)
```

---

## Step 5: Setup GitHub Repository and Runner

### 5.1 Create GitHub Repository

1. Go to https://github.com/new
2. Repository name: `myapp`
3. Visibility: Private or Public
4. Click "Create repository"

### 5.2 Push Code to GitHub

```bash
cd /home/you/workspace/myapp
git add .
git commit -m "Initial commit"
git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/myapp.git
git push -u origin main
```

### 5.3 Get GitHub Runner Token

1. Go to: https://github.com/YOUR_USERNAME/myapp/settings/actions/runners/new
2. Copy the token from the configuration command (e.g., `--token XXXXXXXXXXXXX`)

### 5.4 Configure Runner on VM

SSH into VM console and run:

```bash
ssh root@<PROXMOX_HOST>  # See .secrets for host and password
qm terminal <VM_ID>
# Login: ubuntu / <password from .secrets file>

mkdir actions-runner && cd actions-runner
curl -o actions-runner-linux-x64-2.328.0.tar.gz -L https://github.com/actions/runner/releases/download/v2.328.0/actions-runner-linux-x64-2.328.0.tar.gz
tar xzf ./actions-runner-linux-x64-2.328.0.tar.gz

./config.sh --url https://github.com/YOUR_USERNAME/myapp \
  --token YOUR_TOKEN_HERE \
  --name myapp-runner-1 \
  --labels self-hosted,linux,x64,docker \
  --work /home/ubuntu/actions-runner/_work \
  --unattended

sudo ./svc.sh install
sudo ./svc.sh start
sudo ./svc.sh status
```

---

## Step 6: Deploy Application

Push to GitHub to trigger deployment:

```bash
cd /home/you/workspace/myapp
git push origin main
```

Monitor deployment:
- GitHub Actions: https://github.com/YOUR_USERNAME/myapp/actions

Access your application:
- http://<VM_IP>:5000

---

## Troubleshooting

### Check VM Status
```bash
ssh root@<PROXMOX_HOST>  # See .secrets
qm status <VM_ID>
qm terminal <VM_ID>
```

### Check Runner Status
```bash
# On VM
sudo systemctl status actions.runner.*
```

### Check Docker Containers
```bash
# On VM
docker ps
docker logs <container_name>
docker-compose logs
```

### Restart Services
```bash
# On VM
docker-compose down
docker-compose up -d
```

---

## VM Management Commands

### Increase Memory
```bash
ssh root@<PROXMOX_HOST>  # See .secrets
qm set <VM_ID> --memory 16384
qm shutdown <VM_ID>
qm start <VM_ID>
```

### Destroy and Recreate VM
```bash
cd /home/you/workspace/proxmox/terraform-myapp
terraform destroy
terraform apply
```

### Remove Runner
```bash
# On VM
cd ~/actions-runner
sudo ./svc.sh stop
sudo ./svc.sh uninstall
./config.sh remove --token YOUR_REMOVAL_TOKEN
```

---

## Summary Checklist

- [ ] Application code created with Flask, Dockerfile, docker-compose.yml
- [ ] GitHub Actions workflow created (.github/workflows/deploy.yml)
- [ ] Terraform configuration created (terraform-myapp/)
- [ ] VM created with `terraform apply`
- [ ] VM IP noted from terraform output
- [ ] Ansible inventory updated with VM IP
- [ ] SSH password authentication enabled on VM
- [ ] Ansible playbook 01 (initial setup) run
- [ ] Ansible playbook 02 (Docker install) run
- [ ] GitHub repository created
- [ ] Code pushed to GitHub
- [ ] GitHub runner token obtained
- [ ] Runner configured and started on VM
- [ ] Application deployed via GitHub Actions
- [ ] Application accessible at http://VM_IP:PORT

# Quick Start Guide

Get your homelab up and running in 30 minutes.

**Note:** Your Flask app is designed as a **blueprint** for all future Docker apps. See [BLUEPRINT_SUMMARY.md](BLUEPRINT_SUMMARY.md) for details.

## Prerequisites

- Proxmox VE server running
- Ubuntu cloud-init template created on Proxmox
- Terraform and Ansible installed on your computer
- SSH key pair generated

**Don't have these?** See [SETUP_GUIDE.md](docs/SETUP_GUIDE.md) for detailed instructions.

## Step-by-Step

### 1. Configure Terraform (5 minutes)

```bash
cd terraform
cp terraform.tfvars.example terraform.tfvars
vim terraform.tfvars
```

**Update these values:**
- `proxmox_api_url` - Your Proxmox URL
- `proxmox_user` - Your Proxmox username
- `proxmox_password` - Your Proxmox password
- `proxmox_node` - Your Proxmox node name
- `template_name` - Your cloud-init template name
- `ssh_public_key` - Your SSH public key

### 2. Create VM (2 minutes)

```bash
terraform init
terraform apply
```

**Save the IP address from the output!**

### 3. Configure Ansible (3 minutes)

```bash
cd ../ansible
vim inventory/hosts.yml
```

**Update the IP address:**
```yaml
docker_hosts:
  hosts:
    docker-host-1:
      ansible_host: YOUR_VM_IP_HERE
```

**Update your GitHub repo:**
```yaml
docker_hosts:
  vars:
    github_repo: "yourusername/yourrepo"
```

### 4. Setup VM (10 minutes)

```bash
# Test connection
ansible all -m ping

# Run setup playbooks
ansible-playbook playbooks/01-initial-setup.yml
ansible-playbook playbooks/02-install-docker.yml
```

### 5. Setup GitHub Runner (5 minutes)

1. Get runner token from: `https://github.com/YOUR_USER/YOUR_REPO/settings/actions/runners/new`

2. Run playbook:
```bash
ansible-playbook playbooks/03-setup-github-runner.yml
```

3. When prompted, paste your runner token

### 6. Configure GitHub Secrets (2 minutes)

Add to `https://github.com/YOUR_USER/YOUR_REPO/settings/secrets/actions`:

- `MYSQL_HOST` = `mysql`
- `MYSQL_USER` = `admin`
- `MYSQL_PASSWORD` = `your_secure_password`
- `MYSQL_DB` = `flask_db`

### 7. Test Deployment (3 minutes)

```bash
# Deploy manually first
ansible-playbook playbooks/04-deploy-flask-app.yml

# Verify
curl http://YOUR_VM_IP:5001/health
```

### 8. Test GitHub Actions (5 minutes)

```bash
cd ~/workspace/flaskApp
echo "# Test" >> README.md
git add .
git commit -m "Test deployment"
git push origin main
```

Watch at: `https://github.com/YOUR_USER/YOUR_REPO/actions`

## Verify Everything Works

```bash
# Check VM
ssh ubuntu@YOUR_VM_IP

# Check Docker
docker ps

# Check application
curl http://YOUR_VM_IP:5001/health
curl http://YOUR_VM_IP:5001/test-db

# Check runner
cd ~/actions-runner
./svc.sh status
```

## Success! 🎉

You now have:
- ✅ VM provisioned with Terraform
- ✅ Docker installed via Ansible
- ✅ GitHub Actions runner configured
- ✅ Application deployed and running
- ✅ Automatic deployments on push

## Next Steps

- Read [README.md](README.md) for detailed usage
- See [docs/CHEAT_SHEET.md](docs/CHEAT_SHEET.md) for commands
- Review [docs/SETUP_GUIDE.md](docs/SETUP_GUIDE.md) for advanced setup

## Troubleshooting

**Terraform fails:**
```bash
# Check Proxmox connection
curl -k https://your-proxmox-ip:8006/api2/json
```

**Ansible can't connect:**
```bash
# Test SSH
ssh -i ~/.ssh/your-key ubuntu@vm-ip

# Check key permissions
chmod 600 ~/.ssh/your-key
```

**Runner doesn't appear:**
```bash
# Check service
ssh ubuntu@vm-ip
cd ~/actions-runner
./svc.sh status
```

**Application fails to start:**
```bash
# Check logs
ssh ubuntu@vm-ip
cd ~/apps/flaskApp
docker compose logs
```

## Support

- Full docs: [docs/SETUP_GUIDE.md](docs/SETUP_GUIDE.md)
- Commands: [docs/CHEAT_SHEET.md](docs/CHEAT_SHEET.md)
- Issues: Check logs with `docker compose logs`

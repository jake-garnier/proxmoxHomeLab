# Homelab Automation with Terraform and Ansible

Complete infrastructure-as-code setup for self-hosting Docker applications on Proxmox using Terraform, Ansible, and GitHub Actions.

## Overview

This repository provides a production-ready homelab automation setup that:

- **Provisions VMs** on Proxmox using Terraform
- **Configures systems** with Ansible (Docker, security, monitoring)
- **Deploys applications** via GitHub Actions self-hosted runners
- **Manages infrastructure** as version-controlled code

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Your Computer                        │
│  ┌──────────────┐         ┌──────────────┐                │
│  │  Terraform   │────────▶│   Proxmox    │                │
│  │   (Create)   │         │     API      │                │
│  └──────────────┘         └──────────────┘                │
└────────────────────────────────┬───────────────────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │   Proxmox VM Created    │
                    └────────────┬────────────┘
                                 │
┌────────────────────────────────▼───────────────────────────┐
│                        Your Computer                        │
│  ┌──────────────┐         ┌──────────────┐                │
│  │   Ansible    │────────▶│  Proxmox VM  │                │
│  │  (Configure) │   SSH   │   Configure  │                │
│  └──────────────┘         └──────────────┘                │
└─────────────────────────────────────────────────────────────┘
                    Installs: Docker, GitHub Runner,
                             Security, Firewall

┌─────────────────────────────────────────────────────────────┐
│                       GitHub Actions                        │
│  ┌──────────────┐         ┌──────────────┐                │
│  │   Push to    │────────▶│ Self-Hosted  │                │
│  │     main     │         │    Runner    │                │
│  └──────────────┘         └──────┬───────┘                │
└─────────────────────────────────┼───────────────────────────┘
                                  │
                    ┌─────────────▼────────────┐
                    │     Proxmox VM           │
                    │  Deploys Docker App      │
                    └──────────────────────────┘
```

## Directory Structure

```
proxmox/
├── terraform/                 # Infrastructure provisioning
│   ├── main.tf               # Proxmox VM definitions
│   ├── variables.tf          # Configuration variables
│   ├── terraform.tfvars.example  # Example configuration
│   └── .gitignore
├── ansible/                   # Configuration management
│   ├── ansible.cfg           # Ansible settings
│   ├── inventory/
│   │   └── hosts.yml         # Host definitions
│   ├── group_vars/           # Group-specific variables
│   │   ├── all.yml
│   │   └── docker_hosts.yml
│   ├── playbooks/            # Automation playbooks
│   │   ├── 01-initial-setup.yml        # System hardening
│   │   ├── 02-install-docker.yml       # Docker installation
│   │   ├── 03-setup-github-runner.yml  # Runner setup
│   │   ├── 04-deploy-flask-app.yml     # Flask-specific deployment
│   │   ├── deploy-docker-app.yml       # Generic app deployment
│   │   └── 99-maintenance.yml          # Routine maintenance
│   └── templates/            # Configuration templates
│       ├── flask_app.env.j2
│       └── generic_app.env.j2
└── docs/                     # Documentation
    ├── SETUP_GUIDE.md        # Step-by-step instructions
    ├── APP_BLUEPRINT_GUIDE.md # Using Flask app as blueprint
    ├── CHEAT_SHEET.md        # Quick reference
    └── github-actions-ansible-example.yml
```

## Prerequisites

### On Your Local Computer

- **Terraform** (>= 1.0)
- **Ansible** (>= 2.9)
- **SSH key pair** for VM access
- **Git**

### On Proxmox

- **Proxmox VE** (>= 7.0)
- **Ubuntu Cloud-Init template** created
- **API credentials** (user/password or token)
- **Network access** to Proxmox API

## Quick Start

### Step 1: Prepare Proxmox Template

```bash
# SSH into Proxmox
ssh root@your-proxmox-ip

# Download Ubuntu cloud image
wget https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-amd64.img

# Create VM template (ID 9000)
qm create 9000 --name ubuntu-cloud-template --memory 2048 --net0 virtio,bridge=vmbr0
qm importdisk 9000 jammy-server-cloudimg-amd64.img local-lvm
qm set 9000 --scsihw virtio-scsi-pci --scsi0 local-lvm:vm-9000-disk-0
qm set 9000 --boot c --bootdisk scsi0
qm set 9000 --ide2 local-lvm:cloudinit
qm set 9000 --serial0 socket --vga serial0
qm set 9000 --agent enabled=1
qm template 9000
```

### Step 2: Configure Terraform

```bash
cd terraform

# Copy example configuration
cp terraform.tfvars.example terraform.tfvars

# Edit with your Proxmox details
vim terraform.tfvars
```

Update `terraform.tfvars`:
```hcl
proxmox_api_url  = "https://your-proxmox-ip:8006/api2/json"
proxmox_user     = "root@pam"
proxmox_password = "your-password"
proxmox_node     = "pve"
template_name    = "ubuntu-cloud-template"
ssh_public_key   = "ssh-rsa AAAAB3..."
```

### Step 3: Provision VM

```bash
# Initialize Terraform
terraform init

# Preview changes
terraform plan

# Create VM
terraform apply

# Save the IP address from output
```

### Step 4: Configure with Ansible

```bash
cd ../ansible

# Update inventory with VM IP from Terraform output
vim inventory/hosts.yml

# Test connectivity
ansible all -m ping

# Run setup playbooks in order
ansible-playbook playbooks/vm-01-initial-setup.yml
ansible-playbook playbooks/vm-02-install-docker.yml
ansible-playbook playbooks/vm-03-setup-github-runner.yml
```

### Step 5: Configure GitHub Repository

1. Get runner token from: `https://github.com/YOUR_USER/YOUR_REPO/settings/actions/runners/new`
2. Add secrets to GitHub repository:
   - `MYSQL_HOST`
   - `MYSQL_USER`
   - `MYSQL_PASSWORD`
   - `MYSQL_DB`

### Step 6: Deploy Application

Your GitHub Actions workflow will now automatically deploy to the Proxmox VM when you push to `main`.

## Usage

### Managing Infrastructure

```bash
# Create/update infrastructure
cd terraform
terraform apply

# Destroy infrastructure
terraform destroy

# View current state
terraform show
```

### Running Ansible Playbooks

```bash
cd ansible

# Run specific playbook
ansible-playbook playbooks/vm-02-install-docker.yml

# Run with specific hosts
ansible-playbook -l docker-host-1 playbooks/app-deploy-flask.yml

# Check what would change (dry run)
ansible-playbook --check playbooks/vm-01-initial-setup.yml

# Verbose output for debugging
ansible-playbook -vvv playbooks/vm-02-install-docker.yml
```

### Maintenance Tasks

```bash
# System updates and cleanup
ansible-playbook playbooks/vm-99-maintenance.yml

# Check Docker status
ansible docker_hosts -m command -a "docker ps"

# Check disk usage
ansible all -m command -a "df -h"

# Restart services
ansible docker_hosts -m systemd -a "name=docker state=restarted"
```

## Deployment Patterns

**GitHub Actions is the primary deployment method.** Ansible is for infrastructure setup and maintenance.

### Recommended Pattern: GitHub Actions on Self-Hosted Runner

- ✅ **Your current Flask app pattern** - keep using this!
- GitHub Actions runner runs on Proxmox VM
- Deploys automatically on every push
- Simple, fast, no manual intervention
- Each app has its own `.github/workflows/deploy.yml`

### Ansible's Role

- **Setup** (run once): Install Docker, setup runner, configure firewall
- **Maintenance** (periodic): System updates, cleanup
- **Emergency** (as needed): Manual deployments if GitHub is down

### For New Apps

1. Setup runner on VM (Ansible, once): `ansible-playbook playbooks/vm-03-setup-github-runner.yml`
2. Copy workflow from Flask app to new app: `cp flaskApp/.github/workflows/deploy.yml newApp/.github/workflows/`
3. Push to GitHub → auto-deploys!

See [docs/DEPLOYMENT_PATTERNS.md](docs/DEPLOYMENT_PATTERNS.md) for detailed comparison.

## Common Tasks

### Adding a New Application

Your Flask app serves as a **blueprint** for all future Docker applications. See [docs/APP_BLUEPRINT_GUIDE.md](docs/APP_BLUEPRINT_GUIDE.md) for detailed instructions.

**Quick steps:**

1. Create app following Flask app pattern (Dockerfile + docker-compose.yml + health endpoint)
2. Add to `ansible/inventory/hosts.yml`:
```yaml
node_apps:
  hosts:
    docker-host-1:
  vars:
    github_repo: "yourusername/nodeApp"
    app_name: nodeApp
    app_port: 3000
    app_directory: /home/ubuntu/apps/nodeApp
```
3. Deploy: `ansible-playbook playbooks/deploy-docker-app.yml -e "app_group=node_apps"`
4. Setup GitHub Actions (copy from Flask app)

### Scaling to Multiple VMs

```hcl
# In terraform.tfvars
vm_count = 3
```

Then run `terraform apply` and update Ansible inventory.

### Backing Up Configuration

```bash
# Backup Terraform state
cp terraform/terraform.tfstate terraform/terraform.tfstate.backup

# Export inventory
ansible-inventory --list > inventory-backup.json
```

### Monitoring Deployments

```bash
# Watch GitHub Actions runner
ssh ubuntu@your-vm-ip
cd ~/actions-runner
./svc.sh status

# View application logs
cd ~/apps/flaskApp
docker compose logs -f

# Check application health
curl http://your-vm-ip:5001/health
```

## Security Considerations

- ✅ Firewall (UFW) configured
- ✅ Fail2ban for SSH protection
- ✅ SSH key authentication only
- ✅ Root login disabled
- ✅ Secrets managed via GitHub Secrets
- ✅ `.env` files not committed to git

## Troubleshooting

### Terraform Issues

**Problem**: Can't connect to Proxmox API
```bash
# Test API access
curl -k https://your-proxmox-ip:8006/api2/json
```

**Problem**: Template not found
```bash
# List available templates
qm list | grep template
```

### Ansible Issues

**Problem**: SSH connection failed
```bash
# Test SSH manually
ssh -i ~/.ssh/id_rsa ubuntu@vm-ip

# Check SSH key in Ansible
ansible all -m ping -vvv
```

**Problem**: Permission denied
```bash
# Ensure user is in docker group
ansible docker_hosts -m command -a "groups ubuntu"
```

### GitHub Actions Issues

**Problem**: Runner not appearing
```bash
# Check runner service
ssh ubuntu@vm-ip
cd ~/actions-runner
./svc.sh status
```

**Problem**: Deployment fails
```bash
# Check logs
docker compose logs
docker compose ps
```

## Resources

- [Terraform Proxmox Provider](https://registry.terraform.io/providers/Telmate/proxmox/latest/docs)
- [Ansible Documentation](https://docs.ansible.com/)
- [GitHub Actions Self-Hosted Runners](https://docs.github.com/en/actions/hosting-your-own-runners)
- [Proxmox VE Documentation](https://pve.proxmox.com/pve-docs/)

## Contributing

This is a personal homelab setup. Feel free to fork and adapt for your needs.

## License

Free to use for any purpose.

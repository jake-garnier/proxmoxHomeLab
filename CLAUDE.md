# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a homelab Infrastructure-as-Code (IaC) repository that automates VM provisioning and Docker application deployments on Proxmox using Terraform, Ansible, and GitHub Actions self-hosted runners. The deployment paradigm is: **Terraform creates VMs → Ansible configures infrastructure → GitHub Actions deploys applications**.

## Architecture & Workflow

### Three-Stage Deployment Model

1. **Terraform** (Infrastructure) - Run once per VM
   - Creates Proxmox VMs from Ubuntu cloud-init templates
   - Configures networking (DHCP or static IP), compute resources, and storage
   - Outputs: VM IP addresses and IDs

2. **Ansible** (Configuration) - Run once per VM or during maintenance
   - Hardens VMs (UFW firewall, fail2ban, SSH hardening)
   - Installs Docker and Docker Compose
   - Sets up GitHub Actions self-hosted runners
   - Creates application directories

3. **GitHub Actions** (Deployment) - Runs automatically on every push
   - Primary deployment method for applications
   - Self-hosted runners execute on Proxmox VMs
   - Deploys Docker applications using docker-compose

### Key Principle

**GitHub Actions is the primary deployment mechanism.** Ansible is for infrastructure setup/maintenance, NOT for regular application deployments. Each application repository should have a `.github/workflows/deploy.yml` that runs on the self-hosted runner.

## Essential Commands

### Terraform (terraform/)

```bash
# Initialize Terraform
terraform init

# Preview infrastructure changes
terraform plan

# Create/update VMs
terraform apply

# Destroy all VMs
terraform destroy

# Show current state
terraform show

# Get VM IPs
terraform output vm_ip_addresses
```

### Ansible (ansible/)

```bash
# Test connectivity to hosts
ansible all -m ping

# Initial VM setup (run in order)
ansible-playbook playbooks/vm-01-initial-setup.yml      # Security, firewall, directories
ansible-playbook playbooks/vm-02-install-docker.yml     # Docker installation
ansible-playbook playbooks/vm-03-setup-github-runner.yml # GitHub runner setup (requires token)

# Add additional runners to same VM
ansible-playbook playbooks/vm-add-github-runner.yml     # Add runner for another repo

# Maintenance
ansible-playbook playbooks/vm-99-maintenance.yml        # System updates, cleanup

# Run playbook on specific host
ansible-playbook -l docker-host-1 playbooks/vm-01-initial-setup.yml

# Dry run (check mode)
ansible-playbook --check playbooks/vm-01-initial-setup.yml

# Verbose debugging
ansible-playbook -vvv playbooks/vm-02-install-docker.yml

# Ad-hoc commands
ansible docker_hosts -m command -a "docker ps"
ansible all -m command -a "df -h"
```

### GitHub Runner Management

```bash
# Check runner status (SSH to VM first)
ssh ubuntu@<vm-ip>
cd ~/actions-runner
./svc.sh status

# View runner logs
./svc.sh status
sudo journalctl -u actions.runner.*

# Restart runner service
./svc.sh stop
./svc.sh start
```

## Configuration Files

### Terraform Configuration

- **terraform/terraform.tfvars** - Main configuration (not in git, copy from .example)
  - Proxmox API credentials
  - VM specifications (cores, memory, disk)
  - Network settings (DHCP vs static IP)
  - SSH public key for VM access
  - Template name (Ubuntu cloud-init template)

- **terraform/main.tf** - VM resource definitions
  - Uses `proxmox_vm_qemu` resource
  - Supports creating multiple VMs via `count` parameter
  - Cloud-init for user/SSH configuration
  - Lifecycle rules to prevent accidental changes

- **terraform/variables.tf** - Variable declarations with defaults

### Ansible Configuration

- **ansible/inventory/hosts.yml** - Host inventory
  - Update `ansible_host` with VM IPs from Terraform output
  - Configure `github_repo` variable (format: "username/repo")
  - Define runner labels and application ports
  - Organize hosts into groups (`docker_hosts`, `flask_apps`, etc.)

- **ansible/group_vars/** - Group-specific variables
  - `all.yml` - Global settings (timezone, SSH, firewall)
  - `docker_hosts.yml` - Docker daemon config, log settings, app directories

- **ansible/ansible.cfg** - Ansible settings
  - SSH connection parameters
  - Python interpreter location

### GitHub Actions

Each application should have `.github/workflows/deploy.yml` with:
```yaml
on:
  push:
    branches: [main]
jobs:
  deploy:
    runs-on: self-hosted  # Critical: runs on Proxmox VM
    steps:
      - uses: actions/checkout@v4
      - name: Create .env file
        run: |
          cat > .env << EOF
          # Secrets from GitHub repo settings
          EOF
      - name: Deploy
        run: docker-compose up -d --build
      - name: Health check
        run: curl -f http://localhost:<port>/health
```

## Project Structure & Important Paths

```
terraform/
├── main.tf                  # Proxmox VM resource definitions
├── variables.tf             # Variable declarations
├── terraform.tfvars         # Configuration values (gitignored)
└── terraform.tfvars.example # Template for configuration

ansible/
├── ansible.cfg              # Ansible configuration
├── inventory/
│   └── hosts.yml           # Host definitions (update with VM IPs)
├── group_vars/
│   ├── all.yml             # Global variables (timezone, SSH port, firewall)
│   └── docker_hosts.yml    # Docker-specific settings
├── playbooks/              # Run in numeric order for setup
│   ├── 01-initial-setup.yml        # Security hardening, UFW, fail2ban
│   ├── 02-install-docker.yml       # Docker + Docker Compose installation
│   ├── 03-setup-github-runner.yml  # Runner setup (prompts for token)
│   ├── 04-deploy-flask-app.yml     # Flask-specific deployment
│   ├── deploy-docker-app.yml       # Generic Docker app deployment
│   └── 99-maintenance.yml          # System updates, log cleanup
└── templates/              # Jinja2 templates for configs

docs/
├── DEPLOYMENT_PATTERNS.md  # GitHub Actions vs Ansible comparison
├── APP_BLUEPRINT_GUIDE.md  # How to create new apps following Flask pattern
├── SETUP_GUIDE.md          # Detailed setup instructions
└── CHEAT_SHEET.md          # Quick command reference
```

## Key Design Patterns

### Application Deployment Pattern

The Flask app serves as a **blueprint** for all Docker applications. New apps should follow this pattern:

1. **Required files in app repo:**
   - `Dockerfile`
   - `docker-compose.yml`
   - `.env.example` (template)
   - `.github/workflows/deploy.yml` (copy from Flask app)
   - Health check endpoint (e.g., `/health`)

2. **GitHub Secrets:** Add required secrets in repo settings (e.g., database credentials)

3. **Auto-deployment:** Push to `main` branch triggers deployment via self-hosted runner

### Multiple Applications

**Same VM (different ports):**
- One runner can deploy multiple apps
- Each app deploys to different directory under `/home/ubuntu/apps/`
- Use different ports in docker-compose.yml (e.g., 5001, 3000, 8000)

**Different VMs (using labels):**
- Set `runner_labels` in inventory (e.g., `self-hosted,linux,flask`)
- Workflows specify `runs-on: [self-hosted, flask]`
- Routes deployments to specific VMs

### Scaling VMs

To create multiple VMs:
1. Set `vm_count` in terraform.tfvars
2. Run `terraform apply`
3. Add new hosts to ansible/inventory/hosts.yml
4. Run Ansible playbooks on new hosts

## Common Workflows

### Initial Setup (New Deployment)

```bash
# 1. Create VM
cd terraform
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars with Proxmox details
terraform init
terraform apply
# Note the VM IP from output

# 2. Configure Ansible
cd ../ansible
# Update inventory/hosts.yml with VM IP
ansible all -m ping

# 3. Setup VM
ansible-playbook playbooks/01-initial-setup.yml
ansible-playbook playbooks/02-install-docker.yml

# 4. Setup GitHub Runner
# Get token from: https://github.com/<user>/<repo>/settings/actions/runners/new
ansible-playbook playbooks/03-setup-github-runner.yml
# Paste token when prompted

# 5. Configure Application
# Add GitHub Secrets in repo settings
# Create .github/workflows/deploy.yml (copy from Flask app)

# 6. Deploy
git push origin main  # Auto-deploys via GitHub Actions
```

### Adding a New Application

```bash
# 1. Create app following Flask blueprint pattern
# 2. Copy workflow file
mkdir -p .github/workflows
cp ~/path/to/flaskApp/.github/workflows/deploy.yml .github/workflows/

# 3. Update workflow for your app (port, env vars, health endpoint)
# 4. Add GitHub Secrets
# 5. Push to GitHub
git push origin main  # Auto-deploys!
```

### Troubleshooting

**Terraform can't connect to Proxmox:**
```bash
curl -k https://<proxmox-ip>:8006/api2/json
# Check API URL, credentials, and network access
```

**Ansible SSH connection fails:**
```bash
ssh -i ~/.ssh/id_rsa ubuntu@<vm-ip>
ansible all -m ping -vvv
# Verify SSH key, VM IP, and cloud-init completed
```

**Runner not appearing in GitHub:**
```bash
ssh ubuntu@<vm-ip>
cd ~/actions-runner
./svc.sh status
# Check runner token hasn't expired
# Verify github_repo format in inventory (username/repo)
```

**Deployment fails:**
```bash
ssh ubuntu@<vm-ip>
cd ~/apps/<app-name>
docker compose logs
docker compose ps
# Check GitHub Secrets are configured
# Verify .env file was created
```

## Important Notes

- **Security:** VMs are hardened with UFW (firewall), fail2ban (SSH protection), SSH key auth only, root login disabled
- **Secrets:** Never commit `.env` files or `terraform.tfvars` - use `.gitignore`
- **Cloud-init:** Template must be created on Proxmox before running Terraform (see README.md or docs/PROXMOX_INSTALLATION_GUIDE.md)
- **Runner tokens:** Expire after 1 hour - generate new token each time running playbook 03
- **Ansible variables:** Review `group_vars/all.yml` for firewall ports, timezone, SSH settings before first run
- **Docker logs:** Configured with max-size 10m, max-file 3 to prevent disk fill
- **Network:** Default is DHCP; set `use_dhcp: false` in terraform.tfvars for static IPs

## Variable Configuration Locations

| Setting | File | Variable Name |
|---------|------|---------------|
| VM count | terraform/terraform.tfvars | `vm_count` |
| VM memory/CPU | terraform/terraform.tfvars | `vm_memory`, `vm_cores` |
| Network mode | terraform/terraform.tfvars | `use_dhcp` |
| SSH port | ansible/group_vars/all.yml | `ssh_port` |
| Firewall ports | ansible/group_vars/all.yml | `firewall_allowed_ports` |
| Timezone | ansible/group_vars/all.yml | `timezone` |
| GitHub repo | ansible/inventory/hosts.yml | `github_repo` |
| Runner labels | ansible/inventory/hosts.yml | `runner_labels` |
| App directory | ansible/inventory/hosts.yml | `app_directory` |
| Docker log size | ansible/group_vars/docker_hosts.yml | `docker_daemon_config` |

## Resources

- Terraform Proxmox Provider: https://registry.terraform.io/providers/Telmate/proxmox/latest/docs
- GitHub Self-Hosted Runners: https://docs.github.com/en/actions/hosting-your-own-runners
- Detailed setup: docs/SETUP_GUIDE.md
- Quick reference: docs/CHEAT_SHEET.md
- Deployment patterns: docs/DEPLOYMENT_PATTERNS.md

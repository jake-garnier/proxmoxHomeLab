# Homelab Infrastructure

Infrastructure as Code for deploying applications to Proxmox VE using Terraform and Ansible.

## Example Infrastructure

This repository demonstrates deploying multiple VMs with different applications:

| VM Name | VM ID | Application | Port |
|---------|-------|-------------|------|
| docker-host-1 | 101 | flaskApp | 5001 |
| portfolio-host | 100 | portfolioWebsite | 5002 |
| reverse-proxy | 102 | Nginx Reverse Proxy | 80, 443 |

IP addresses are configured via Terraform and Ansible inventory files.

## ✨ Automated Setup

**VMs are now fully automated!** Template VM 9000 is configured with cloud-init to automatically:
- ✅ Install and enable qemu-guest-agent
- ✅ Enable SSH password authentication
- ✅ Configure user accounts

**No manual console access required!**

## Quick Start

### Deploy New Application

See **[DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md)** for complete step-by-step instructions.

```bash
# 1. Create Terraform config
cp -r terraform-portfolio terraform-myapp
cd terraform-myapp
terraform init && terraform apply

# 2. Wait ~60 seconds for cloud-init, then configure with Ansible
cd ../ansible
ansible-playbook playbooks/vm-01-initial-setup.yml -i inventory/hosts.yml --limit myapp-host --ask-pass
ansible-playbook playbooks/vm-02-install-docker.yml -i inventory/hosts.yml --limit myapp-host --ask-pass

# 3. Setup GitHub runner on VM
# 4. Push code to GitHub to deploy
```

## Documentation

- **[DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md)** - Complete guide for deploying new applications (START HERE)
- **[terraform-portfolio/README.md](terraform-portfolio/README.md)** - Portfolio VM documentation
- **[SECRETS.md](SECRETS.md)** - Secrets management guide

## Repository Structure

```
proxmox/
├── terraform/              # FlaskApp VM configuration
├── terraform-portfolio/    # Portfolio VM configuration
├── ansible/
│   ├── inventory/hosts.yml          # VM inventory
│   ├── playbooks/
│   │   ├── vm-01-initial-setup.yml     # System packages, firewall, fail2ban
│   │   ├── vm-02-install-docker.yml    # Docker installation
│   │   └── vm-03-setup-github-runner.yml  # GitHub runner
│   └── group_vars/                  # Ansible variables
└── DEPLOYMENT_GUIDE.md              # Complete deployment guide
```

## Technologies

- **Proxmox VE** - Type 1 hypervisor
- **Terraform** - VM provisioning (IaC)
- **Ansible** - Configuration management
- **Docker** - Application containerization
- **GitHub Actions** - CI/CD with self-hosted runners

## Common Commands

### VM Management
```bash
ssh root@<PROXMOX_HOST>                  # SSH to Proxmox
qm terminal <VM_ID>                      # Access VM console
qm status <VM_ID>                        # Check VM status
qm set <VM_ID> --memory 16384            # Update memory
```

### Terraform
```bash
cd terraform-myapp/
terraform init                           # Initialize
terraform plan                           # Preview changes
terraform apply                          # Create/update VM
terraform destroy                        # Delete VM
```

### Ansible
```bash
cd ansible/
ansible-playbook playbooks/vm-01-initial-setup.yml -i inventory/hosts.yml --limit myapp-host --ask-pass
ansible-playbook playbooks/vm-02-install-docker.yml -i inventory/hosts.yml --limit myapp-host --ask-pass
```

## Credentials

See [SECRETS.md](SECRETS.md) for credential management guide.

- VM Username: `ubuntu` (configurable via Terraform)
- VM Password: Configured via Terraform variables
- Proxmox credentials: Set in Terraform tfvars files

## Application Blueprint

Use flaskApp as a template for new applications. Required files:
- `Dockerfile`
- `docker-compose.yml`
- `.github/workflows/deploy.yml`
- `/health` endpoint

## Support

For detailed instructions, see [DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md).

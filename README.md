# Homelab Infrastructure

Infrastructure as Code for deploying applications to Proxmox VE using Terraform and Ansible.

## Current Infrastructure

| VM Name | VM ID | IP Address | Application | Port |
|---------|-------|------------|-------------|------|
| docker-host-1 | 101 | See .secrets (FLASKAPP_VM_IP) | flaskApp | 5001 |
| portfolio-host | 100 | See .secrets (PORTFOLIO_VM_IP) | portfolioWebsite | 5002 |
| reverse-proxy | 102 | See .secrets (REVERSE_PROXY_VM_IP) | Nginx Reverse Proxy | 80, 443 |

## ✨ Automated Setup

**VMs are now fully automated!** Template VM 9000 is configured with cloud-init to automatically:
- ✅ Install and enable qemu-guest-agent
- ✅ Enable SSH password authentication
- ✅ Configure user accounts

**No manual console access required!** See [AUTOMATED_SETUP_SUCCESS.md](AUTOMATED_SETUP_SUCCESS.md) for details.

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
- **[AUTOMATED_SETUP_SUCCESS.md](AUTOMATED_SETUP_SUCCESS.md)** - Details on automated VM setup
- **[terraform-portfolio/README.md](terraform-portfolio/README.md)** - Portfolio VM documentation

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
ssh root@<PROXMOX_HOST>                  # SSH to Proxmox (see .secrets)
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

See [SECRETS.md](SECRETS.md) for credential management.

- VM Username: `ubuntu`
- VM Password: See `.secrets` file
- Proxmox Root: See `.secrets` file

## Application Blueprint

Use flaskApp as a template for new applications. Required files:
- `Dockerfile`
- `docker-compose.yml`
- `.github/workflows/deploy.yml`
- `/health` endpoint

## Support

For detailed instructions, see [DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md).

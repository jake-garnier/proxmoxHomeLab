# Terraform Configuration for Portfolio Website VM

This directory contains the Terraform configuration to provision a dedicated VM for the portfolio website.

## Architecture

Each application gets its own VM:
- `terraform/` → flaskApp VM (docker-host-1 @ 10.0.0.193)
- `terraform-portfolio/` → portfolioWebsite VM (portfolio-host)

## Quick Start

```bash
# Initialize Terraform
terraform init

# Preview changes
terraform plan

# Create the VM
terraform apply

# View outputs (including VM IP)
terraform output

# Destroy the VM
terraform destroy
```

## Configuration

The configuration is set in `terraform.tfvars` (already configured with your Proxmox credentials).

## Outputs

After `terraform apply`, you'll get:
- `vm_ip_address` - IP address of the portfolio VM (needed for Ansible)
- `vm_id` - Proxmox VM ID
- `vm_name` - VM name (portfolio-host)

## Current Status

**VM Created and Configured**: portfolio-host @ **10.0.0.201**
- ✓ VM ID: 100
- ✓ Cloud-init: Completed
- ✓ Initial setup: Completed (system packages, firewall, fail2ban)
- ✓ Docker: Installed and working (v28.5.1)
- ✓ Docker Compose: Installed (v2.40.0)
- ⏳ GitHub Actions runner: Pending (requires GitHub repository setup)

## Next Steps

To complete the GitHub Actions runner setup:

1. **Create GitHub Repository**: Create `jake-garnier/portfolioWebsite` on GitHub
2. **Push Portfolio Code**: Push the portfolioWebsite code to the repository
3. **Get Runner Token**:
   - Go to: https://github.com/jake-garnier/portfolioWebsite/settings/actions/runners/new
   - Copy the registration token
4. **Run GitHub Runner Playbook**:
   ```bash
   cd ../ansible
   ansible-playbook playbooks/vm-03-setup-github-runner.yml -i inventory/hosts.yml --limit portfolio-host --ask-pass
   ```
   (Password: REDACTED, provide runner token when prompted)

5. **Configure GitHub Secrets**: Add the following secrets to the repository:
   - `MYSQL_HOST`: localhost
   - `MYSQL_USER`: admin
   - `MYSQL_PASSWORD`: (your choice)
   - `MYSQL_DB`: portfolio_db

## VM Specifications

- **Name**: portfolio-host
- **CPUs**: 2 cores
- **RAM**: 4096 MB
- **Disk**: 40 GB
- **Network**: DHCP (vmbr0)
- **OS**: Ubuntu (from cloud-init template)

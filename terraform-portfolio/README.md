# Terraform Configuration for Portfolio Website VM

This directory contains the Terraform configuration to provision a dedicated VM for the portfolio website.

## Architecture

Each application gets its own VM:
- `terraform/` → flaskApp VM (docker-host-1)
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

**VM Fully Configured and Ready**: portfolio-host (see .secrets for PORTFOLIO_VM_IP)
- ✓ VM ID: 100
- ✓ Cloud-init: Completed
- ✓ Initial setup: Completed (system packages, firewall, fail2ban)
- ✓ Docker: Installed and working (v28.5.1)
- ✓ Docker Compose: Installed (v2.40.0)
- ✓ GitHub Actions runner: **Running** (portfolio-runner-1)
- ✓ GitHub Repository: https://github.com/jake-garnier/portfolioWebsite

## Next Steps for Deployment

The VM is fully configured and the GitHub Actions runner is active. To deploy the portfolio website:

1. **Configure GitHub Secrets**: Add the following secrets to the repository at https://github.com/jake-garnier/portfolioWebsite/settings/secrets/actions:
   - `MYSQL_HOST`: localhost
   - `MYSQL_USER`: admin
   - `MYSQL_PASSWORD`: (your choice - e.g., a secure password)
   - `MYSQL_DB`: portfolio_db

2. **Trigger Deployment**: Push to the main branch to trigger the GitHub Actions workflow
   ```bash
   cd /home/you/workspace/portfolioWebsite
   git push origin main
   ```

3. **Access the Portfolio**: Once deployed, the portfolio will be accessible at:
   - http://<PORTFOLIO_VM_IP>:5002 (see .secrets for IP)

4. **Monitor Deployment**: Check the Actions tab on GitHub to monitor the deployment progress

## VM Specifications

- **Name**: portfolio-host
- **CPUs**: 2 cores
- **RAM**: 4096 MB
- **Disk**: 40 GB
- **Network**: DHCP (vmbr0)
- **OS**: Ubuntu (from cloud-init template)

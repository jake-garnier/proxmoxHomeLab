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

## Next Steps After VM Creation

After creating the VM with Terraform, follow these steps to deploy your portfolio application:

1. **Note the VM IP**: The Terraform output will show the VM IP address - you'll need this for Ansible

2. **Update Ansible Inventory**: Add the VM to `ansible/inventory/hosts.yml` with the IP from Terraform

3. **Run Ansible Playbooks**: Configure the VM with Ansible (see DEPLOYMENT_GUIDE.md)

4. **Configure GitHub Secrets**: Add required secrets to your repository settings
   - Example: Database credentials, API keys, etc.

5. **Setup GitHub Runner**: Install and configure a GitHub Actions self-hosted runner on the VM

6. **Deploy Application**: Push to main branch to trigger deployment via GitHub Actions

7. **Access Application**: Once deployed, access at `http://<VM_IP>:PORT`

## VM Specifications

- **Name**: portfolio-host
- **CPUs**: 2 cores
- **RAM**: 4096 MB
- **Disk**: 40 GB
- **Network**: DHCP (vmbr0)
- **OS**: Ubuntu (from cloud-init template)

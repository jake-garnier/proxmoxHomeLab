# Terraform Configuration for Reverse Proxy VM

This directory contains the Terraform configuration to provision a dedicated VM for the reverse proxy (Nginx).

## Architecture

Each application gets its own VM:
- `terraform/` → flaskApp VM (docker-host-1)
- `terraform-portfolio/` → portfolioWebsite VM (portfolio-host)
- `terraform-reverse-proxy/` → Reverse Proxy VM (reverse-proxy) **← YOU ARE HERE**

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

The configuration is set in `terraform.tfvars` (copy from ../secrets.tfvars.example and modify).

## Outputs

After `terraform apply`, you'll get:
- `vm_ip_address` - IP address of the reverse proxy VM (needed for Ansible)
- `vm_id` - Proxmox VM ID (102)
- `vm_name` - VM name (reverse-proxy)

## Current Status

**VM Status**: Not yet created

### Once Created:
- [ ] VM ID: 102
- [ ] Cloud-init: Pending
- [ ] Initial setup: Pending (run Ansible vm-01-initial-setup.yml)
- [ ] Docker: Pending (run Ansible vm-02-install-docker.yml)
- [ ] Reverse proxy: Pending (run Ansible vm-04-setup-reverse-proxy.yml)
- [ ] GitHub Actions runner: Pending

## Next Steps

After `terraform apply`:

1. **Note the VM IP address** from terraform output
2. **Update Ansible inventory** with the VM IP
3. **Run Ansible playbooks**:
   ```bash
   cd ../ansible
   ansible-playbook playbooks/vm-01-initial-setup.yml -i inventory/hosts.yml --limit reverse-proxy --ask-pass
   ansible-playbook playbooks/vm-02-install-docker.yml -i inventory/hosts.yml --limit reverse-proxy --ask-pass
   ansible-playbook playbooks/vm-04-setup-reverse-proxy.yml -i inventory/hosts.yml --limit reverse-proxy --ask-pass
   ```
4. **Setup GitHub Actions runner** (see reverse-proxy repo PLAN.md)
5. **Configure router port forwarding** (ports 80, 443)
6. **Setup DNS and SSL** (see reverse-proxy repo PLAN.md)

## VM Specifications

- **Name**: reverse-proxy
- **VM ID**: 102
- **CPUs**: 2 cores
- **RAM**: 4096 MB (4GB)
- **Disk**: 20 GB
- **Network**: DHCP (vmbr0)
- **OS**: Ubuntu (from cloud-init template)
- **Ports**: 80 (HTTP), 443 (HTTPS)

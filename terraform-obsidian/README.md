# Obsidian VM - Self-Hosted Note Taking with Sync

This Terraform configuration provisions a VM for hosting Obsidian with self-hosted sync functionality and REST API access.

## Features

- Self-hosted Obsidian Sync using CouchDB
- Local REST API plugin for automation and integration
- Integration ready with n8n workflows
- Docker-based deployment with GitHub Actions
- Automated VM provisioning with cloud-init

## VM Specifications

- **VM Name**: obsidian-host
- **CPU**: 4 cores
- **Memory**: 8GB RAM
- **Disk**: 60GB
- **Network**: DHCP (configurable to static)
- **OS**: Ubuntu (cloud-init configured)

## Prerequisites

- Proxmox VE server with template VM 9000
- Proxmox API token configured
- SSH public key for VM access
- GitHub repository for deployment

## Quick Start

### 1. Initialize and Deploy VM

```bash
cd terraform-obsidian
terraform init
terraform plan
terraform apply
```

Note the VM IP address from the output.

### 2. Configure Ansible

Update the Ansible inventory at `../ansible/inventory/hosts.yml` with the VM IP:

```yaml
obsidian_hosts:
  hosts:
    obsidian-host:
      ansible_host: <VM_IP_FROM_TERRAFORM>
```

### 3. Run Ansible Playbooks

Wait ~60 seconds for cloud-init to complete, then:

```bash
cd ../ansible
ansible-playbook playbooks/vm-01-initial-setup.yml -i inventory/hosts.yml --limit obsidian-host --ask-pass
ansible-playbook playbooks/vm-02-install-docker.yml -i inventory/hosts.yml --limit obsidian-host --ask-pass
```

### 4. Setup GitHub Runner

Follow the GitHub runner setup instructions in the [main deployment guide](../DEPLOYMENT_GUIDE.md).

## Obsidian Configuration

### Sync Setup

The VM runs CouchDB for self-hosted sync:
- CouchDB URL: `http://<VM_IP>:5984`
- Database: `obsidian-sync`
- Configure sync in Obsidian desktop/mobile apps

### REST API

The Local REST API plugin enables:
- Automated note creation
- Integration with n8n workflows
- API endpoint: `http://<VM_IP>:27124`

### n8n Integration

Connect to your n8n instance at `10.0.1.XXX` (configured in terraform-n8n):
- Use REST API for automated workflows
- Create notes from n8n automations
- Query and update vault content programmatically

## Application Structure

```
obsidian/
├── docker-compose.yml      # Multi-container setup
├── Dockerfile              # Custom Obsidian container
├── .github/workflows/
│   └── deploy.yml          # Automated deployment
└── vault/                  # Obsidian vault storage
```

## Terraform Variables

Key variables in `terraform.tfvars`:

- `vm_cores`: CPU cores (default: 4)
- `vm_memory`: RAM in MB (default: 8192)
- `disk_size`: Disk size (default: "60G")
- `use_dhcp`: Use DHCP or static IP (default: true)

## Security Notes

- CouchDB authentication required for production
- REST API token should be configured
- Firewall rules managed by Ansible
- SSL/TLS recommended for external access

## Maintenance

### Access VM Console
```bash
ssh root@<PROXMOX_HOST>
qm terminal <VM_ID>
```

### Check Services
```bash
ssh ubuntu@<VM_IP>
docker ps
docker-compose logs
```

### Backup Vault
```bash
ssh ubuntu@<VM_IP>
cd /home/ubuntu/apps/obsidian
tar -czf vault-backup-$(date +%Y%m%d).tar.gz vault/
```

## Troubleshooting

### Sync Not Working
- Check CouchDB is running: `docker ps`
- Verify database exists: `curl http://<VM_IP>:5984/_all_dbs`
- Check Obsidian sync settings

### REST API Connection Issues
- Verify plugin is installed and enabled
- Check API port is exposed: `netstat -tlnp | grep 27124`
- Review firewall rules: `sudo ufw status`

## References

- [Obsidian Official Docs](https://help.obsidian.md/)
- [Self-hosted Sync Plugin](https://github.com/vrtmrz/obsidian-livesync)
- [Local REST API Plugin](https://github.com/coddingtonbear/obsidian-local-rest-api)
- [Main Deployment Guide](../DEPLOYMENT_GUIDE.md)

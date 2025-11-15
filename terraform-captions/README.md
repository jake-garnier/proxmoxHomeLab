# Terraform Configuration for Captions Service VM

This directory contains Terraform configuration to provision the captions-service VM on Proxmox.

## VM Specifications

- **Name**: captions-host
- **IP**: 10.0.0.225 (static)
- **CPU**: 4 cores
- **RAM**: 8GB
- **Disk**: 100GB
- **Services**: Web scraping, Celery workers, Redis, PostgreSQL

## Usage

### 1. Source Proxmox Credentials

```bash
source ../proxmox/.secrets
```

This exports the following environment variables:
- `PM_API_URL`
- `PM_USER`
- `PM_PASS`
- `PM_NODE`

### 2. Initialize Terraform

```bash
terraform init
```

### 3. Plan Deployment

```bash
terraform plan
```

### 4. Apply Configuration

```bash
terraform apply
```

Wait approximately 60 seconds for cloud-init to complete.

### 5. Get VM IP

```bash
terraform output vm_ip_address
```

## Next Steps

After VM is created:

1. **Configure with Ansible**:
   ```bash
   cd ../ansible
   ANSIBLE_HOST_KEY_CHECKING=False ansible-playbook playbooks/vm-01-initial-setup.yml \
     -i inventory/hosts.yml --limit captions-host --ask-pass
   ```

2. **Install Docker**:
   ```bash
   ANSIBLE_HOST_KEY_CHECKING=False ansible-playbook playbooks/vm-02-install-docker.yml \
     -i inventory/hosts.yml --limit captions-host --ask-pass
   ```

3. **Setup GitHub Runner**:
   ```bash
   ANSIBLE_HOST_KEY_CHECKING=False ansible-playbook playbooks/vm-add-github-runner.yml \
     -i inventory/hosts.yml --limit captions-host --ask-pass
   ```

## Cleanup

To destroy the VM:

```bash
terraform destroy
```

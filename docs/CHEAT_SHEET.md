# Homelab Quick Reference Cheat Sheet

## Terraform Commands

```bash
cd ~/workspace/proxmox/terraform

# Initialize
terraform init

# Preview changes
terraform plan

# Apply changes
terraform apply

# Destroy everything
terraform destroy

# Show current state
terraform show

# View outputs
terraform output

# Format code
terraform fmt

# Validate configuration
terraform validate
```

## Ansible Commands

```bash
cd ~/workspace/proxmox/ansible

# Test connectivity
ansible all -m ping

# Run playbook
ansible-playbook playbooks/PLAYBOOK_NAME.yml

# Run on specific host
ansible-playbook -l docker-host-1 playbooks/PLAYBOOK_NAME.yml

# Dry run (check mode)
ansible-playbook --check playbooks/PLAYBOOK_NAME.yml

# Verbose output
ansible-playbook -v playbooks/PLAYBOOK_NAME.yml    # verbose
ansible-playbook -vv playbooks/PLAYBOOK_NAME.yml   # more verbose
ansible-playbook -vvv playbooks/PLAYBOOK_NAME.yml  # very verbose

# List hosts
ansible-inventory --list

# Run ad-hoc command
ansible all -m command -a "uptime"

# Gather facts
ansible all -m setup
```

## Docker Commands (on VM)

```bash
# SSH into VM
ssh ubuntu@your-vm-ip

# Container management
docker ps                    # List running containers
docker ps -a                 # List all containers
docker logs CONTAINER        # View logs
docker logs -f CONTAINER     # Follow logs
docker exec -it CONTAINER bash  # Shell into container

# Docker Compose
docker compose up -d         # Start services
docker compose down          # Stop services
docker compose restart       # Restart services
docker compose logs -f       # Follow all logs
docker compose ps            # List services
docker compose build         # Rebuild images
docker compose pull          # Pull latest images

# Cleanup
docker system prune -a       # Remove unused containers, images
docker volume prune          # Remove unused volumes
docker image prune           # Remove unused images
```

## GitHub Runner Commands (on VM)

```bash
ssh ubuntu@your-vm-ip
cd ~/actions-runner

# Check status
./svc.sh status

# Start
sudo ./svc.sh start

# Stop
sudo ./svc.sh stop

# Restart
sudo ./svc.sh restart

# View logs
journalctl -u actions.runner.* -f
```

## Common Workflows

### Deploy New VM

```bash
cd ~/workspace/proxmox/terraform
terraform apply
# Note the IP address

cd ../ansible
vim inventory/hosts.yml  # Add new VM
ansible-playbook playbooks/01-initial-setup.yml -l new-host
ansible-playbook playbooks/02-install-docker.yml -l new-host
```

### Update Application

```bash
# Automatic (via GitHub)
git push origin main

# Manual
cd ~/workspace/proxmox/ansible
ansible-playbook playbooks/04-deploy-flask-app.yml
```

### System Maintenance

```bash
# Update all systems
cd ~/workspace/proxmox/ansible
ansible-playbook playbooks/99-maintenance.yml

# Update specific host
ansible-playbook playbooks/99-maintenance.yml -l docker-host-1
```

### Troubleshooting Deployment

```bash
# Check runner
ssh ubuntu@vm-ip
cd ~/actions-runner
./svc.sh status

# Check application
docker compose ps
docker compose logs

# Restart application
docker compose restart

# Full rebuild
docker compose down
docker compose up -d --build
```

## SSH Shortcuts

Add to `~/.ssh/config`:

```
Host docker-host-1
    HostName 10.0.0.100
    User ubuntu
    IdentityFile ~/.ssh/proxmox_id_rsa

Host proxmox
    HostName 10.0.0.50
    User root
    IdentityFile ~/.ssh/id_rsa
```

Then connect with:
```bash
ssh docker-host-1
ssh proxmox
```

## Useful Ad-Hoc Commands

```bash
cd ~/workspace/proxmox/ansible

# Check disk space
ansible all -m command -a "df -h"

# Check memory
ansible all -m command -a "free -h"

# Check uptime
ansible all -m command -a "uptime"

# Restart service
ansible all -m systemd -a "name=docker state=restarted" -b

# Copy file to all hosts
ansible all -m copy -a "src=/local/file dest=/remote/file" -b

# Install package
ansible all -m apt -a "name=htop state=present" -b

# Check Docker status
ansible docker_hosts -m command -a "docker ps"

# Gather IP addresses
ansible all -m shell -a "hostname -I"
```

## Monitoring Commands

```bash
# On VM
ssh ubuntu@vm-ip

# System resources
htop              # Interactive process viewer
docker stats      # Container resource usage
journalctl -f     # System logs
dmesg -T         # Kernel messages

# Application health
curl localhost:5001/health
curl localhost:5001/test-db

# Network
netstat -tulpn   # Open ports
ss -tulpn        # Socket statistics
```

## File Locations

### Terraform
- Config: `~/workspace/proxmox/terraform/terraform.tfvars`
- State: `~/workspace/proxmox/terraform/terraform.tfstate`

### Ansible
- Inventory: `~/workspace/proxmox/ansible/inventory/hosts.yml`
- Config: `~/workspace/proxmox/ansible/ansible.cfg`
- Playbooks: `~/workspace/proxmox/ansible/playbooks/`

### On VM
- Runner: `~/actions-runner/`
- Apps: `~/apps/`
- Logs: `/var/log/apps/`
- Docker config: `/etc/docker/daemon.json`

## Environment Variables

### GitHub Secrets (required)
- `MYSQL_HOST`
- `MYSQL_USER`
- `MYSQL_PASSWORD`
- `MYSQL_DB`

### Terraform Variables (terraform.tfvars)
- `proxmox_api_url`
- `proxmox_user`
- `proxmox_password`
- `ssh_public_key`

### Ansible Variables (inventory/hosts.yml)
- `ansible_host`
- `github_repo`
- `runner_name`

## Quick Fixes

### Runner Won't Start

```bash
ssh ubuntu@vm-ip
cd ~/actions-runner
sudo ./svc.sh stop
./config.sh remove --token YOUR_REMOVAL_TOKEN
# Get new registration token from GitHub
./config.sh --url https://github.com/USER/REPO --token NEW_TOKEN
sudo ./svc.sh install
sudo ./svc.sh start
```

### Container Won't Start

```bash
ssh ubuntu@vm-ip
cd ~/apps/flaskApp
docker compose down
docker compose logs
# Fix issues in docker-compose.yml or .env
docker compose up -d
```

### VM Out of Space

```bash
ssh ubuntu@vm-ip
docker system prune -af --volumes
sudo apt autoremove
sudo apt clean
```

### Lost VM IP Address

```bash
cd ~/workspace/proxmox/terraform
terraform output

# Or on Proxmox
ssh root@proxmox-ip
qm list
```

## Emergency Recovery

### Terraform State Lost

```bash
cd ~/workspace/proxmox/terraform
terraform import proxmox_vm_qemu.docker_host[0] pve/qemu/VM_ID
```

### Complete Rebuild

```bash
# Destroy everything
cd ~/workspace/proxmox/terraform
terraform destroy

# Recreate
terraform apply

# Reconfigure
cd ../ansible
# Update inventory with new IPs
ansible-playbook playbooks/01-initial-setup.yml
ansible-playbook playbooks/02-install-docker.yml
ansible-playbook playbooks/03-setup-github-runner.yml
```

## Performance Tuning

### VM Resources

```hcl
# terraform.tfvars
vm_cores = 4
vm_memory = 8192
disk_size = "64G"
```

### Docker Limits

```yaml
# docker-compose.yml
services:
  flask:
    deploy:
      resources:
        limits:
          cpus: '2'
          memory: 2G
        reservations:
          memory: 1G
```

## Backup Commands

```bash
# Backup Terraform state
cp terraform/terraform.tfstate terraform/terraform.tfstate.backup

# Backup Ansible inventory
cp ansible/inventory/hosts.yml ansible/inventory/hosts.yml.backup

# Backup on VM
ssh ubuntu@vm-ip
cd ~/apps/flaskApp
docker compose exec mysql mysqldump -u admin -p flask_db > backup.sql
```

## URLs Reference

- Proxmox UI: `https://proxmox-ip:8006`
- GitHub Actions: `https://github.com/USER/REPO/actions`
- GitHub Runners: `https://github.com/USER/REPO/settings/actions/runners`
- Application: `http://vm-ip:5001`
- Health Check: `http://vm-ip:5001/health`
- DB Test: `http://vm-ip:5001/test-db`

# Complete Setup Guide: Proxmox Homelab with Terraform & Ansible

This guide walks you through setting up a complete homelab infrastructure from scratch.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Install Required Tools](#install-required-tools)
3. [Prepare Proxmox](#prepare-proxmox)
4. [Setup Terraform](#setup-terraform)
5. [Setup Ansible](#setup-ansible)
6. [Deploy Your First Application](#deploy-your-first-application)
7. [Verification](#verification)
8. [Next Steps](#next-steps)

---

## Prerequisites

### What You'll Need

- **Proxmox VE Server** (physical or VM)
  - Accessible via network
  - Version 7.0 or higher
  - Root access

- **Local Computer** (macOS, Linux, or WSL on Windows)
  - Internet connection
  - SSH client
  - ~500MB free space

- **GitHub Account**
  - For hosting your application code
  - For GitHub Actions

### Time Estimate

- First-time setup: **60-90 minutes**
- Subsequent deployments: **5-10 minutes**

---

## Install Required Tools

### macOS

```bash
# Install Homebrew (if not already installed)
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install Terraform
brew tap hashicorp/tap
brew install hashicorp/tap/terraform

# Install Ansible
brew install ansible

# Verify installations
terraform --version
ansible --version
```

### Linux (Ubuntu/Debian)

```bash
# Install Terraform
wget -O- https://apt.releases.hashicorp.com/gpg | sudo gpg --dearmor -o /usr/share/keyrings/hashicorp-archive-keyring.gpg
echo "deb [signed-by=/usr/share/keyrings/hashicorp-archive-keyring.gpg] https://apt.releases.hashicorp.com $(lsb_release -cs) main" | sudo tee /etc/apt/sources.list.d/hashicorp.list
sudo apt update && sudo apt install terraform

# Install Ansible
sudo apt update
sudo apt install software-properties-common
sudo add-apt-repository --yes --update ppa:ansible/ansible
sudo apt install ansible

# Verify installations
terraform --version
ansible --version
```

### Windows (WSL2)

```bash
# Use the Linux instructions above in WSL2
# Ensure WSL2 is installed first:
wsl --install
```

---

## Prepare Proxmox

### 1. Create Cloud-Init Template

SSH into your Proxmox server:

```bash
ssh root@YOUR-PROXMOX-IP
```

Download Ubuntu cloud image:

```bash
# Create directory for images
mkdir -p /var/lib/vz/template/iso

# Download Ubuntu 22.04 cloud image
cd /var/lib/vz/template/iso
wget https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-amd64.img
```

Create the VM template:

```bash
# Create VM (ID 9000, you can change this)
qm create 9000 \
  --name ubuntu-cloud-template \
  --memory 2048 \
  --cores 2 \
  --net0 virtio,bridge=vmbr0

# Import the disk
qm importdisk 9000 jammy-server-cloudimg-amd64.img local-lvm

# Attach the disk
qm set 9000 --scsihw virtio-scsi-pci --scsi0 local-lvm:vm-9000-disk-0

# Configure boot
qm set 9000 --boot c --bootdisk scsi0

# Add cloud-init drive
qm set 9000 --ide2 local-lvm:cloudinit

# Configure serial console
qm set 9000 --serial0 socket --vga serial0

# Enable QEMU guest agent
qm set 9000 --agent enabled=1

# Resize disk (optional, make it bigger)
qm resize 9000 scsi0 +30G

# Convert to template
qm template 9000
```

### 2. Create API User (Recommended)

For better security, create a dedicated API user:

```bash
# Create user
pveum user add terraform@pve

# Create password
pveum passwd terraform@pve

# Create role
pveum role add TerraformRole -privs "VM.Allocate VM.Clone VM.Config.CDROM VM.Config.CPU VM.Config.Cloudinit VM.Config.Disk VM.Config.HWType VM.Config.Memory VM.Config.Network VM.Config.Options VM.Monitor VM.Audit VM.PowerMgmt Datastore.AllocateSpace Datastore.Audit"

# Assign role to user
pveum aclmod / -user terraform@pve -role TerraformRole
```

**Alternative**: Use `root@pam` with your root password (less secure but simpler).

---

## Setup Terraform

### 1. Generate SSH Key Pair

If you don't have an SSH key:

```bash
# Generate new SSH key
ssh-keygen -t rsa -b 4096 -C "proxmox-homelab" -f ~/.ssh/proxmox_id_rsa

# Copy public key to clipboard (macOS)
cat ~/.ssh/proxmox_id_rsa.pub | pbcopy

# Or display it
cat ~/.ssh/proxmox_id_rsa.pub
```

### 2. Configure Terraform

```bash
cd ~/workspace/proxmox/terraform

# Copy example configuration
cp terraform.tfvars.example terraform.tfvars

# Edit configuration
vim terraform.tfvars
```

**Update `terraform.tfvars` with your values:**

```hcl
# Proxmox Connection
proxmox_api_url       = "https://10.0.0.50:8006/api2/json"  # Your Proxmox IP
proxmox_user          = "terraform@pve"                         # Or root@pam
proxmox_password      = "your-password"
proxmox_tls_insecure  = true
proxmox_node          = "pve"                                   # Your node name

# VM Configuration
vm_count              = 1
vm_name_prefix        = "docker-host"
template_name         = "ubuntu-cloud-template"
vm_cores              = 2
vm_memory             = 4096
vm_memory_min         = 2048
disk_size             = "32G"
storage_pool          = "local-lvm"

# Network Configuration
network_bridge        = "vmbr0"
use_dhcp              = true

# Cloud-init Configuration
ssh_public_key        = "ssh-rsa AAAAB3NzaC1yc2EA... your-key-here"
vm_user               = "ubuntu"
```

### 3. Deploy VM

```bash
# Initialize Terraform
terraform init

# Preview what will be created
terraform plan

# Create the VM
terraform apply

# When prompted, type 'yes'
```

**Save the output!** It will show your VM's IP address:

```
vm_ip_addresses = {
  "docker-host-1" = "10.0.0.100"
}
```

### 4. Verify VM Creation

```bash
# Test SSH connection (use the IP from Terraform output)
ssh -i ~/.ssh/proxmox_id_rsa ubuntu@10.0.0.100

# If successful, you should be logged in to the VM
# Exit with: exit
```

---

## Setup Ansible

### 1. Configure Inventory

```bash
cd ~/workspace/proxmox/ansible

# Edit inventory with your VM's IP
vim inventory/hosts.yml
```

**Update the IP address:**

```yaml
docker_hosts:
  hosts:
    docker-host-1:
      ansible_host: 10.0.0.100  # IP from Terraform output
```

### 2. Configure SSH for Ansible

Add to your `~/.ssh/config`:

```bash
vim ~/.ssh/config
```

Add:

```
Host docker-host-1
    HostName 10.0.0.100
    User ubuntu
    IdentityFile ~/.ssh/proxmox_id_rsa
    StrictHostKeyChecking no
```

### 3. Test Ansible Connection

```bash
# Ping all hosts
ansible all -m ping

# Expected output:
# docker-host-1 | SUCCESS => {
#     "changed": false,
#     "ping": "pong"
# }
```

### 4. Run Setup Playbooks

Run playbooks in order:

**Step 1: Initial Setup (security, firewall, system packages)**

```bash
ansible-playbook playbooks/01-initial-setup.yml
```

This will:
- Update system packages
- Configure firewall (UFW)
- Setup fail2ban
- Harden SSH
- Create application directories

**Step 2: Install Docker**

```bash
ansible-playbook playbooks/02-install-docker.yml
```

This will:
- Install Docker CE
- Install Docker Compose
- Configure Docker daemon
- Add ubuntu user to docker group

**Step 3: Setup GitHub Actions Runner**

First, get your runner token:

1. Go to: `https://github.com/YOUR-USERNAME/YOUR-REPO/settings/actions/runners/new`
2. Copy the token (starts with `AAAA...`)

```bash
ansible-playbook playbooks/03-setup-github-runner.yml
```

When prompted, paste your runner token.

This will:
- Download GitHub Actions runner
- Configure and register runner
- Install as systemd service
- Start the runner

**Verify runner is active:**

Go to `https://github.com/YOUR-USERNAME/YOUR-REPO/settings/actions/runners`

You should see your runner listed as "Idle".

---

## Deploy Your First Application

### 1. Configure GitHub Secrets

Add these secrets to your repository:

1. Go to: `https://github.com/YOUR-USERNAME/YOUR-REPO/settings/secrets/actions`
2. Click "New repository secret"
3. Add:
   - `MYSQL_HOST` = `mysql`
   - `MYSQL_USER` = `admin`
   - `MYSQL_PASSWORD` = `your-secure-password`
   - `MYSQL_DB` = `flask_db`

### 2. Update Ansible Variables

```bash
cd ~/workspace/proxmox/ansible

# Edit inventory
vim inventory/hosts.yml
```

Update GitHub repo details:

```yaml
docker_hosts:
  vars:
    github_repo: "yourusername/flaskApp"  # Your actual repo
    runner_name: "proxmox-runner-1"
```

### 3. Test Manual Deployment

```bash
# Deploy Flask app manually first
ansible-playbook playbooks/04-deploy-flask-app.yml
```

This will:
- Clone your repository
- Create .env file
- Build and start Docker containers
- Verify health endpoint

### 4. Verify Deployment

```bash
# Check if containers are running
ssh ubuntu@10.0.0.100
docker ps

# Test the application
curl http://10.0.0.100:5001/health
curl http://10.0.0.100:5001/test-db

# View logs
docker compose logs -f
```

### 5. Test GitHub Actions Deployment

Make a small change to your code:

```bash
cd ~/workspace/flaskApp

# Make a change
echo "# Test deployment" >> README.md

# Commit and push
git add .
git commit -m "Test automatic deployment"
git push origin main
```

Watch the deployment:

1. Go to: `https://github.com/YOUR-USERNAME/YOUR-REPO/actions`
2. You should see the workflow running
3. It should complete successfully
4. Verify: `curl http://10.0.0.100:5001/health`

---

## Verification

### Checklist

- [ ] Terraform can create VMs on Proxmox
- [ ] Can SSH into VM with key
- [ ] Ansible can connect to VM
- [ ] Docker is installed and running
- [ ] GitHub runner is active
- [ ] Flask app responds to HTTP requests
- [ ] Database connection works
- [ ] GitHub Actions deploys automatically

### Test Commands

```bash
# Test VM
ssh ubuntu@10.0.0.100 'docker --version'

# Test application
curl http://10.0.0.100:5001/health

# Test database
curl http://10.0.0.100:5001/test-db

# Test runner
ssh ubuntu@10.0.0.100 'cd ~/actions-runner && ./svc.sh status'
```

---

## Next Steps

### Scale Your Infrastructure

**Add More VMs:**

```hcl
# In terraform/terraform.tfvars
vm_count = 3
```

Then: `terraform apply`

**Deploy Different Apps:**

1. Update `inventory/hosts.yml` with new app groups
2. Create new playbooks for different applications
3. Configure separate GitHub repos/runners

### Improve Security

**Setup Reverse Proxy:**

```bash
# Install Nginx/Traefik for HTTPS
# Configure SSL certificates with Let's Encrypt
```

**Setup Monitoring:**

```bash
# Deploy Prometheus + Grafana
# Monitor Docker containers
# Alert on failures
```

**Backup Configuration:**

```bash
# Backup Terraform state
# Backup application data
# Document restore procedures
```

### Advanced Patterns

**Multi-Environment Setup:**

- Create separate inventories for dev/staging/prod
- Use Ansible vault for secrets
- Implement blue-green deployments

**Database Replication:**

- Setup MySQL master-slave
- Automated backups
- Point-in-time recovery

**Load Balancing:**

- Deploy multiple app instances
- HAProxy/Nginx load balancer
- Session persistence

---

## Troubleshooting

### Common Issues

**Terraform: "Template not found"**

```bash
# List templates on Proxmox
ssh root@proxmox-ip "qm list | grep template"

# Update template_name in terraform.tfvars
```

**Ansible: "Permission denied"**

```bash
# Ensure SSH key is added to ssh-agent
ssh-add ~/.ssh/proxmox_id_rsa

# Test SSH manually
ssh -i ~/.ssh/proxmox_id_rsa ubuntu@vm-ip
```

**Runner: "Not appearing in GitHub"**

```bash
# Check runner service
ssh ubuntu@vm-ip
cd ~/actions-runner
./svc.sh status

# Restart if needed
sudo ./svc.sh stop
sudo ./svc.sh start
```

**Docker: "Permission denied"**

```bash
# Add user to docker group (if not already)
ansible docker_hosts -m user -a "name=ubuntu groups=docker append=yes" -b

# OR manually:
ssh ubuntu@vm-ip
sudo usermod -aG docker ubuntu

# Log out and back in
exit
ssh ubuntu@vm-ip
```

### Getting Help

- Check logs: `docker compose logs`
- Ansible verbose: `ansible-playbook -vvv playbook.yml`
- Terraform debug: `TF_LOG=DEBUG terraform apply`

---

## Conclusion

You now have a production-ready homelab setup with:

✅ Infrastructure as Code (Terraform)
✅ Configuration Management (Ansible)
✅ Continuous Deployment (GitHub Actions)
✅ Containerized Applications (Docker)
✅ Security Hardening (Firewall, SSH, fail2ban)

**Enjoy your homelab!** 🚀

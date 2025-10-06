# Proxmox Installation Guide - PC with MSI MPG X670E CARBON WIFI

## Overview

This guide walks through installing Proxmox VE on your PC, which currently has Windows 11 installed.

**Motherboard:** MSI MPG X670E CARBON WIFI (AMD AM5)
- ✅ Excellent for virtualization
- ✅ Supports AMD-V (hardware virtualization)
- ✅ UEFI BIOS
- ✅ Multiple M.2 slots (good for VMs)

---

## Important Decisions

### Option 1: Wipe Windows 11 (Recommended for Proxmox)

**Pros:**
- ✅ Full disk for VMs
- ✅ Better performance
- ✅ Simpler setup

**Cons:**
- ❌ Windows 11 will be deleted
- ❌ Need to backup any data first

**Best if:** You want dedicated virtualization server

### Option 2: Dual Boot (Advanced)

**Pros:**
- ✅ Keep Windows 11
- ✅ Can switch between them

**Cons:**
- ❌ More complex setup
- ❌ Less disk space for VMs
- ❌ Need to reboot to switch

**Best if:** You need Windows occasionally

### Recommendation

**Wipe Windows 11** - Proxmox works best as dedicated server. You can run Windows 11 as a VM in Proxmox if needed!

---

## Prerequisites

### Data Backup (IMPORTANT!)

Before proceeding, backup any important data from Windows:

- [ ] Documents
- [ ] Photos
- [ ] Game saves
- [ ] Application data
- [ ] Browser bookmarks/passwords

**Proxmox installation will erase the disk!**

### What You Need

- [ ] USB drive (8GB minimum)
- [ ] Ethernet cable (WiFi setup is harder)
- [ ] Keyboard and monitor (for installation)
- [ ] Internet connection

---

## Step 1: Create Bootable USB (On Mac)

### Download Proxmox ISO

```bash
# Visit: https://www.proxmox.com/en/downloads
# Download latest Proxmox VE ISO (currently 8.2)

cd ~/Downloads
# After downloading from website
ls -lh proxmox-ve_*.iso
```

### Find USB Drive

```bash
# Insert USB drive
# Find the disk identifier
diskutil list

# Look for your USB drive (e.g., /dev/disk2, /dev/disk4)
# NOTE THE NUMBER - you'll use it in next step
```

Example output:
```
/dev/disk4 (external, physical):
   #:                       TYPE NAME                    SIZE       IDENTIFIER
   0:     FDisk_partition_scheme                        *16.0 GB    disk4
   1:                 DOS_FAT_32 USB_DRIVE               16.0 GB    disk4s1
```

In this example, the USB is `/dev/disk4`

### Unmount USB (Don't Eject!)

```bash
# Replace diskN with your disk number
diskutil unmountDisk /dev/diskN

# Example:
diskutil unmountDisk /dev/disk4
```

### Write ISO to USB

```bash
# DANGER: This will erase the USB drive!
# Double-check the disk number!

sudo dd if=~/Downloads/proxmox-ve_*.iso of=/dev/rdiskN bs=1m

# Example:
sudo dd if=~/Downloads/proxmox-ve_8.2-1.iso of=/dev/rdisk4 bs=1m

# This will take 5-10 minutes
# You won't see progress - be patient!
```

**Note:** Use `/dev/rdiskN` (with the 'r') for faster writing.

### Eject USB

```bash
diskutil eject /dev/diskN

# Example:
diskutil eject /dev/disk4
```

---

## Step 2: Prepare PC Hardware

### Check BIOS Settings (MSI MPG X670E)

1. **Insert USB drive into PC**
2. **Power on PC**
3. **Press DELETE repeatedly** during boot to enter BIOS

### BIOS Settings to Verify/Change

**Enable Virtualization:**
- OC → CPU Features → SVM Mode → **Enabled** (AMD-V)
- OC → CPU Features → IOMMU → **Enabled** (for PCI passthrough)

**Boot Settings:**
- Settings → Boot → Boot Mode → **UEFI**
- Settings → Boot → Secure Boot → **Disabled** (for now)

**Save & Exit:**
- Press F10 to save and exit

---

## Step 3: Boot from USB

### Enter Boot Menu

1. **Restart PC**
2. **Press F11 repeatedly** during boot (MSI boot menu key)
3. **Select your USB drive** from boot menu
4. **Press Enter**

Proxmox installer should load (text menu)

---

## Step 4: Install Proxmox

### Installation Wizard

**1. Start Installation**
- Select: "Install Proxmox VE (Graphical)"
- Press Enter

**2. EULA**
- Read End User License Agreement
- Click: "I agree"

**3. Target Disk Selection**
- **WARNING: This will erase the selected disk!**
- Select your main disk (NVMe/SSD where Windows was)
- Filesystem: **ext4** (recommended) or **ZFS** (advanced)
- Click: "Next"

**4. Country, Time Zone, and Keyboard**
- Country: United States
- Time zone: America/New_York (or your timezone)
- Keyboard Layout: en-us
- Click: "Next"

**5. Administration Password**
- **SAVE THIS PASSWORD!** You'll need it for everything
- Password: [choose strong password]
- Confirm: [same password]
- Email: your-email@example.com (for notifications)
- Click: "Next"

**6. Network Configuration**

This is IMPORTANT for Terraform/Ansible!

- **Management Interface:** Select your Ethernet adapter
- **Hostname (FQDN):** pve.local (or pve.yourdomain.com)
- **IP Address:** 10.0.0.50 (or static IP in your network)
- **Netmask:** 255.255.255.0 (or /24)
- **Gateway:** 10.0.0.1 (your router IP)
- **DNS Server:** 8.8.8.8 (or your router IP)

**WRITE DOWN THESE VALUES!** You need them for Terraform.

Click: "Next"

**7. Summary**
- Review all settings
- Click: "Install"

**8. Installation**
- Takes 5-10 minutes
- Progress bar will show status

**9. Complete**
- Remove USB drive
- Click: "Reboot"

---

## Step 5: First Boot & Access

### After Reboot

You'll see a terminal screen with:

```
Welcome to the Proxmox Virtual Environment.

Please use your web browser to configure this server:

  https://10.0.0.50:8006

To log in, use:
  Username: root
  Password: [password you set]
```

### Access Web Interface (From Your Mac)

1. Open browser: `https://10.0.0.50:8006`
2. **Certificate Warning:** Click "Advanced" → "Proceed" (self-signed cert)
3. **Login:**
   - Username: `root`
   - Password: [your password]
   - Realm: `Linux PAM standard authentication`
4. Click: "Login"

### First Login Popup

You'll see: "No valid subscription"

- This is normal for free version
- Click: "OK"
- You can disable this popup later

---

## Step 6: Initial Configuration

### Update System

In Proxmox web UI:

1. **Select your node** (pve) in left sidebar
2. Click: **"Shell"** button (top right)
3. Run updates:

```bash
# Update package lists
apt update

# Upgrade all packages
apt dist-upgrade -y

# Reboot
reboot
```

Wait for reboot, then log back in.

### Disable Enterprise Repository (Free Version)

```bash
# In Proxmox shell
# Disable enterprise repo
echo "# deb https://enterprise.proxmox.com/debian/pve bookworm pve-enterprise" > /etc/apt/sources.list.d/pve-enterprise.list

# Enable no-subscription repo
echo "deb http://download.proxmox.com/debian/pve bookworm pve-no-subscription" > /etc/apt/sources.list.d/pve-no-subscription.list

# Update
apt update
```

### Remove Subscription Nag (Optional)

```bash
# Backup original file
cp /usr/share/javascript/proxmox-widget-toolkit/proxmoxlib.js /usr/share/javascript/proxmox-widget-toolkit/proxmoxlib.js.bak

# Remove nag
sed -Ezi.bak "s/(Ext.Msg.show\(\{\s+title: gettext\('No valid sub)/void\(\{ \/\/\1/g" /usr/share/javascript/proxmox-widget-toolkit/proxmoxlib.js

# Restart web service
systemctl restart pveproxy
```

Refresh browser - no more popup!

---

## Step 7: Create API User for Terraform

### Via Web UI

1. **Datacenter** → **Permissions** → **Users**
2. Click: **Add**
   - User name: `terraform`
   - Realm: `Proxmox VE authentication server`
   - Password: [set strong password]
   - Click: "Add"

3. **Datacenter** → **Permissions** → **Add** → **User Permission**
   - Path: `/`
   - User: `terraform@pve`
   - Role: `Administrator`
   - Click: "Add"

### Via Shell (Alternative)

```bash
# Create user
pveum user add terraform@pve --password YourStrongPassword

# Assign admin role
pveum acl modify / -user terraform@pve -role Administrator
```

**SAVE THESE CREDENTIALS!** You need them for Terraform.

---

## Step 8: Create Cloud-Init Template

This is required for Terraform to create VMs.

### Download Ubuntu Cloud Image

```bash
# In Proxmox shell
cd /var/lib/vz/template/iso

# Download Ubuntu 22.04 (Jammy) cloud image
wget https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-amd64.img
```

### Create VM Template

```bash
# Create VM (ID 9000)
qm create 9000 --name ubuntu-cloud-template --memory 2048 --cores 2 --net0 virtio,bridge=vmbr0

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

# Resize disk (make it larger - optional)
qm resize 9000 scsi0 +30G

# Convert to template
qm template 9000
```

**Verify:** In web UI, you should see "ubuntu-cloud-template" with a template icon.

---

## Information to Save for Terraform

Create a file with this info:

```bash
# Proxmox Connection
PROXMOX_IP=10.0.0.50
PROXMOX_API_URL=https://10.0.0.50:8006/api2/json
PROXMOX_NODE=pve
PROXMOX_USER=terraform@pve
PROXMOX_PASSWORD=[your terraform user password]

# Template
TEMPLATE_NAME=ubuntu-cloud-template
TEMPLATE_ID=9000

# Network
NETWORK_BRIDGE=vmbr0
GATEWAY=10.0.0.1
DNS=8.8.8.8

# Storage
STORAGE_POOL=local-lvm
```

---

## Update Terraform Configuration

Edit `~/workspace/proxmox/terraform/terraform.tfvars`:

```hcl
# Proxmox Connection
proxmox_api_url       = "https://10.0.0.50:8006/api2/json"
proxmox_user          = "terraform@pve"
proxmox_password      = "YOUR_TERRAFORM_PASSWORD"
proxmox_tls_insecure  = true
proxmox_node          = "pve"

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
ssh_public_key        = "YOUR_SSH_PUBLIC_KEY"
vm_user               = "ubuntu"
```

---

## Generate SSH Key (If Needed)

```bash
# On your Mac
ssh-keygen -t rsa -b 4096 -C "proxmox-homelab" -f ~/.ssh/proxmox_id_rsa

# Get public key
cat ~/.ssh/proxmox_id_rsa.pub
# Copy this to terraform.tfvars (ssh_public_key)
```

---

## Test Your Setup

### Test Proxmox Access

```bash
# From your Mac
curl -k https://10.0.0.50:8006/api2/json

# Should return JSON with "data" field
```

### Test Terraform

```bash
cd ~/workspace/proxmox/terraform

# Initialize
terraform init

# Plan (preview)
terraform plan

# If successful, you're ready!
```

---

## MSI X670E Specific Notes

### IOMMU Groups (for GPU/PCI Passthrough)

Your motherboard supports excellent PCI passthrough. To enable:

**In Proxmox shell:**

```bash
# Edit GRUB
nano /etc/default/grub

# Find line: GRUB_CMDLINE_LINUX_DEFAULT="quiet"
# Change to:
GRUB_CMDLINE_LINUX_DEFAULT="quiet amd_iommu=on iommu=pt"

# Save (Ctrl+X, Y, Enter)

# Update GRUB
update-grub

# Load modules
echo "vfio" >> /etc/modules
echo "vfio_iommu_type1" >> /etc/modules
echo "vfio_pci" >> /etc/modules
echo "vfio_virqfd" >> /etc/modules

# Reboot
reboot
```

### Check IOMMU Groups

```bash
# After reboot
pvesh get /nodes/pve/hardware/pci --pci-class-blacklist ""

# Should show all PCI devices with IOMMU groups
```

---

## Network Configuration

### Default Network (vmbr0)

Proxmox creates a bridge `vmbr0` automatically:

```
Internet → Router (10.0.0.1)
              ↓
          Your PC (10.0.0.50)
              ↓
          vmbr0 (bridge)
              ↓
          VMs (10.0.0.100+)
```

VMs get IPs on same network as your Mac.

### Multiple Networks (Advanced)

If you want isolated networks:

1. **Datacenter** → **pve** → **Network**
2. Click: **Create** → **Linux Bridge**
3. Configure second bridge (vmbr1)

---

## Troubleshooting

### Can't Access Web UI

```bash
# Check Proxmox status (from PC directly)
systemctl status pveproxy
systemctl status pvedaemon

# Check IP
ip addr show

# Restart services
systemctl restart pveproxy pvedaemon
```

### Network Issues

```bash
# Check bridge
ip link show vmbr0

# Check firewall
iptables -L
```

### Template Issues

```bash
# List templates
qm list | grep template

# Recreate if needed
qm destroy 9000
# Then run create commands again
```

---

## Next Steps

After Proxmox is installed:

1. ✅ Access web UI: https://10.0.0.50:8006
2. ✅ Create cloud-init template
3. ✅ Create Terraform user
4. ✅ Update terraform.tfvars with Proxmox info
5. ✅ Test: `terraform plan`
6. ✅ Create first VM: `terraform apply`
7. ✅ Setup with Ansible

---

## Important Info to Save

Create a secure note with:

```
Proxmox Root Password: [password]
Proxmox IP: 10.0.0.50
Proxmox Web UI: https://10.0.0.50:8006
Terraform User: terraform@pve
Terraform Password: [password]
Template Name: ubuntu-cloud-template
SSH Key: ~/.ssh/proxmox_id_rsa
```

---

## Optional: Windows 11 as VM

If you want Windows 11 back as a VM:

1. Create new VM in Proxmox
2. Upload Windows 11 ISO
3. Install normally
4. Can even do GPU passthrough for gaming!

This is better than dual boot - you can run Windows while Proxmox is running!

---

## Resources

- Proxmox Docs: https://pve.proxmox.com/pve-docs/
- Proxmox Forums: https://forum.proxmox.com/
- Your automation: ~/workspace/proxmox/

**Ready to install! Good luck!** 🚀

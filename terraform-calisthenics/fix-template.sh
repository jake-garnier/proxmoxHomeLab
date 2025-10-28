#!/bin/bash
# Script to recreate Ubuntu cloud-init template with proper SSH key support

echo "This script will recreate the cloud-init template (VM 9000) on Proxmox"
echo "Run this on your Proxmox server (ssh root@<PROXMOX_HOST> - see .secrets)"
echo ""
echo "Commands to run:"
echo ""
cat << 'EOF'
# Stop and remove old template if exists
qm stop 9000 2>/dev/null || true
qm destroy 9000 2>/dev/null || true

# Download latest Ubuntu cloud image
cd /tmp
wget https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-amd64.img -O ubuntu-22.04-cloudimg.img

# Create new VM
qm create 9000 \
  --name ubuntu-cloud-template \
  --memory 2048 \
  --cores 2 \
  --net0 virtio,bridge=vmbr0

# Import the disk
qm importdisk 9000 ubuntu-22.04-cloudimg.img local-lvm

# Configure the VM
qm set 9000 --scsihw virtio-scsi-pci --scsi0 local-lvm:vm-9000-disk-0
qm set 9000 --boot c --bootdisk scsi0
qm set 9000 --ide2 local-lvm:cloudinit
qm set 9000 --serial0 socket --vga serial0
qm set 9000 --agent enabled=1

# Important: Enable SSH password authentication for cloud-init
qm set 9000 --ciuser ubuntu
qm set 9000 --sshkeys /dev/null

# Convert to template
qm template 9000

echo "Template created successfully!"
echo "Now run terraform apply again"
EOF

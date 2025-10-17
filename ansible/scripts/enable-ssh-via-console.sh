#!/bin/bash

# Enable SSH password authentication via Proxmox console
# Usage: ./enable-ssh-via-console.sh <vm_id> <vm_password> <proxmox_password>

VM_ID=$1
VM_PASSWORD=$2
PROXMOX_PASSWORD=$3
PROXMOX_HOST="10.0.0.50"

# Use expect to automate console interaction
expect << EOF
set timeout 30
spawn sh -c "SSHPASS='$PROXMOX_PASSWORD' sshpass -e ssh -o StrictHostKeyChecking=no -o PreferredAuthentications=password -o PubkeyAuthentication=no root@$PROXMOX_HOST 'qm terminal $VM_ID'"

expect "login:"
send "ubuntu\r"

expect "Password:"
send "$VM_PASSWORD\r"

expect "*@*"
send "echo '$VM_PASSWORD' | sudo -S sed -i 's/#\\?PasswordAuthentication.*/PasswordAuthentication yes/' /etc/ssh/sshd_config\r"

expect "*@*"
send "echo '$VM_PASSWORD' | sudo -S sed -i 's/KbdInteractiveAuthentication no/KbdInteractiveAuthentication yes/' /etc/ssh/sshd_config\r"

expect "*@*"
send "echo '$VM_PASSWORD' | sudo -S systemctl restart sshd\r"

expect "*@*"
send "echo '$VM_PASSWORD' | sudo -S apt-get update\r"

expect "*@*"
send "echo '$VM_PASSWORD' | sudo -S apt-get install -y qemu-guest-agent\r"

expect "*@*"
send "echo '$VM_PASSWORD' | sudo -S systemctl start qemu-guest-agent\r"

expect "*@*"
send "echo '$VM_PASSWORD' | sudo -S systemctl enable qemu-guest-agent\r"

expect "*@*"
send "exit\r"

EOF

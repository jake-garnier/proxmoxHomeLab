terraform {
  required_version = ">= 1.0"
  required_providers {
    proxmox = {
      source  = "bpg/proxmox"
      version = "~> 0.68"
    }
  }
}

provider "proxmox" {
  endpoint = var.proxmox_api_url
  username = var.proxmox_user
  password = var.proxmox_password
  insecure = var.proxmox_tls_insecure
}

# VM with one or more physical GPUs passed through in full (no vGPU).
# The host must release the GPUs (vfio-pci) before this VM can claim them.
resource "proxmox_virtual_environment_vm" "gpu_vm" {
  name      = var.vm_name
  node_name = var.proxmox_node

  # UEFI + q35 are required for reliable multi-GPU PCIe passthrough
  bios    = "ovmf"
  machine = "q35"

  clone {
    vm_id = var.template_vm_id
  }

  agent {
    enabled = true
  }

  cpu {
    cores = var.vm_cores
    type  = "host"
  }

  memory {
    dedicated = var.vm_memory
  }

  # EFI disk required for UEFI (ovmf) boot
  efi_disk {
    datastore_id = var.storage_pool
    file_format  = "raw"
    type         = "4m"
  }

  # Pass through each GPU's whole function group, including HDMI audio.
  dynamic "hostpci" {
    for_each = var.gpu_pci_ids
    content {
      device = "hostpci${hostpci.key}"
      id     = hostpci.value
      pcie   = true
      rombar = false
    }
  }

  scsi_hardware = "virtio-scsi-single" # needed for iothread

  disk {
    datastore_id = var.storage_pool
    size         = parseint(replace(var.disk_size, "G", ""), 10)
    interface    = "scsi0"
    iothread     = true
  }

  network_device {
    bridge  = var.network_bridge
    vlan_id = var.vlan_tag != "" ? parseint(var.vlan_tag, 10) : null
  }

  initialization {
    datastore_id = var.storage_pool

    ip_config {
      ipv4 {
        address = var.use_dhcp ? "dhcp" : "${var.static_ip}/${var.ip_cidr}"
        gateway = var.use_dhcp ? null : var.gateway
      }
    }

    user_account {
      username = var.vm_user
      keys     = [trimspace(var.ssh_public_key)]
      password = var.vm_password != "" ? var.vm_password : null
    }

    dns {
      servers = [var.nameserver]
    }
  }

  # Resize disks in Proxmox after creation. Changing disk_size here does nothing
  # to an existing VM, which avoids replacing its disk by accident.
  lifecycle {
    ignore_changes = [
      network_device,
      disk,
    ]
  }
}

output "vm_ip_address" {
  value       = try(proxmox_virtual_environment_vm.gpu_vm.ipv4_addresses[1][0], "IP not available yet")
  description = "IP address of the VM"
}

output "vm_id" {
  value       = proxmox_virtual_environment_vm.gpu_vm.vm_id
  description = "VM ID in Proxmox"
}

output "vm_name" {
  value       = proxmox_virtual_environment_vm.gpu_vm.name
  description = "VM name"
}

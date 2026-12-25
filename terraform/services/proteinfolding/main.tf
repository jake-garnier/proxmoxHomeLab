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
  endpoint  = var.proxmox_api_url
  api_token = "${var.proxmox_user}=${var.proxmox_password}"
  insecure  = var.proxmox_tls_insecure
}

resource "proxmox_virtual_environment_vm" "proteinfolding_host" {
  depends_on = []
  name       = "proteinfolding-host"
  node_name  = var.proxmox_node

  # UEFI BIOS configuration for GPU passthrough/vGPU
  bios    = "ovmf"
  machine = "q35"

  clone {
    vm_id = 9000 # Template ID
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

  # EFI disk required for UEFI boot
  efi_disk {
    datastore_id = var.storage_pool
    file_format  = "raw"
    type         = "4m"
  }

  disk {
    datastore_id = var.storage_pool
    size         = parseint(replace(var.disk_size, "G", ""), 10)
    interface    = "scsi0"
    iothread     = true
  }

  # vGPU configuration
  # Note: vGPU (mdev) must be configured after the vGPU host driver is installed on host
  # We'll configure this manually after VM creation:
  # qm set <VM_ID> -hostpci0 0000:01:00.0,mdev=nvidia-82
  #
  # The mdev profile (nvidia-82) should be chosen based on your needs:
  # - nvidia-82 (GRID RTX6000-4Q): 4GB VRAM, good for ML/compute
  # - nvidia-83 (GRID RTX6000-8Q): 8GB VRAM, for heavy workloads
  # - nvidia-84 (GRID RTX6000-12Q): 12GB VRAM, maximum performance

  network_device {
    bridge  = var.network_bridge
    vlan_id = var.vlan_tag != "" ? parseint(var.vlan_tag, 10) : null
  }

  initialization {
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

  lifecycle {
    ignore_changes = [
      network_device,
      disk,
    ]
  }
}

output "vm_ip_address" {
  value       = try(proxmox_virtual_environment_vm.proteinfolding_host.ipv4_addresses[1][0], "IP not available yet")
  description = "IP address of proteinFolding VM"
}

output "vm_id" {
  value       = proxmox_virtual_environment_vm.proteinfolding_host.vm_id
  description = "VM ID in Proxmox"
}

output "vm_name" {
  value       = proxmox_virtual_environment_vm.proteinfolding_host.name
  description = "VM name"
}

output "vgpu_config_command" {
  value       = "qm set ${proxmox_virtual_environment_vm.proteinfolding_host.vm_id} -hostpci0 0000:01:00.0,mdev=nvidia-82"
  description = "Command to configure vGPU after the vGPU host driver is installed"
}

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

resource "proxmox_virtual_environment_vm" "dwscrapper_host" {
  depends_on = []
  name       = "dwscrapper-host"
  node_name  = var.proxmox_node

  # UEFI BIOS configuration for GPU passthrough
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

  # GPU passthrough configuration (NVIDIA RTX 2080 Ti)
  # Note: hostpci requires root privileges or mapped devices
  # We'll configure this manually after VM creation via SSH
  # hostpci {
  #   device  = "hostpci0"
  #   id      = "0000:01:00"
  #   pcie    = true
  #   rombar  = true
  #   xvga    = false
  # }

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
  value       = try(proxmox_virtual_environment_vm.dwscrapper_host.ipv4_addresses[1][0], "IP not available yet")
  description = "IP address of dwscrapper VM"
}

output "vm_id" {
  value       = proxmox_virtual_environment_vm.dwscrapper_host.vm_id
  description = "VM ID in Proxmox"
}

output "vm_name" {
  value       = proxmox_virtual_environment_vm.dwscrapper_host.name
  description = "VM name"
}

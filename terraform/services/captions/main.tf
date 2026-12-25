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

resource "proxmox_virtual_environment_vm" "captions_host" {
  depends_on = []
  name       = "captions-host"
  node_name  = var.proxmox_node
  machine    = "q35" # Required for PCIe passthrough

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
    floating  = var.vm_memory # Enable ballooning for accurate memory usage reporting
  }

  # GPU Passthrough (RTX 2080 Ti)
  hostpci {
    device = "hostpci0"
    id     = "0000:01:00.0"
    pcie   = true
    rombar = false
  }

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
  value       = try(proxmox_virtual_environment_vm.captions_host.ipv4_addresses[1][0], "IP not available yet")
  description = "IP address of Captions Service VM"
}

output "vm_id" {
  value       = proxmox_virtual_environment_vm.captions_host.vm_id
  description = "VM ID in Proxmox"
}

output "vm_name" {
  value       = proxmox_virtual_environment_vm.captions_host.name
  description = "VM name"
}

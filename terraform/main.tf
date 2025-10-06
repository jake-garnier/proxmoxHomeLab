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
  api_token = "${var.proxmox_user}=${var.proxmox_password}"
  insecure = var.proxmox_tls_insecure
}

resource "proxmox_virtual_environment_vm" "docker_host" {
  count       = var.vm_count
  name        = "${var.vm_name_prefix}-${count.index + 1}"
  node_name   = var.proxmox_node

  clone {
    vm_id = 9000  # Template ID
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

  disk {
    datastore_id = var.storage_pool
    size         = parseint(replace(var.disk_size, "G", ""), 10)
    interface    = "scsi0"
    iothread     = true
  }

  network_device {
    bridge = var.network_bridge
    vlan_id = var.vlan_tag != "" ? parseint(var.vlan_tag, 10) : null
  }

  initialization {
    ip_config {
      ipv4 {
        address = var.use_dhcp ? "dhcp" : "${var.ip_address_base}${count.index + var.ip_address_start}/${var.ip_cidr}"
        gateway = var.use_dhcp ? null : var.gateway
      }
    }

    user_account {
      username = var.vm_user
      keys     = [var.ssh_public_key]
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

output "vm_ip_addresses" {
  value = {
    for idx, vm in proxmox_virtual_environment_vm.docker_host :
    vm.name => try(vm.ipv4_addresses[1][0], "IP not available yet")
  }
  description = "IP addresses of created VMs"
}

output "vm_ids" {
  value = {
    for idx, vm in proxmox_virtual_environment_vm.docker_host :
    vm.name => vm.vm_id
  }
  description = "VM IDs in Proxmox"
}

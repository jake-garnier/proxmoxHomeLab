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

# LLM inference host: both physical GPUs passed through in full (no vGPU/mdev).
# The 2080 Ti (11GB) + 4060 Ti (8GB) are layer-split by Ollama/llama.cpp for
# ~19GB combined VRAM. Release the GPUs from
# any other VM on the host before this one claims them.
resource "proxmox_virtual_environment_vm" "llm_host" {
  depends_on = []
  name       = "llm-host"
  vm_id      = 241
  node_name  = var.proxmox_node

  # UEFI + q35 are required for reliable multi-GPU PCIe passthrough
  bios    = "ovmf"
  machine = "q35"

  clone {
    vm_id = 9000 # Ubuntu 22.04 cloud-init template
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

  # GPU 0 - RTX 2080 Ti (Turing, 11GB). Whole function group incl. HDMI audio.
  hostpci {
    device = "hostpci0"
    id     = "0000:01:00"
    pcie   = true
    rombar = false
  }

  # GPU 1 - RTX 4060 Ti (Ada, 8GB). Shared with other VMs over time.
  hostpci {
    device = "hostpci1"
    id     = "0000:03:00"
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
  value       = try(proxmox_virtual_environment_vm.llm_host.ipv4_addresses[1][0], "IP not available yet")
  description = "IP address of LLM inference VM"
}

output "vm_id" {
  value       = proxmox_virtual_environment_vm.llm_host.vm_id
  description = "VM ID in Proxmox"
}

output "vm_name" {
  value       = proxmox_virtual_environment_vm.llm_host.name
  description = "VM name"
}

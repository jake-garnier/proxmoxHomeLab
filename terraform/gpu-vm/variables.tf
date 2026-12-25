# Proxmox connection variables
variable "proxmox_api_url" {
  description = "Proxmox API URL (e.g., https://proxmox.local:8006)"
  type        = string
}

variable "proxmox_user" {
  description = "Proxmox user. Passing through a GPU by PCI address only works as root@pam"
  type        = string
}

variable "proxmox_password" {
  description = "Password of the Proxmox user"
  type        = string
  sensitive   = true
}

variable "proxmox_tls_insecure" {
  description = "Skip TLS verification. Only for a self-signed certificate on a network you trust"
  type        = bool
  default     = false
}

variable "proxmox_node" {
  description = "Proxmox node name to deploy VMs on"
  type        = string
}

# VM identity
variable "vm_name" {
  description = "Name of the VM in Proxmox"
  type        = string
}

variable "template_vm_id" {
  description = "VM ID of the Ubuntu cloud-init template to clone"
  type        = number
  default     = 9000
}

# VM configuration variables
variable "vm_cores" {
  description = "Number of CPU cores"
  type        = number
  default     = 16
}

variable "vm_memory" {
  description = "RAM in MB"
  type        = number
  default     = 32768 # 32GB - host RAM for KV cache overflow + model loading
}

variable "disk_size" {
  description = "Disk size (e.g., 32G)"
  type        = string
  default     = "250G" # Model weights are large (a single 32B GGUF is ~20GB)
}

variable "storage_pool" {
  description = "Proxmox storage pool for VM disks"
  type        = string
  default     = "local-lvm"
}

# Network configuration
variable "network_bridge" {
  description = "Network bridge (e.g., vmbr0)"
  type        = string
  default     = "vmbr0"
}

variable "vlan_tag" {
  description = "VLAN tag (leave empty for no VLAN)"
  type        = string
  default     = ""
}

variable "use_dhcp" {
  description = "Use DHCP for IP assignment (true) or static IP (false)"
  type        = bool
  default     = false
}

variable "static_ip" {
  description = "Static IP address (only used if use_dhcp = false)"
  type        = string
  default     = "10.0.0.100"
}

variable "ip_cidr" {
  description = "CIDR notation for subnet (e.g., 24)"
  type        = number
  default     = 24
}

variable "gateway" {
  description = "Network gateway"
  type        = string
  default     = "10.0.0.1"
}

variable "nameserver" {
  description = "DNS nameserver"
  type        = string
  default     = "8.8.8.8"
}

# Cloud-init configuration
variable "ssh_public_key" {
  description = "SSH public key for VM access"
  type        = string
}

variable "vm_user" {
  description = "Default user for cloud-init"
  type        = string
  default     = "ubuntu"
}

variable "vm_password" {
  description = "Password for the default user (optional, SSH key recommended)"
  type        = string
  default     = ""
  sensitive   = true
}

variable "gpu_pci_ids" {
  description = "PCI addresses of the GPUs to pass through, without the function (e.g., 0000:01:00)"
  type        = list(string)
}

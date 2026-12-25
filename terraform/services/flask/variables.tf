# Proxmox connection variables
variable "proxmox_api_url" {
  description = "Proxmox API URL (e.g., https://proxmox.local:8006/api2/json)"
  type        = string
}

variable "proxmox_user" {
  description = "Proxmox user (e.g., root@pam or terraform@pve)"
  type        = string
}

variable "proxmox_password" {
  description = "Proxmox user password or API token secret"
  type        = string
  sensitive   = true
}

variable "proxmox_tls_insecure" {
  description = "Skip TLS verification (set to true for self-signed certs)"
  type        = bool
  default     = false
}

variable "proxmox_node" {
  description = "Proxmox node name to deploy VMs on"
  type        = string
}

# VM configuration variables
variable "vm_count" {
  description = "Number of VMs to create"
  type        = number
  default     = 1
}

variable "vm_name_prefix" {
  description = "Prefix for VM names"
  type        = string
  default     = "docker-host"
}

variable "template_name" {
  description = "Name of the cloud-init template to clone"
  type        = string
}

variable "vm_cores" {
  description = "Number of CPU cores per VM"
  type        = number
  default     = 2
}

variable "vm_memory" {
  description = "RAM in MB"
  type        = number
  default     = 4096
}

variable "vm_memory_min" {
  description = "Minimum RAM for ballooning in MB"
  type        = number
  default     = 2048
}

variable "disk_size" {
  description = "Disk size (e.g., 32G)"
  type        = string
  default     = "32G"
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
  default     = true
}

variable "ip_address_base" {
  description = "Base IP address (e.g., 10.0.1.)"
  type        = string
  default     = "10.0.1."
}

variable "ip_address_start" {
  description = "Starting number for IP addresses"
  type        = number
  default     = 100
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

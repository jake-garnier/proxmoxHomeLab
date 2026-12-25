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
variable "vm_cores" {
  description = "Number of CPU cores"
  type        = number
  default     = 8 # ffmpeg normalize/concat + moviepy intro/credits are CPU-bound
}

variable "vm_memory" {
  description = "RAM in MB"
  type        = number
  default     = 16384 # 16GB — headroom for moviepy 1080p compositing (lower to 8192 if tight)
}

variable "disk_size" {
  description = "Disk size (e.g., 32G)"
  type        = string
  # 150G is deliberately modest: the pipeline downloads -> compiles -> uploads ->
  # DELETES clips, so it does not accumulate a large library. local-lvm is a
  # thin pool that has historically run near-full/over-provisioned — verify pool
  # headroom (pvesm status / lvs) BEFORE apply, and keep clip cleanup aggressive.
  default = "150G"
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
  default     = false # Static IP for reliable access
}

variable "static_ip" {
  description = "Static IP address (only used if use_dhcp = false)"
  type        = string
  default     = "10.0.0.226" # Next free after captions (.225); .227-.229 also free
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

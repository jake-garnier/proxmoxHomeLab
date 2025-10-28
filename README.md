# Homelab Infrastructure

A simple Infrastructure as Code setup for deploying containerized applications to Proxmox VE. This project uses Terraform for VM provisioning and Ansible for configuration management.

## Overview

This repository contains my homelab infrastructure code for managing virtual machines and deploying applications. VMs are provisioned from a cloud-init template and automatically configured with Docker, security hardening, and GitHub Actions runners for CI/CD.

## Architecture

The deployment follows a three-phase pipeline:

1. **Terraform** provisions VMs from a pre-configured cloud-init template
2. **Ansible** configures VMs with Docker, firewall rules, and GitHub runners
3. **GitHub Actions** deploys applications via self-hosted runners using Docker Compose

VMs are cloned from a cloud-init template that handles initial setup automatically, including SSH configuration and user account creation.

## Technologies

- Proxmox VE (Type 1 hypervisor)
- Terraform with bpg/proxmox provider
- Ansible for configuration management
- Docker and Docker Compose
- GitHub Actions with self-hosted runners
- UFW firewall and fail2ban

## Getting Started

To deploy a new application:

1. Copy an existing Terraform configuration directory
2. Update variables for your VM specifications
3. Run `terraform init && terraform apply`
4. Wait for cloud-init to complete (about 60 seconds)
5. Configure the VM with Ansible playbooks
6. Set up a GitHub Actions runner on the VM
7. Push your application code to trigger deployment

The repository includes Ansible playbooks for initial setup, Docker installation, and GitHub runner configuration.

## Repository Structure

```
proxmox/
├── terraform-*/            # VM configurations (one per application)
├── ansible/
│   ├── inventory/         # VM inventory and configuration
│   ├── playbooks/         # Configuration playbooks
│   └── group_vars/        # Ansible variables
└── .secrets               # Credentials (gitignored)
```

## Configuration

All sensitive credentials are stored in a `.secrets` file (gitignored). Use `.secrets.example` as a template. Terraform automatically reads credentials from `terraform.tfvars` files in each configuration directory.

## Applications

Each application repository should include:
- Dockerfile
- docker-compose.yml
- GitHub Actions workflow
- Health check endpoint

The GitHub Actions workflow runs on the self-hosted runner and handles deployment via Docker Compose.

## License

This is personal homelab infrastructure. Feel free to use it as inspiration for your own setup.

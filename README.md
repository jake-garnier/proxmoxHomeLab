# Homelab Infrastructure

Infrastructure code from my homelab, which runs 10+ VMs on Proxmox. This is a cleaned-up public version of private repos. Addresses and credentials are placeholders, and I fixed and tightened a few things along the way, so it is close to what I run but not identical:

- A few VMs, my real inventory and all Terraform state are left out.
- The commit history was edited to remove credentials and network details.
- SSH password login is off by default here.
- The exit node is a simplified, single-node version. My own setup has grown into several nodes and also uses plain WireGuard tunnels.
- The metrics agent has bug fixes and tests that I wrote for this version.

```mermaid
flowchart LR
  TF[Terraform] -->|clones cloud-init template| VM[Proxmox VMs]
  AN[Ansible] -->|hardening, Docker, runner| VM
  GH[Push to main] --> R[Self-hosted runner on the VM]
  R -->|docker compose up| APP[Service]
  LT[Laptop] -->|Tailscale| VM
  VM -->|high-connection traffic| EX[Cloud exit node]
  EX --> NET[Internet]
```

## How a service gets deployed

1. **Terraform** clones an Ubuntu cloud-init template into a new VM.
2. **Ansible** sets up the firewall, SSH hardening and fail2ban, then installs Docker and a GitHub Actions runner.
3. **GitHub Actions** deploys on every push to `main`, using the runner on that VM.

| Path | What it is |
|---|---|
| `terraform/services/` | The VMs I run or have run, one folder each |
| `terraform/service-vm` | Cleaned-up starting point for a containerized service |
| `terraform/gpu-vm` | Starting point for a VM with full PCIe passthrough of one or more GPUs |
| `ansible/` | Playbooks for initial setup, Docker, runners, the reverse proxy and Pi-hole |
| `exit-node/` | Cloud-init for a Tailscale exit node, plus a small traffic stats server |
| `agent/` | Go agent that reports host, Docker and GPU metrics |
| `examples/github-actions/` | Deploy workflows for a service and for exit nodes |

## What runs on it

Each of these is a folder in `terraform/services/`. Some of the more interesting ones:

| VM | What it does |
|---|---|
| `llm` | Local LLM inference with Ollama, split across an RTX 2080 Ti and an RTX 4060 Ti |
| `captions` | [CaptionForge](https://github.com/jake-garnier/captionforge), a captioned-video pipeline |
| `youtube` | Video compilation pipeline |
| `voicetranslate` | [Sonari](https://sonari.it.com), real-time speech translation |
| `videoscribe` | Turns videos into searchable notes |
| `japanjobs` | Collects job postings and scores them against a resume |
| `pokemon` | LLMs battling each other at Pokemon |
| `reverse-proxy`, `pihole`, `vaultwarden`, `homer` | Shared services: TLS, DNS, passwords, dashboard |

These folders grew by copying, so they repeat a lot. `service-vm` and `gpu-vm` are what I would start from now.

## Creating a VM

You need:

- A Proxmox template with ID 9000: an Ubuntu 22.04 or 24.04 cloud image with a cloud-init drive and `qemu-guest-agent` installed. Without the guest agent, `terraform apply` waits until it times out.
- That template's disk on `scsi0`.
- A Proxmox user that can clone the template, create VMs, and use the storage and network bridge.
- Terraform, and `ansible-core` 2.19 or newer.
- For GPU passthrough, the `root@pam` user, and a host that has already released the GPU to `vfio-pci`. Proxmox lets only root pass through a raw PCI address.

Run each block from the root of the repository.

```bash
cd terraform/service-vm
cp terraform.tfvars.example terraform.tfvars   # then edit
export TF_VAR_proxmox_password=...
terraform init && terraform apply
```

Cloud-init keeps working for about a minute after the VM is up. Once `cloud-init status` on the VM says `done`:

```bash
cd ansible
cp inventory/hosts.example.yml inventory/hosts.yml   # then edit
ansible-galaxy collection install -r requirements.yml
ansible-playbook playbooks/01-initial-setup.yml --limit service-1
ansible-playbook playbooks/02-install-docker.yml --limit service-1
ansible-playbook playbooks/03-add-github-runner.yml --limit service-1
```

Defaults such as open ports are in `ansible/playbooks/group_vars/`.

The last playbook asks for a registration token, which is under Settings > Actions > Runners in the repository. **Only add self-hosted runners to private repositories.** On a public one, a pull request from a stranger could run code on your VM.

Tailscale is not part of these playbooks. I install it on the VMs I need to reach from outside.

## The exit node

Some of my workloads open tens of thousands of short-lived connections. My home modem has to track every one, and it could not keep up. Sending that traffic through a cloud VM that acts as a Tailscale exit node leaves the modem with a single tunnel to track.

To set one up:

1. Add this to the tailnet policy. It lets CI machines SSH to exit nodes, and approves the exit node without a click in the admin console.

   ```json
   {
     "tagOwners": {
       "tag:exit": ["autogroup:admin"],
       "tag:ci": ["autogroup:admin"]
     },
     "autoApprovers": { "exitNode": ["tag:exit"] },
     "ssh": [
       { "action": "accept", "src": ["tag:ci"], "dst": ["tag:exit"], "users": ["root"] }
     ]
   }
   ```

2. Create a one-time auth key with the tag `tag:exit`.
3. Copy `exit-node/cloud-init.yaml.example` to `exit-node/cloud-init.yaml`, put the key in, and use the file as user data for a new Debian 12 VM.
4. On a client, run `sudo tailscale set --exit-node=exit-node-1 --exit-node-allow-lan-access`. Without the second flag the client loses access to its own LAN, including SSH from it.

The stats server is deployed separately. Copy `exit-node/` and `examples/github-actions/deploy-exit-node.yml` (into `.github/workflows/`) to a private repository with a runner tagged `tag:ci`. It uses Tailscale SSH, so CI holds no SSH keys. The server listens only on the node's Tailscale address:

```bash
curl http://exit-node-1:9090/traffic
```

## The metrics agent

Written in Go with only the standard library. It reads `/proc`, `/sys`, the Docker socket and `nvidia-smi`, so it only gives useful results on Linux. Building needs Go 1.22 or newer, and the race detector in `make test` needs a C compiler.

```bash
cd agent
make test
make build-linux
sudo ./homelab-agent-linux-amd64 --listen 127.0.0.1:9100 --interval 5s
```

It needs root, or a user in the `docker` group, to read container stats. There is no authentication, so it listens on localhost unless you give it another address, such as the machine's Tailscale IP.

| Endpoint | Returns |
|---|---|
| `/metrics` | Prometheus format |
| `/api/v1/system` | The same data as JSON |
| `/health` | Health check |

When Docker or a GPU stops responding, `homelab_docker_up` or `homelab_gpu_up` turns 0 and the related metrics disappear, instead of reading as zero. A stuck Docker or `nvidia-smi` does not hold up the other metrics.

## License

MIT

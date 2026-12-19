terraform {
  required_providers {
    incus = {
      source  = "lxc/incus"
      version = "1.2.1"
    }
  }
}

provider "incus" {
  default_remote = "local"
}

locals {
  nodes = {
    redpanda   = "10.131.96.10"
    clickhouse = "10.131.96.20"
  }

  cloud_init = <<-EOF
    #cloud-config
    package_update: true
    packages:
      - openssh-server
    users:
      - name: root
        ssh_authorized_keys:
          - ${local.ssh_pubkey}
    runcmd:
      - systemctl enable --now ssh
  EOF
}

resource "incus_instance" "node" {
  for_each = local.nodes

  project = "default"
  name    = each.key
  image   = "images:debian/12/cloud"
  type    = "virtual-machine"

  config = {
    "cloud-init.user-data" = local.cloud_init
  }

  device {
    name = "storage"
    type = "disk"

    properties = {
      path = "/"
      pool = "default"
    }
  }

  device {
    name = "eth0"
    type = "nic"

    properties = {
      network        = "incusbr0"
      "ipv4.address" = each.value
    }
  }

  wait_for {
    type = "agent"
  }
}

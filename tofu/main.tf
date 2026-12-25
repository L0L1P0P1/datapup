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
  VMs = {
    kafka-01 = "10.131.96.10"
    store-01 = "10.131.96.20"
  }

  containers = {
    api-01           = "10.131.96.30"
    loadgen-01       = "10.131.96.40"
    stream-worker-01 = "10.131.96.50"
  }

  docker = {
    grafana    = "10.131.96.60"
    prometheus = "10.131.96.70"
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

resource "incus_instance" "VMs" {
  for_each = local.VMs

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

resource "incus_instance" "containers" {
  for_each = local.containers

  project = "default"
  name    = each.key
  image   = "images:debian/12/cloud"
  type    = "container"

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
    type = "ipv4"
  }
}

resource "incus_image" "grafana" {
  source_image = {
    remote = "docker"
    name   = "grafana/grafana"
    type   = "container"
  }
}

resource "incus_image" "prometheus" {
  source_image = {
    remote = "docker"
    name   = "prom/prometheus"
    type   = "container"
  }
}

resource "incus_instance" "grafana" {
  project = "default"
  name    = "grafana"
  image   = incus_image.grafana.fingerprint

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
      "ipv4.address" = local.docker.grafana
    }
  }
}

resource "incus_instance" "prometheus" {
  project = "default"
  name    = "prometheus"
  image   = incus_image.prometheus.fingerprint

  file {
    target_path = "/etc/prometheus/prometheus.yml"
    content     = file("${path.module}/files/prometheus.yml")
    mode        = "0555"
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
      "ipv4.address" = local.docker.prometheus
    }
  }
}

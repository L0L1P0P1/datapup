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

resource "incus_instance" "redpanda_debian" {
  project = "default"
  name    = "redpanda_debian"
  image   = "images:debian/12/cloud"
  type    = "virtual-machine"

  file {
    content            = var.ssh_pubkey
    target_path        = "/root/.ssh/authorized_keys"
    uid                = 0
    gid                = 0
    mode               = "0600"
    create_directories = true
  }

  device {
    name = "storage"
    type = "disk"

    properties = {
      path = "/"
      pool = "default"
    }
  }

  exec = {
    "00-update-apt" = {
      command = ["apt", "update"]
      trigger = "once"
    }

    "01-install-ansible" = {
      command = ["apt", "install", "ansible"]
      trigger = "once"
    }
  }
}

resource "incus_instance" "clickhouse_debian" {
  project = "default"
  name    = "clickhouse_debian"
  image   = "images:debian/12/cloud"
  type    = "virtual-machine"

  file {
    content            = var.ssh_pubkey
    target_path        = "/root/.ssh/authorized_keys"
    uid                = 0
    gid                = 0
    mode               = "0600"
    create_directories = true
  }

  device {
    name = "storage"
    type = "disk"

    properties = {
      path = "/"
      pool = "default"
    }
  }

  exec = {
    "00-update-apt" = {
      command = ["apt", "update"]
      trigger = "once"
    }

    "01-install-ansible" = {
      command = ["apt", "install", "ansible"]
      trigger = "once"
    }
  }
}

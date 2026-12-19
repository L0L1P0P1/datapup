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

resource "incus_instance" "redpanda" {
  project = "default"
  name    = "redpanda"
  image   = "images:debian/12/cloud"
  type    = "virtual-machine"

  file {
    content            = local.ssh_pubkey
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
    "00-install-ssh" = {
      command = ["apt-get", "update"]
      trigger = "once"
    }

    "01-install-ssh" = {
      command = ["apt-get", "install", "-y", "openssh-server"]
      timeout = "5m"
      trigger = "once"
    }

    "10-restart-ssh" = {
      command = ["systemctl", "restart", "ssh"]
    }
  }

  wait_for {
    type = "agent"
  }

}

resource "incus_instance" "clickhouse" {
  project = "default"
  name    = "clickhouse"
  image   = "images:debian/12/cloud"
  type    = "virtual-machine"

  file {
    content            = local.ssh_pubkey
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
    "00-install-ssh" = {
      command = ["apt-get", "update"]
      trigger = "once"
    }

    "01-install-ssh" = {
      command = ["apt-get", "install", "-y", "openssh-server"]
      timeout = "5m"
      trigger = "once"
    }

    "10-restart-ssh" = {
      command = ["systemctl", "restart", "ssh"]
    }
  }

  wait_for {
    type = "agent"
  }

}

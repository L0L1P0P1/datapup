locals {
  ssh_pubkey = file(pathexpand(var.ssh_key_path))
}


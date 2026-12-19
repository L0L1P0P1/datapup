variable "ssh_pubkey" {
  type    = string
  default = file(pathexpand("~/.ssh/id_ed25519.pub"))
}

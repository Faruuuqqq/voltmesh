terraform {
  required_version = ">= 1.6"
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.36"
    }
  }
}
variable "kube_context" {
  type        = string
  description = "Explicit local cluster context, e.g. kind-chargegrid"
  validation {
    condition     = can(regex("^(kind-|minikube|docker-desktop)", var.kube_context))
    error_message = "Select a local development cluster."
  }
}
variable "namespace" {
  type    = string
  default = "chargegrid"
}
provider "kubernetes" {
  config_path    = pathexpand("~/.kube/config")
  config_context = var.kube_context
}
locals {
  files = fileset("${path.module}/../kubernetes", "*.yaml")
  objects = {
    for file_name in local.files : file_name => yamldecode(file("${path.module}/../kubernetes/${file_name}"))
  }
}
resource "kubernetes_manifest" "chargegrid" {
  for_each = local.objects
  manifest = merge(each.value, {
    metadata = merge(each.value.metadata, { namespace = var.namespace })
  })
}

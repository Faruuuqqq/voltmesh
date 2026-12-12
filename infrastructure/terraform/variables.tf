variable "kubeconfig" {
  type        = string
  description = "Path to an existing Kubernetes configuration."
  default     = "~/.kube/config"
}

variable "kube_context" {
  type        = string
  description = "Explicit existing Kubernetes context; never inferred."
}

variable "namespace" {
  type        = string
  description = "Existing namespace containing externally provisioned runtime and TLS secrets."
  default     = "voltmesh"
}

variable "runtime_secret" {
  type    = string
  default = "voltmesh-runtime"
}

variable "image_repository" {
  type        = string
  description = "Published OCI repository."
}

variable "image_tag" {
  type        = string
  description = "Immutable release or commit tag."
  validation {
    condition     = length(var.image_tag) > 0 && var.image_tag != "latest"
    error_message = "Specify a versioned image tag, not latest."
  }
}

variable "values_files" {
  type        = list(string)
  description = "Environment-specific Helm values files; do not put secrets in Terraform state."
  default     = []
}

variable "gateway_replicas" {
  type    = number
  default = 2
  validation {
    condition     = var.gateway_replicas >= 2 && var.gateway_replicas == floor(var.gateway_replicas)
    error_message = "Use at least two whole gateway replicas."
  }
}

variable "api_replicas" {
  type    = number
  default = 2
  validation {
    condition     = var.api_replicas >= 1 && var.api_replicas == floor(var.api_replicas)
    error_message = "Use one or more whole API replicas."
  }
}

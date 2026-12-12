resource "helm_release" "voltmesh" {
  name      = "voltmesh"
  namespace = var.namespace
  chart     = "${path.module}/../helm/voltmesh"

  # The namespace, database, Redis, Kafka, secrets and ingress controller must
  # exist before the bootstrap hook. No credentials are written into state.
  create_namespace = false
  wait             = true
  wait_for_jobs    = true
  timeout          = 600
  atomic           = true

  values = concat(
    [for path in var.values_files : file(path)],
    [yamlencode({
      image = {
        repository = var.image_repository
        tag        = var.image_tag
      }
      existingSecret = var.runtime_secret
      api            = { replicas = var.api_replicas }
      gateway        = { replicas = var.gateway_replicas }
      config = {
        seedDemo       = false
        history        = false
        autoSimulation = false
      }
      simulator = { enabled = false }
    })]
  )
}

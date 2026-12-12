output "release_name" {
  value = helm_release.voltmesh.name
}

output "namespace" {
  value = var.namespace
}

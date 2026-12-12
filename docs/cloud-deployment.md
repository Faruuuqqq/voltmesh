# Cloud deployment with Terraform and Helm

The Terraform root manages the application release on an existing Kubernetes cluster (EKS, GKE, AKS or a self-managed cluster). It does not create a VPC, managed cluster, database, Kafka, Redis, public DNS or any billable infrastructure. No cloud credentials are required by validation CI. Before a real deployment, provision these dependencies, TLS certificates, namespace and runtime secret separately; use managed services and private networking where suitable. The existing Kafka client currently uses plaintext broker transport, so do not connect it over public/untrusted networks. Production Kafka authentication/TLS and secure browser ingress remain prerequisites (Helm ingress now forces Secure cookies; configure a trusted TLS endpoint and prevent direct HTTP access).

```bash
cd infrastructure/terraform
cp terraform.tfvars.example terraform.tfvars
# Edit explicit context and verified OCI image tag, and configure environment values.
terraform init
terraform validate
terraform plan -out=voltmesh.tfplan
# Review the plan before any apply; this may create workload costs on an existing cluster.
terraform apply voltmesh.tfplan
```

No secrets should be written to tfvars, values files or Terraform state. The release references existing Secret objects. Store remote state in an encrypted access-controlled backend with locking before team use. Terraform validation checks provider schema, not real cloud access. The OCI publishing workflow runs on explicit manual dispatch or a version tag; it emits commit-tagged images, provenance and SBOM. No image publish or Terraform apply was triggered by this commit. Local kind lab instructions are in kubernetes.md.

data "terraform_remote_state" "cluster" {
  backend = "local"

  config = {
    path = "${path.module}/../cluster/terraform.tfstate"
  }
}

resource "kubernetes_namespace_v1" "sample" {
  metadata {
    name = "fixture-ingress"
  }
}

resource "helm_release" "sample" {
  name       = "fixture-ingress"
  repository = "https://charts.example.invalid"
  chart      = "sample-ingress"
  version    = var.chart_version
  namespace  = kubernetes_namespace_v1.sample.metadata[0].name

  values = [
    yamlencode({
      controller = {
        replicaCount = 1
        service = {
          type           = "LoadBalancer"
          loadBalancerIP = data.terraform_remote_state.cluster.outputs.ingress_public_ip
        }
      }
    })
  ]
}

output "ingress_public_ip" {
  value = data.terraform_remote_state.cluster.outputs.ingress_public_ip
}

terraform {
  required_version = ">= 1.5.0"

  required_providers {
    gcore = {
      source  = "G-Core/gcore"
      version = ">= 0.8.0"
    }
    helm = {
      source  = "hashicorp/helm"
      version = ">= 3.0.0"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = ">= 2.25.0"
    }
  }
}

provider "gcore" {
  permanent_api_token = var.api_token
}

data "gcore_k8sv2_kubeconfig" "sample" {
  cluster_name = var.cluster_name
  region_id    = var.region_id
  project_id   = var.project_id
}

provider "kubernetes" {
  host                   = data.gcore_k8sv2_kubeconfig.sample.host
  client_certificate     = base64decode(data.gcore_k8sv2_kubeconfig.sample.client_certificate)
  client_key             = base64decode(data.gcore_k8sv2_kubeconfig.sample.client_key)
  cluster_ca_certificate = base64decode(data.gcore_k8sv2_kubeconfig.sample.cluster_ca_certificate)
}

provider "helm" {
  kubernetes = {
    host                   = data.gcore_k8sv2_kubeconfig.sample.host
    client_certificate     = base64decode(data.gcore_k8sv2_kubeconfig.sample.client_certificate)
    client_key             = base64decode(data.gcore_k8sv2_kubeconfig.sample.client_key)
    cluster_ca_certificate = base64decode(data.gcore_k8sv2_kubeconfig.sample.cluster_ca_certificate)
  }
}

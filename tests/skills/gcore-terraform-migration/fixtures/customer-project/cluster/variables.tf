variable "api_token" {
  type      = string
  sensitive = true
}

variable "project_id" {
  type    = number
  default = 0
}

variable "region_id" {
  type    = number
  default = 0
}

variable "cluster_name" {
  type    = string
  default = "fixture-cluster"
}

variable "k8s_version" {
  type    = string
  default = "1.30.0"
}

variable "worker_flavor" {
  type    = string
  default = "fixture-worker-flavor"
}

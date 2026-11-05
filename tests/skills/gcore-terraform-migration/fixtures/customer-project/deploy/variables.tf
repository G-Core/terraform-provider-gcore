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

variable "chart_version" {
  type    = string
  default = "0.1.0"
}

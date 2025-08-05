variable "project_id" {
  type        = string
  description = "The ID of the GCP project to deploy resources into."
}

variable "region" {
  type        = string
  default     = "us-central1"
  description = "The GCP region where resources will be deployed."
}

variable "zones" {
  type        = list(string)
  default     = ["us-central1-a", "us-central1-b"]
  description = "List of zones to use for the deployment."
}

variable "minimumReplicaCount" {
  type        = number
  default     = 2
  description = "Minimum number of instances for autoscaling."
}

variable "maximumReplicaCount" {
  type        = number
  default     = 10
  description = "Maximum number of instances for autoscaling."
}

variable "target_cpu_usage" {
  type        = number
  default     = 0.7
  description = "Target CPU utilization percentage for autoscaler (0.0 - 1.0)."
}

variable "domain_name" {
  type        = string
  description = "The domain name used for DNS or SSL configuration."
}

project_id  = "your-gcp-project-id"
region      = "us-central1"
zones       = ["us-central1-a", "us-central1-b"]

minimumReplicaCount = 5
maximumReplicaCount = 10

target_cpu_usage = 0.8

domain_name = "your-domain.com"  # Must point to LB IP for managed cert

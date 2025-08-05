resource "google_compute_instance_template" "template" {
  name_prefix  = "lb-template"
  machine_type = "e2-medium"
  tags         = ["http-server"]

  disk {
    auto_delete  = true
    boot         = true
    source_image = "projects/ubuntu-os-cloud/global/images/family/ubuntu-2004-lts"
  }

  network_interface {
    subnetwork    = google_compute_subnetwork.subnet.id
    access_config {}
  }

  metadata_startup_script = <<-EOT
    #!/bin/bash
    apt-get update
    apt-get install -y nginx
    systemctl enable nginx
    systemctl start nginx
  EOT
}

resource "google_compute_region_instance_group_manager" "mig" {
  name               = "lb-mig"
  base_instance_name = "lb-instance"
  region             = var.region

  version {
    instance_template = google_compute_instance_template.template.id
  }

  target_size = var.minimumReplicaCount

  named_port {
    name = "http"
    port = 80
  }

  auto_healing_policies {
    health_check      = google_compute_health_check.http.id
    initial_delay_sec = 60
  }

  distribution_policy_zones = var.zones
}

resource "google_compute_region_autoscaler" "autoscaler" {
  name   = "lb-autoscaler"
  region = var.region
  target = google_compute_region_instance_group_manager.mig.id

  autoscaling_policy {
    maximumReplicaCount    = var.maximumReplicaCount
    minimumReplicaCount    = var.minimumReplicaCount

    cpu_utilization {
      target = var.target_cpu_usage
    }
  }
}
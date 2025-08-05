output "load_balancer_ip" {
  description = "The external IP of the HTTPS Load Balancer"
  value       = google_compute_global_address.lb_ip.address
}

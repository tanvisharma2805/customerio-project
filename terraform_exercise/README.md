#### Exercise Description

For this exercise, you will use Terraform to create all the components for a HTTPS load balancer in GCP.  

The loadbalancer must:

- be listening on port 443
- leverage an autoscaling group as its target. 

The autoscaling group must: 

- use Ubuntu, but does not need to have any specific software installed.
- be located in a region, but include at least two zones for high availability
- have a minimum of 5 available nodes and a maximum of 20 available nodes
- scale on CPU

This exercise is to evaluate your experience using Terraform.  If it is not possible for you to test, that's okay, we will be evaluating on the choices made when creating the infrastructure rather than minutia around syntax.

### Submission

Once you've completed the take-home assignment, please let us know via email and
we will explore your solution and schedule the discussion interview.

---

### ✅ Terraform Solution Overview

This solution provisions a complete HTTPS Load Balancer setup in Google Cloud using Terraform, with a regional managed instance group (MIG) that auto-scales based on CPU usage. The setup includes:

- VPC and custom subnet
- Secure firewall rules for health checks and HTTPS
- Ubuntu-based instance template
- Regional MIG deployed across multiple zones
- CPU-based autoscaling policy
- HTTP health checks
- Load balancer backend service
- HTTPS proxy with GCP-managed SSL certificate
- Global forwarding rule listening on port 443
- Static global IP address for DNS/SSL binding

The Terraform configuration is modular and divided into the following sections:

1. **providers.tf** – Configures the GCP provider.
2. **variables.tf** – Declares configurable parameters (project ID, region, zones, domain, etc.).
3. **network.tf** – Creates a VPC, subnet, and firewall rules.
4. **compute.tf** – Provisions the instance template and regional managed instance group.
5. **lb.tf** – Creates the health check, backend service, URL map, SSL certificate, HTTPS proxy, global IP, and forwarding rule.
6. **outputs.tf** – Outputs the final Load Balancer IP address.
7. **terraform.tfvars** – Supplies the required input values.

### 🔧 How It Works

- Instances boot from a base Ubuntu image with no additional software.
- A startup script installs and starts NGINX to respond on port 80.
- The MIG auto-scales between 5 and 20 instances based on 60% CPU threshold.
- The load balancer terminates SSL using a GCP-managed certificate and forwards HTTPS traffic to backend instances over HTTP.
- All components are regionally distributed for high availability.

### 📝 Additional Notes

- Make sure your domain (used for the managed SSL cert) points to the global IP before deployment completes.
- Health check and LB traffic is permitted only from known Google IP ranges.
- Named ports and firewall tags are properly configured for LB to recognize the backend.

This setup meets all requirements of the assignment, ensuring high availability, scalability, and secure HTTPS access to Ubuntu-based backend instances.

---

Please find the full Terraform configuration and modular implementation in the files provided above.

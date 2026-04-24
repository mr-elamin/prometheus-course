# Lab 13.1: Setting up Consul-Based Discovery

Consul is a popular service registry by HashiCorp. In this lab, we register services in Consul and tell Prometheus to find them.

## Step 1: Prepare the Service Registry
Create a JSON file that defines our services for Consul.

**File**: `~/demo-service.json`
```json
{
  "services": [
    {"id": "demo1", "name": "demo", "address": "d1", "port": 8080},
    {"id": "demo2", "name": "demo", "address": "d2", "port": 8080},
    {"id": "demo3", "name": "demo", "address": "d3", "port": 8080}
  ]
}
```

## Step 2: Run Consul in Docker
We run a Consul agent in "Dev" mode and mount our config file.

```bash
docker run -d --net lab --name consul -h consul \
  -v ~/demo-service.json:/etc/consul/demo-service.json \
  hashicorp/consul:1.20 \
  agent -bind=0.0.0.0 -client=0.0.0.0 -dev -config-file=/etc/consul/demo-service.json
```

## Step 3: Configure Prometheus to use Consul
Add the following to your `scrape_configs` in `prometheus.yml`:

```yaml
- job_name: 'consul-sd-demo'
  consul_sd_configs:
    - server: 'consul:8500'
  relabel_configs:
    - source_labels: [__meta_consul_service]
      regex: 'demo'
      action: keep
```

### Why the Relabeling?
Consul registers **everything**, including the Consul agent itself.
*   **The Problem**: Prometheus will try to scrape the Consul agent (which has no `/metrics` path).
*   **The Solution**: We use `action: keep` on the metadata label `__meta_consul_service` to only scrape targets named "demo".

## Step 4: Verify
1. Restart Prometheus: `docker restart prometheus`.
2. Check `http://<IP>:9090/targets`.
3. You should see 3 targets under `consul-sd-demo`.

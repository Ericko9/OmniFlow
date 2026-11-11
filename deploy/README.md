# OmniFlow Infrastructure & Deployment (`deploy/`)

Direktori ini menyimpan konfigurasi infrastruktur lokal dan cloud-native deployment:

- **`docker/`**: Skrip inisialisasi PostgreSQL multi-database, definisi topologi exchange/queue RabbitMQ, dan provisioning pgAdmin.
- **`k8s/`**: Manifest Kubernetes (Deployment, Service, Ingress, ConfigMap) dan Helm Charts.
- **`monitoring/`**: Konfigurasi Prometheus scrape targets, Grafana dashboards, dan OpenTelemetry Collector.

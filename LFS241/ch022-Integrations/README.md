# Chapter 22: Transitioning & Integrating Prometheus

This chapter focuses on how Prometheus fits into an existing ecosystem. Whether you are migrating from legacy systems like Nagios/StatsD or moving towards modern standards like OpenTelemetry, Prometheus is designed to be highly interoperable.

### 🗺️ Chapter Map
1.  **[Nagios & Legacy Alerting](Nagios_Integration.md)**: How to use Prometheus data inside old-school check-based systems.
2.  **[StatsD & Graphite Exporters](Legacy_Exporters.md)**: Adapting push-based hierarchical metrics to Prometheus labels.
3.  **[OpenTelemetry (OTel)](OpenTelemetry.md)**: The modern standard for unified metrics, logs, and traces.
4.  **[External TSDBs](External_TSDBs.md)**: Exporting Prometheus data to other databases (InfluxDB, Graphite, etc.).

---

### 🎯 Learning Objectives
*   Learn how to trigger Nagios alerts using PromQL.
*   Understand the "Translation Layer" for StatsD and Graphite.
*   Master the role of the **OTel Collector** in a Prometheus ecosystem.
*   Explore `remote_write` as a bridge to other Time Series Databases.

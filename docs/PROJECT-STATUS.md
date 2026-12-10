\# Reliability Engineering Project



Last updated: 2026-12-10



\## Objective



Build and evaluate a Kubernetes application using reliability

engineering practices, observability, SLOs, alerting and chaos

experiments.



\## Completed



\- Single-node Talos Kubernetes cluster.

\- Go application and PostgreSQL deployments.

\- Prometheus metrics collection.

\- OpenTelemetry distributed tracing.

\- Loki log collection using Alloy.

\- Grafana dashboards for golden signals and error budget.

\- Tempo trace storage.

\- Availability SLO: 99.5%.

\- Latency SLO: 95% of requests below 500ms.

\- Sloth multi-window burn-rate alert rules.

\- Argo CD GitOps deployment.

\- Chaos Mesh 2.8.9 installation.



\## Current Chaos Mesh Status



\- Controller Manager: Running.

\- Chaos Daemon: Running.

\- Dashboard: Running.

\- DNS Server: Running.

\- Argo CD Application: Synced and Healthy.



\## Pending



\- Pod failure experiment.

\- Network latency experiment.

\- DNS failure experiment.

\- Resource stress experiment.

\- Safe node failure/eviction substitute.

\- Identify and fix a real weakness.

\- Retest the weakness.

\- Complete alert runbooks.

\- Evaluate alert quality.

\- Final report and presentation.



\## Environment Limitations



The cluster has one node, which is also the control-plane node.

A real node drain is therefore not safe to perform.



CPU capacity is constrained. Chaos experiments must be short

and carefully scoped.



Prometheus retention: 15 days.



SLO measurement period: 7 days. A complete rolling period

requires seven days of collected history.


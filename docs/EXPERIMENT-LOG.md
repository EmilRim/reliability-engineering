\# Chaos Experiment Log



\## Environment



Namespace: reliability-demo

Chaos platform: Chaos Mesh 2.8.9



\## Experiment 1: Application Pod Failure



Status: Planned



Hypothesis:

If the application Pod is terminated unexpectedly,

Kubernetes will recreate it through its Deployment.



Target:

app=reliability-demo



Expected observations:

\- Application Pod termination.

\- Replacement Pod creation.

\- Temporary request failures or interruption.

\- Application recovery.

\- PostgreSQL remains running.



Measurements:

\- Time until replacement Pod becomes Ready.

\- HTTP request success/failure rate.

\- Request latency.

\- Prometheus metrics.

\- Relevant logs and traces.



Actual result:

Pending.



Weakness discovered:

Pending.



Fix:

Pending.



Retest:

Pending.



\## Experiment 2: Network Latency



Status: Planned



\## Experiment 3: DNS Failure



Status: Planned



\## Experiment 4: Resource Stress



Status: Planned



\## Experiment 5: Node Failure / Eviction Substitute



Status: Planned



Note:

A real node drain is not performed because the cluster

contains only one control-plane node.


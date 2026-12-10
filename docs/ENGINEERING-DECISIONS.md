\# Engineering Decisions



\## Single-node cluster



Decision:

Use the existing single-node Talos cluster.



Reason:

The project environment has limited resources and a short

evaluation timeline.



Consequence:

Node-level failure tolerance cannot be fully demonstrated.



\## Prometheus retention



Decision:

Keep retention at 15 days.



Reason:

The project does not require additional historical storage.



\## SLO measurement period



Decision:

Use a 7-day rolling period.



Reason:

This matches the available project testing and evaluation

horizon better than a 30-day period.



Limitation:

Seven days of complete historical data are required for

a full rolling-window measurement.



\## Chaos Mesh resources



Decision:

Use one controller-manager replica with a 5m CPU request.



Reason:

The Kubernetes node has limited remaining CPU capacity.



\## Argo CD Server-Side Apply



Decision:

Enable ServerSideApply=true.



Reason:

Large Chaos Mesh CRDs exceeded the Kubernetes annotation

size limit when applied using the traditional client-side

approach.



Result:

The CRDs were successfully synchronized using

server-side apply.



\## Application and database



Decision:

Keep the application and PostgreSQL in separate Deployments.



Reason:

This allows application failures to be tested without

deliberately terminating the database.


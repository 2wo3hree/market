# Deployment commands

## Install the chart
helm install supplier ./supplier/deploy/supplier_chart

## Verify deployment
kubectl get pods -w

## Clear
helm uninstall supplier || true
kubectl delete pvc --all || true

## Remake:
kubectl delete job migrator-job

helm upgrade supplier ./supplier/deploy/supplier_chart \
  --set postgres.image.tag=15-alpine \
  --set server.image.repository=eastwesser/supplier-server \
  --set server.image.tag=latest
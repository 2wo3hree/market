# Deployment commands

## Install the chart
helm install supplier ./supplier/deploy/supplier_chart

## Verify deployment
kubectl get pods -w

## Clear
helm uninstall supplier || true
kubectl delete pvc --all || true
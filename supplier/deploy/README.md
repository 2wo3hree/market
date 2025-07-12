# Deployment commands

## 1. Prepare:
```bash
# From root folder ('market_system_2'):
docker build -t eastwesser/supplier-server:latest -f supplier/Dockerfile .
docker push eastwesser/supplier-server:latest
```

## 2. Start Fresh Cluster with More Resources:
```bash
minikube start --memory=4096 --cpus=2 --driver=docker
minikube addons enable metrics-server
```

## 3. Deployment Commands:
```bash
# First-Time Installation
helm install supplier ./supplier/deploy/supplier_chart

# If any problem occurs:
helm install supplier ./supplier/deploy/supplier_chart \
  --set server.image.repository=eastwesser/supplier-server \
  --set server.image.tag=latest \
  --set server.port=9542 \
  --set server.nodePort=30542 \
  --atomic --timeout 5m

# Verify Deployment:
kubectl get pods -w
kubectl logs -f deployment/supplier-server-depl

# Port forwarding for local testing
kubectl port-forward svc/supplier-server-service 9542:9542 &

# External access via NodePort
export NODE_PORT=30542
export NODE_IP=$(minikube ip)
echo "Access at: http://$NODE_IP:$NODE_PORT"
```

## 4. Database Operations:
```bash
# Check database tables (pods always change their id!)
kubectl exec -it postgres-depl-<pod-id> -- psql -U postgres -d supplier -c "\dt"

# View migration logs
kubectl logs -l job-name=migrator-job
```

## 5. Update Procedures:
```bash
# After code changes:
docker build -t eastwesser/supplier-server:latest -f supplier/Dockerfile .
docker push eastwesser/supplier-server:latest

# Upgrade deployment:
helm upgrade supplier ./supplier/deploy/supplier_chart \
  --set server.image.tag=latest \
  --recreate-pods
```

## 6. Cleanup
```bash
# Full Reset:
helm uninstall supplier
kubectl delete pvc --all
minikube stop
minikube delete
```

### Dockerfile Reference
```dockerfile
# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY supplier/go.mod supplier/go.sum ./supplier/
COPY tools/go.mod tools/go.sum ./tools/
WORKDIR /app/supplier
RUN go mod download
COPY supplier/ ./
COPY tools/ ../tools/
RUN cd cmd/api && go build -o /app/main
RUN cp .env /app/.env

# Runtime stage
FROM alpine:latest
COPY --from=builder app/main /main
COPY --from=builder app/.env /.env
EXPOSE 9542
CMD ["/main"]
```

### Troubleshooting
```bash
# Check all resources
kubectl get all

# View service details
minikube service list

# Check deployment history
helm history supplier
```
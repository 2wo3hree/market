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
  --set server.image.tag=rpc-fix \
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

## 7. TEST SUPPLIER SERVER:
```bash
# Get URL:
minikube service supplier-server-service --url
# http://192.168.49.2:30542

curl -v telnet://$(minikube ip):30542
# *   Trying 192.168.49.2:30542...
# * Connected to 192.168.49.2 (192.168.49.2) port 30542
```

```bash
# Get postgres pod name - this part is always regenerates the new id (last was:"fbcdd86b5-w6t99")
kubectl get pods -l app=postgres

# Connect to PostgreSQL (fbcdd86b5-w6t99 -> your_pod_id)
kubectl exec -it postgres-depl-fbcdd86b5-w6t99 -- psql -U postgres -d supplier
```
### Perform SQL commands
```sql
SELECT * FROM suppliers;
  SELECT id, name, status 
  FROM suppliers 
  WHERE id = 1;
```

### Interactive:
```bash
# Get auto-generated pod id
POSTGRES_POD=$(kubectl get pods -l app=postgres -o jsonpath='{.items[0].metadata.name}')

# Connect interactively
kubectl exec -it $POSTGRES_POD -- psql -U postgres -d supplier
```

## 8. CRUD TEST:
```bash
# Create supplier
curl -X PUT $SUPPLIER_URL/v1/supplier \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Premium Supplier",
    "address": "St. Petersburg",
    "phone1": "+78125556677",
    "lat": "59.9343",
    "lon": "30.3351",
    "status": 1,
    "created_by": 1
  }'

# Get supplier (replace {id})
curl -X GET $SUPPLIER_URL/v1/supplier/{id}

# Update supplier
curl -X PUT $SUPPLIER_URL/v1/supplier/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "supplier": {
      "status": 2,
      "description": "VIP client"
    },
    "updated_by": 1
  }'

# Search suppliers
curl -X POST $SUPPLIER_URL/v1/supplier/search \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Premium",
    "status": 2,
    "limit": 10
  }'

# Delete supplier (soft delete)
curl -X DELETE $SUPPLIER_URL/v1/supplier/{id} \
  -H "Content-Type: application/json" \
  -d '{"deleted_by": 1}'
```

### SQL testing:

```sql
[+] Check latest 10 suppliers
SELECT id, name, status, created_at FROM suppliers ORDER BY created_at DESC LIMIT 10;

[+] Check supplier status distribution
SELECT status, COUNT(*) FROM suppliers GROUP BY status;
```

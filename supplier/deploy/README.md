# Deployment commands

# MINIMAL DEPLOYMENT (NodePort 30542 → ContainerPort 9542):

## 1. Create basic deployment (no DB):
```bash
kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: supplier-server
spec:
  replicas: 1
  selector:
    matchLabels:
      app: supplier-server
  template:
    metadata:
      labels:
        app: supplier-server
    spec:
      containers:
      - name: supplier-server
        image: eastwesser/supplier-server:latest
        ports:
        - containerPort: 9542
        env:
        - name: SERVER_PORT
          value: "9542"
EOF
```

## 2. Expose NodePort service:
```bash
kubectl apply -f - <<EOF
apiVersion: v1
kind: Service
metadata:
  name: supplier-service
spec:
  type: NodePort
  selector:
    app: supplier-server
  ports:
    - port: 9542
      targetPort: 9542
      nodePort: 30542
EOF
```
## 3. Check (ip <579c944db9-c9mc9> always changes!!!):
```bash
kubectl get pods -w
kubectl logs -f supplier-server-579c944db9-c9mc9 
```

## 4. Get access URL:
```bash
minikube service supplier-service --url
```

## 5. Retry (delete and reinstall all from the 1st step):
```bash
kubectl delete deployment supplier-server
kubectl delete service supplier-service
```

## Testing:
```bash
export SERVICE_URL=$(minikube service supplier-service --url)
echo $SERVICE_URL 
# http://192.168.49.2:30542

nc -zv $(minikube ip) 30542
# Connection to 192.168.49.2 30542 port [tcp/*] succeeded!
```

## Inside container SHELL:
```bash
# running container's shell
kubectl exec -it $(kubectl get pods -l app=supplier-server -o name) -- sh

# Check running processes inside container:
ps aux

# Verify listening ports
netstat -tuln

  # View environment variables 
cat /proc/1/environ | tr '\0' '\n'

# to quit 
exit
```

### Full deployment:

```bash
SERVICE_URL=$(minikube service supplier-server-service --url)
echo "Service available at: $SERVICE_URL"
# Service available at: http://192.168.49.2:30542


[+] HEALTH CHECK
curl -X GET $SERVICE_URL/v1/supplier/ping

[+] CREATE SUPPLIER
curl -X PUT $SERVICE_URL/v1/supplier \
  -H "Content-Type: application/json" \
  -d '{
    "name": "K8s Test Supplier",
    "address": "Minikube",
    "phone1": "+79998887766",
    "lat": "55.7558",
    "lon": "37.6173",
    "status": 1,
    "created_by": 1
  }'

[+] GET SUPPLIER (replace {id} with actual ID from create response)
curl -X GET $SERVICE_URL/v1/supplier/{id}


[+] SEARCH SUPPLIERS
curl -X POST $SERVICE_URL/v1/supplier/search \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test",
    "limit": 100,
    "offset": 0
  }'

[+] UPDATE SUPPLIER
curl -X PUT $SERVICE_URL/v1/supplier/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "supplier": {
      "status": 2
    },
    "updated_by": 1
  }'

[+] DELETE SUPPLIER
curl -X DELETE $SERVICE_URL/v1/supplier/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "deleted_by": 1
  }'

# Chqck changes:
kubectl exec -it $(kubectl get pods -l app=postgres -o name) -- \
  psql -U postgres -d supplier -c "SELECT * FROM suppliers WHERE id = {id};"

# Chqck all suppliers:
kubectl exec -it $(kubectl get pods -l app=postgres -o name) -- \
  psql -U postgres -d supplier -c "SELECT id, name, status, created_at FROM suppliers ORDER BY id DESC LIMIT 5;" 

kubectl exec -it $(kubectl get pods -l app=supplier-server -o name | head -1) -- sh -c 'nc -zv 127.0.0.1 9542 && echo "RPC port is reachable" || echo "RPC port blocked"'
# 127.0.0.1 (127.0.0.1:9542) open
# RPC port is reachable

kubectl describe svc supplier-server-service | grep -A 5 "Port"
# Type:                     NodePort
# IP Family Policy:         SingleStack
# IP Families:              IPv4
# IP:                       10.104.74.54
# IPs:                      10.104.74.54
# Port:                     rpc  9542/TCP
# TargetPort:               9542/TCP
# NodePort:                 rpc  30542/TCP
# Endpoints:                10.244.0.40:9542
# Session Affinity:         None
# External Traffic Policy:  Cluster
# Internal Traffic Policy:  Cluster
# Events:                   <none>

kubectl logs -l app=supplier-server --tail=50
# {"level":"info","ts":"2025-07-12T23:19:35.635Z","msg":"supplier rpc server started","host":"0.0.0.0","port":"9542","protocol":"NodePort"}


minikube service supplier-server-service --url
# http://192.168.49.2:30542
```

# OLD FULL DEPLOYMENT (with database):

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

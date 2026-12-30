A simple CLI which logs the current time and a random string every 5 seconds.

Requirements:

```bash
Go 1.25+
kubectl cli
k3d
docker
```

Build the docker image first
```bash
docker build -t main-cli .

docker run main-cli # to test the output

k3d cluster list # to see clusters running/active else 

k3d import main-cli:latest -c <your-cluster-name>

k apply -f deployment.yaml 

k logs -f deployment/main-cli
```

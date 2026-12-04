# Pipeline
A middleware simulator to learn

For now Pipeline is a Hello World HTTP server, deployed to a local
[kind](https://kind.sigs.k8s.io/) cluster alongside Oracle Database Free.
On startup Pipeline connects to the database and creates the `BACKEND` table.

## Layout

| Path | Contents |
|---|---|
| `cmd/pipeline/` | Application entry point |
| `internal/` | Application packages (see [docs/Internal.md](docs/Internal.md)) |
| `deployments/` | Dockerfile and Kubernetes manifests (Kustomize) |
| `scripts/` | Start and stop the environment |
| `tests/` | Integration and load tests |
| `configs/` | Configuration files (none yet) |

## Run without Kubernetes

Pipeline needs a reachable Oracle database. With the cluster running, forward the
port in one terminal:

```bash
kubectl --context kind-pipeline -n pipeline port-forward service/oracle 1521:1521
```

Then in another:

```bash
export DB_HOST=localhost DB_PORT=1521 DB_SERVICE=FREEPDB1 DB_USER=pipeline_app
export DB_PASSWORD="$(kubectl --context kind-pipeline -n pipeline get secret pipeline-db -o jsonpath='{.data.DB_PASSWORD}' | base64 -d)"
go run ./cmd/pipeline          # listens on 8080, or set PORT
```

`GET /` returns `Hello World from Pipeline!` and `GET /health` returns `ok`.

## Run in Kubernetes

Requires Docker, [kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installation)
and [kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/).

```bash
./scripts/start.sh
kubectl --context kind-pipeline -n pipeline port-forward service/pipeline 8080:80
curl http://localhost:8080/
./scripts/stop.sh
```

The first start downloads the Oracle image and creates the database, which can
take several minutes. Set `KIND_CLUSTER_NAME` to use a cluster name other than
`pipeline`.

## Oracle credentials

On the first start, `start.sh` creates the `oracle-credentials` Secret from
`ORACLE_PASSWORD` if set, otherwise from a random password. Nothing is written
to the repository. Read it back with:

```bash
kubectl --context kind-pipeline -n pipeline get secret oracle-credentials \
  -o jsonpath='{.data.ORACLE_PWD}' | base64 -d; echo
```

`start.sh` also creates the `pipeline_app` database user that Pipeline connects
as, with its password in the `pipeline-db` Secret.

## Data retention and restarting

Database files live on the `oracle-data` PersistentVolumeClaim. `stop.sh` only
scales the Pipeline Deployment and Oracle StatefulSet to zero, so the claim,
the Secret and the cluster remain. Run `./scripts/start.sh` again to scale them
back up against the same data.

The volume is stored inside the kind node container. These **destroy the data**:

- `kind delete cluster --name pipeline`
- removing the node container (for example `docker system prune` while it is stopped)
- deleting the `pipeline` namespace or the `oracle-data` claim
